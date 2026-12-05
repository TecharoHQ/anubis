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
let hangJit = false;
let workerFailure = false;

function digest(ex) {
  return Array.from(
    new Uint8Array(ex.memory.buffer, ex.result_hash_ptr(), 32),
    (byte) => byte.toString(16).padStart(2, "0"),
  ).join("");
}

async function expectedProof(difficulty = DIFFICULTY) {
  const bytes = await readFile("web/static/wasm/simd128/hashx.wasm");
  const { instance } = await WebAssembly.instantiate(bytes, {
    anubis: { anubis_update_nonce: () => {} },
  });
  const ex = instance.exports;
  const challenge = Buffer.from(CHALLENGE, "hex");
  new Uint8Array(ex.memory.buffer).set(challenge, ex.data_ptr());
  ex.set_data_length(challenge.length);
  const nonce = ex.anubis_work(difficulty, 0, 1) >>> 0;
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
      if (hangJit) {
        res.write("// stalled emitter\n");
        return;
      }
      res.end(
        badJit
          ? 'export function buildModule() { throw new Error("intentional JIT failure"); }'
          : jitBundle,
      );
      return;
    }

    if (workerFailure && name === "js/worker/wasm.mjs") {
      res.setHeader("Content-Type", "text/javascript");
      res.end(
        'onmessage = () => postMessage({error: "intentional worker failure"});',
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

async function solve({
  difficulty = DIFFICULTY,
  threads = 1,
  bigInt = true,
} = {}) {
  requests = [];
  const page = await browser.newPage();
  try {
    await page.goto(origin);
    if (!bigInt)
      await page.evaluate(() => {
        window.BigInt = undefined;
      });
    await page.addScriptTag({ content: bundle });
    return await page.evaluate(
      async ({ challenge, difficulty, threads }) => {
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
              threads,
            ),
          };
        } catch (error) {
          return { error: String(error) };
        } finally {
          clearTimeout(timeout);
        }
      },
      { challenge: CHALLENGE, difficulty, threads },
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

test("worker failures propagate without restarting the interpreter", async () => {
  badJit = false;
  workerFailure = true;
  try {
    const { error } = await solve();
    assert.match(error, /intentional worker failure/);
    assert.ok(!requests.includes("wasm/simd128/hashx.wasm"));
  } finally {
    workerFailure = false;
  }
});

for (const alreadyAborted of [false, true]) {
  test(`cancels ${alreadyAborted ? "before" : "during"} a stalled JIT import`, async () => {
    badJit = false;
    hangJit = true;
    requests = [];
    const page = await browser.newPage();
    try {
      await page.goto(origin);
      await page.addScriptTag({ content: bundle });
      const loading = alreadyAborted
        ? null
        : page.waitForRequest((request) =>
            request.url().includes("/js/lib/hashx-jit.mjs"),
          );
      await page.evaluate(
        ({ challenge, alreadyAborted }) => {
          window.controller = new AbortController();
          if (alreadyAborted) window.controller.abort();
          window.outcome = window
            .solve(
              { basePrefix: "/prefix", version: "test", algorithm: "hashx" },
              challenge,
              16,
              window.controller.signal,
              undefined,
              1,
            )
            .then(
              () => "resolved",
              (error) => error.name,
            );
        },
        { challenge: CHALLENGE, alreadyAborted },
      );
      if (loading) {
        await loading;
        await page.evaluate(() => window.controller.abort());
      }
      const outcome = await page.evaluate(() =>
        Promise.race([
          window.outcome,
          new Promise((resolve) => setTimeout(() => resolve("pending"), 500)),
        ]),
      );
      assert.equal(outcome, "AbortError");
      assert.ok(!requests.includes("wasm/simd128/hashx.wasm"));
      if (alreadyAborted) assert.deepEqual(requests, []);
    } finally {
      await page.close();
      hangJit = false;
    }
  });
}

for (const options of [{ difficulty: 14 }, { bigInt: false }]) {
  test(`uses the interpreter without loading the emitter: ${JSON.stringify(options)}`, async () => {
    badJit = false;
    const expected = await expectedProof(options.difficulty);
    const { result, error } = await solve(options);
    assert.ok(result, error);
    assert.deepEqual({ nonce: result.nonce, hash: result.hash }, expected);
    assert.ok(!requests.includes("js/lib/hashx-jit.mjs"));
    assert.ok(requests.includes("wasm/simd128/hashx.wasm"));
  });
}

test("the JIT solver works with multiple real workers", async () => {
  badJit = false;
  const { result, error } = await solve({ threads: 3 });
  assert.ok(result, error);
  const bytes = await readFile("web/static/wasm/simd128/hashx.wasm");
  const { instance } = await WebAssembly.instantiate(bytes, {
    anubis: { anubis_update_nonce: () => {} },
  });
  const ex = instance.exports;
  const challenge = Buffer.from(CHALLENGE, "hex");
  new Uint8Array(ex.memory.buffer).set(challenge, ex.data_ptr());
  ex.set_data_length(challenge.length);
  new Uint8Array(ex.memory.buffer).set(
    Buffer.from(result.hash, "hex"),
    ex.verification_hash_ptr(),
  );
  assert.equal(ex.anubis_validate(result.nonce, DIFFICULTY), 1);
  assert.ok(!requests.includes("wasm/simd128/hashx.wasm"));
});
