import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { createHash } from "node:crypto";
import { after, before, test } from "node:test";
import { build } from "esbuild";
import { chromium } from "playwright";

let browser;
let server;
let origin;
let bundle;
let requests;

before(async () => {
  const result = await build({
    stdin: {
      contents:
        'import process from "./web/js/algorithms/sha256.ts"; window.solve = process;',
      resolveDir: process.cwd(),
    },
    bundle: true,
    write: false,
  });
  bundle = result.outputFiles[0].text;

  server = createServer(async (req, res) => {
    const url = new URL(req.url, "http://localhost");
    if (url.pathname === "/") {
      res.setHeader("Content-Type", "text/html");
      res.end("<!doctype html><title>SHA-256 selection</title>");
      return;
    }
    const match = url.pathname.match(
      /^\/prefix\/\.within\.website\/x\/cmd\/anubis\/static\/(wasm\/simd128\/sha256\.wasm|js\/worker\/(?:wasm|webgpu)\.mjs|wgpu\/sha256\.wgsl)$/,
    );
    if (!match) {
      res.writeHead(404);
      res.end();
      return;
    }
    const name = match[1];
    requests.push(name);
    res.setHeader(
      "Content-Type",
      name.endsWith(".wasm")
        ? "application/wasm"
        : name.endsWith(".mjs")
          ? "text/javascript"
          : "text/plain",
    );
    res.end(await readFile(`web/static/${name}`));
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  origin = `http://127.0.0.1:${server.address().port}`;
  browser = await chromium.launch(
    process.env.CHROME_PATH
      ? { executablePath: process.env.CHROME_PATH }
      : undefined,
  );
});

after(async () => {
  await browser?.close();
  server?.closeAllConnections();
  await new Promise((resolve) => server?.close(resolve));
});

async function solve(difficulty) {
  requests = [];
  const page = await browser.newPage();
  try {
    await page.goto(origin);
    await page.addScriptTag({ content: bundle });
    const result = await page.evaluate(
      async ({ difficulty }) => {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 120000);
        try {
          return {
            result: await window.solve(
              { basePrefix: "/prefix", version: "test", algorithm: "sha256" },
              "00".repeat(64),
              difficulty,
              controller.signal,
              undefined,
              1,
            ),
          };
        } catch (error) {
          return { error: String(error) };
        } finally {
          clearTimeout(timeout);
        }
      },
      { difficulty },
    );
    return { ...result, requests: [...requests] };
  } finally {
    await page.close();
  }
}

const expectedDigest = (nonce) => {
  const tail = Buffer.alloc(4);
  tail.writeUInt32BE(nonce >>> 0);
  return createHash("sha256")
    .update(Buffer.alloc(64))
    .update(tail)
    .digest("hex");
};

test("solves with the Rust module below the GPU threshold", async () => {
  const { result, error, requests } = await solve(8);
  assert.ok(result, error);
  assert.equal(result.hash, expectedDigest(result.nonce));
  assert.ok(
    requests.some((name) => name.endsWith("worker/wasm.mjs")),
    "the Rust worker should run",
  );
  assert.ok(
    !requests.some((name) => name.endsWith("webgpu.mjs")),
    "the GPU is below its difficulty threshold here",
  );
});

test("uses WebGPU above its threshold when the browser has an adapter", async (t) => {
  const probe = await browser.newPage();
  await probe.goto(origin);
  const supported = await probe.evaluate(async () => {
    try {
      return navigator.gpu ? !!(await navigator.gpu.requestAdapter()) : false;
    } catch {
      return false;
    }
  });
  await probe.close();
  if (!supported) {
    t.skip("no WebGPU adapter");
    return;
  }

  const { result, error, requests } = await solve(22);
  assert.ok(result, error);
  assert.equal(result.hash, expectedDigest(result.nonce));
  assert.ok(
    requests.some((name) => name.endsWith("webgpu.mjs")),
    "the GPU worker should load",
  );
  assert.ok(
    requests.some((name) => name.endsWith("sha256.wgsl")),
    "the shader should load",
  );
  assert.ok(
    !requests.some((name) => name.endsWith("worker/wasm.mjs")),
    "the GPU path should not fall back",
  );
});
