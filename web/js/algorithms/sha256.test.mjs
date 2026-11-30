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
const redemptionPath =
  "/prefix/.within.website/x/cmd/anubis/api/pass-challenge";
const softwareCookie = "techaro.lol-anubis-webgpu-software";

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
    if (url.pathname === redemptionPath) {
      res.end(req.headers.cookie ?? "");
      return;
    }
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

async function solve(difficulty, configure = async () => {}) {
  requests = [];
  const page = await browser.newPage();
  const messages = [];
  page.on("console", (message) => messages.push(message.text()));
  try {
    await page.goto(origin);
    await configure(page);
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
    const redemptionCookie = await page.evaluate(async (path) => {
      return (await fetch(path)).text();
    }, redemptionPath);
    return {
      ...result,
      requests: [...requests],
      messages,
      redemptionCookie,
      cookies: await page.context().cookies(origin + redemptionPath),
      rootCookies: await page.context().cookies(origin),
    };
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
  const { result, error, requests, redemptionCookie } = await solve(8);
  assert.equal(redemptionCookie, "");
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

async function hasWebGPU(page) {
  return page.evaluate(async () => {
    try {
      return !!(await navigator.gpu?.requestAdapter({
        powerPreference: "high-performance",
      }));
    } catch {
      return false;
    }
  });
}

function installAdapter(info) {
  Object.defineProperty(navigator, "gpu", {
    configurable: true,
    value: {
      requestAdapter: async () => ({
        info,
        requestDevice: async () => {
          console.warn("test: requestDevice called");
          throw new Error("test: device unavailable");
        },
      }),
    },
  });
}

for (const info of [
  { isFallbackAdapter: true },
  { vendor: "Google", description: "SwiftShader Device" },
  { architecture: "llvmpipe" },
  { device: "lavapipe" },
  { description: "Software Rasterizer" },
  { vendor: "AMD", description: "Radeon" },
]) {
  test(`adapter attempts WebGPU and reports software before WASM fallback: ${JSON.stringify(info)}`, async () => {
    const {
      result,
      error,
      requests,
      messages,
      redemptionCookie,
      cookies,
      rootCookies,
    } = await solve(22, async (page) => {
      await page.evaluate(installAdapter, info);
      assert.equal(await hasWebGPU(page), true);
      await page.route("**/js/worker/webgpu.mjs?*", async (route) => {
        const worker = await readFile(
          "web/static/js/worker/webgpu.mjs",
          "utf8",
        );
        await route.fulfill({
          contentType: "text/javascript",
          body: `(${installAdapter.toString()})(${JSON.stringify(info)});\n${worker}`,
        });
      });
    });
    assert.ok(result, error);
    assert.equal(result.hash, expectedDigest(result.nonce));
    assert.ok(messages.includes("test: requestDevice called"));
    assert.ok(requests.some((name) => name.endsWith("worker/wasm.mjs")));
    if (info.vendor === "AMD") {
      assert.equal(redemptionCookie, "");
    } else {
      assert.equal(redemptionCookie, `${softwareCookie}=${"00".repeat(64)}`);
      const cookie = cookies.find((cookie) => cookie.name === softwareCookie);
      assert.equal(cookie.path, redemptionPath);
      assert.equal(cookie.httpOnly, false);
      assert.equal(cookie.sameSite, "Lax");
      assert.ok(!rootCookies.some((cookie) => cookie.name === softwareCookie));
    }
  });
}

test("software WebGPU worker searches and returns a verified proof", async () => {
  const softwareBrowser = await chromium.launch({
    ...(process.env.CHROME_PATH
      ? { executablePath: process.env.CHROME_PATH }
      : {}),
    args: ["--enable-unsafe-webgpu", "--use-angle=swiftshader"],
  });
  try {
    const page = await softwareBrowser.newPage();
    await page.goto(origin);
    const result = await page.evaluate(async () => {
      const base = "/prefix/.within.website/x/cmd/anubis/static/";
      const module = await WebAssembly.compileStreaming(
        fetch(base + "wasm/simd128/sha256.wasm"),
      );
      const code = await (await fetch(base + "wgpu/sha256.wgsl")).text();
      const worker = new Worker(base + "js/worker/webgpu.mjs");
      let software = false;
      try {
        return await new Promise((resolve, reject) => {
          const timeout = setTimeout(
            () => reject(new Error("software GPU timed out")),
            30000,
          );
          worker.onerror = (event) => {
            clearTimeout(timeout);
            reject(new Error(event.message));
          };
          worker.onmessage = ({ data }) => {
            if (data?.software) {
              software = true;
              return;
            }
            if (data?.demote) {
              clearTimeout(timeout);
              reject(new Error(data.demote));
              return;
            }
            if (data?.hash) {
              clearTimeout(timeout);
              resolve({ ...data, software });
            }
          };
          worker.postMessage({
            data: "00".repeat(64),
            difficulty: 8,
            module,
            code,
          });
        });
      } finally {
        worker.terminate();
      }
    });
    assert.equal(result.software, true);
    assert.equal(result.hash, expectedDigest(result.nonce));
    assert.ok(result.hash.startsWith("00"));
  } finally {
    await softwareBrowser.close();
  }
});

test("uses WebGPU above its threshold when the browser has an adapter", async (t) => {
  const probe = await browser.newPage();
  let supported;
  try {
    await probe.goto(origin);
    supported = await hasWebGPU(probe);
  } finally {
    await probe.close();
  }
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
