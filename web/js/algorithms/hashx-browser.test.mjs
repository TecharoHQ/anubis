import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { after, before, test } from "node:test";
import { build } from "esbuild";
import { chromium } from "playwright";

const CHALLENGE =
  "6a1f8c2e4d0b9a7f3c5e2d1b0a9f8e7d6c5b4a39281706f5e4d3c2b1a09f8e7d";
const DIFFICULTY = 16;

let browser;
let server;
let origin;
let bundle;
let jitBundle;
let badJit;
let requests;

function digest(ex) {
  return Array.from(
    new Uint8Array(ex.memory.buffer, ex.result_hash_ptr(), 32),
    (byte) => byte.toString(16).padStart(2, "0"),
  ).join("");
}

async function expectedProof() {
  const bytes = await readFile("web/static/wasm/simd128/hashx.wasm");
  const { instance } = await WebAssembly.instantiate(bytes, {
    anubis: { anubis_update_nonce: () => {} },
  });
  const ex = instance.exports;
  const challenge = Buffer.from(CHALLENGE, "hex");
  new Uint8Array(ex.memory.buffer).set(challenge, ex.data_ptr());
  ex.set_data_length(challenge.length);
  const nonce = ex.anubis_work(DIFFICULTY, 0, 1) >>> 0;
  return { nonce, hash: digest(ex) };
}

before(async () => {
  const client = await build({
    stdin: {
      contents:
        'import process from "./web/js/algorithms/hashx.ts"; window.solve = process;',
      resolveDir: process.cwd(),
    },
    bundle: true,
    write: false,
    tsconfig: "tsconfig.json",
  });
  bundle = client.outputFiles[0].text;

  // The dynamic import in hashx.ts expects an ES module at this URL.
  const jit = await build({
    entryPoints: ["web/js/lib/hashx-jit.mjs"],
    bundle: true,
    write: false,
    format: "esm",
    target: "es2020",
  });
  jitBundle = jit.outputFiles[0].text;

  server = createServer(async (req, res) => {
    const url = new URL(req.url, "http://localhost");
    if (url.pathname === "/") {
      res.setHeader("Content-Type", "text/html");
      res.end("<!doctype html><title>HashX selection</title>");
      return;
    }

    const match = url.pathname.match(
      /^\/prefix\/\.within\.website\/x\/cmd\/anubis\/static\/(js\/lib\/hashx-jit\.mjs|js\/worker\/wasm\.mjs|wasm\/simd128\/hashx\.wasm)$/,
    );
    if (!match) {
      res.writeHead(404);
      res.end();
      return;
    }

    const name = match[1];
    requests.push(name);

    if (name === "js/lib/hashx-jit.mjs") {
      res.setHeader("Content-Type", "text/javascript");
      res.end(
        badJit
          ? 'export function buildModule() { throw new Error("intentional JIT failure"); }'
          : jitBundle,
      );
      return;
    }

    res.setHeader(
      "Content-Type",
      name.endsWith(".wasm") ? "application/wasm" : "text/javascript",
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

async function solve() {
  requests = [];
  const page = await browser.newPage();
  try {
    await page.goto(origin);
    await page.addScriptTag({ content: bundle });
    return await page.evaluate(
      async ({ challenge, difficulty }) => {
        const controller = new AbortController();
        const timeout = setTimeout(() => controller.abort(), 120000);
        try {
          return {
            result: await window.solve(
              {
                basePrefix: "/prefix",
                version: "test",
                algorithm: "hashx",
              },
              challenge,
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
      { challenge: CHALLENGE, difficulty: DIFFICULTY },
    );
  } finally {
    await page.close();
  }
}

test("hashx.ts loads the JIT module and does not fall back", async () => {
  badJit = false;
  const expected = await expectedProof();
  const { result, error } = await solve();

  assert.ok(result, error);
  assert.equal(result.nonce, expected.nonce);
  assert.equal(result.hash, expected.hash);
  assert.ok(
    requests.includes("js/lib/hashx-jit.mjs"),
    "the JIT asset should load",
  );
  assert.ok(
    requests.includes("js/worker/wasm.mjs"),
    "the worker should run the emitted module",
  );
  assert.ok(
    !requests.includes("wasm/simd128/hashx.wasm"),
    "the JIT path should not fetch the interpreter",
  );
});

test("hashx.ts falls back to the interpreter when the JIT throws", async () => {
  badJit = true;
  const expected = await expectedProof();
  const { result, error } = await solve();

  assert.ok(result, error);
  assert.equal(result.nonce, expected.nonce);
  assert.equal(result.hash, expected.hash);
  assert.ok(
    requests.includes("wasm/simd128/hashx.wasm"),
    "the fallback should fetch the interpreter",
  );
});
