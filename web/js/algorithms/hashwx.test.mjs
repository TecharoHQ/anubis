import assert from "node:assert/strict";
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { createHash } from "node:crypto";
import { after, before, test } from "node:test";
import { build } from "esbuild";
import { chromium, firefox, webkit } from "playwright";

let browser, server, origin, bundle;
before(async () => {
  const built = await build({
    stdin: {
      contents:
        'import solve from "./web/js/algorithms/hashwx.ts"; window.solve=solve;',
      resolveDir: process.cwd(),
    },
    bundle: true,
    write: false,
  });
  bundle = built.outputFiles[0].text;
  server = createServer(async (req, res) => {
    const url = new URL(req.url, "http://localhost");
    if (url.pathname === "/") {
      res.setHeader("Content-Type", "text/html");
      res.end("<!doctype html><title>HashWX test</title>");
      return;
    }
    const name = url.pathname.match(
      /^\/prefix\/\.within\.website\/x\/cmd\/anubis\/static\/(hashwx\/hashwx\.wasm|js\/worker\/hashwx\.mjs)$/,
    )?.[1];
    if (!name) {
      res.writeHead(404);
      res.end();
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
  const browserType = { chromium, firefox, webkit }[
    process.env.HASHWX_BROWSER ?? "chromium"
  ];
  browser = await browserType.launch(
    process.env.CHROME_PATH
      ? { executablePath: process.env.CHROME_PATH }
      : undefined,
  );
});
after(async () => {
  await browser?.close();
  server?.closeAllConnections();
  if (server) await new Promise((resolve) => server.close(resolve));
});

async function verify(result, data = "00".repeat(64), difficulty = 4) {
  const nonce = BigInt(result.nonce);
  assert.equal(typeof result.nonce, "string");
  const epoch = Buffer.alloc(8);
  epoch.writeBigUInt64LE(nonce >> 16n);
  const seed = createHash("sha256")
    .update("anubis/hashwx/v1\0")
    .update(Buffer.from(data, "hex"))
    .update(epoch)
    .digest();
  const { instance } = await WebAssembly.instantiate(
    await readFile("web/static/hashwx/hashwx.wasm"),
    {},
  );
  const w = instance.exports;
  w._initialize();
  assert.equal(w.hwx_init(0), 1);
  new Uint8Array(w.memory.buffer, w.hwx_seed_ptr(), 32).set(seed);
  w.hwx_make();
  assert.equal(
    w.hwx_eval(Number(nonce & 0xffffffffn), Number(nonce >> 32n), difficulty),
    1,
  );
  assert.equal(
    Buffer.from(w.memory.buffer, w.hwx_result_ptr(), 8).toString("hex"),
    result.hash,
  );
}

for (const mode of [
  "wasm",
  "wasm2js",
  "direct-worker",
  "compile-denied",
  "generated-denied",
  "default-workers",
  "epoch-rollover",
]) {
  test(`${mode} solves a proof accepted by the interpreter`, async () => {
    const page = await browser.newPage();
    try {
      await page.goto(origin);
      if (mode === "wasm2js")
        await page.evaluate(() => {
          window.WebAssembly = undefined;
          window.BigInt = undefined;
        });
      if (mode === "compile-denied")
        await page.evaluate(() => {
          WebAssembly.compile = async () => {
            throw new WebAssembly.CompileError("denied");
          };
        });
      if (mode === "generated-denied")
        await page.evaluate(() => {
          const OriginalBlob = window.Blob;
          window.Blob = class extends OriginalBlob {
            constructor(parts, options) {
              super(
                [
                  'WebAssembly.Module = function(){throw new Error("denied")};\n',
                  ...parts,
                ],
                options,
              );
            }
          };
        });
      if (mode === "epoch-rollover")
        await page.evaluate(() => {
          const OriginalBlob = window.Blob;
          window.Blob = class extends OriginalBlob {
            constructor(parts, options) {
              super(
                [
                  `const originalInstantiate = WebAssembly.instantiate;
WebAssembly.instantiate = async (...args) => {
 const instance = await originalInstantiate(...args);
 const exports = instance.exports;
 let attempts = 0;
 return { exports: { ...exports, hwx_finish: (bits) => {
  const valid = exports.hwx_finish(bits);
  return ++attempts <= 65536 ? 0 : valid;
 } } };
};
`,
                  ...parts,
                ],
                options,
              );
            }
          };
        });
      if (mode === "direct-worker")
        await page.evaluate(() => {
          URL.createObjectURL = () => {
            throw new Error("blob denied");
          };
        });
      await page.addScriptTag({ content: bundle });
      const result = await page.evaluate(async (mode) => {
        const c = new AbortController();
        const timer = setTimeout(() => c.abort(), 15000);
        try {
          return await window.solve(
            { basePrefix: "/prefix", version: "test", algorithm: "hashwx" },
            "00".repeat(64),
            4,
            c.signal,
            undefined,
            mode === "epoch-rollover"
              ? 1
              : mode === "default-workers"
                ? undefined
                : 2,
          );
        } finally {
          clearTimeout(timer);
        }
      }, mode);
      if (mode === "epoch-rollover") assert.ok(BigInt(result.nonce) >= 65536n);
      await verify(result);
      await page.goto(origin);
    } finally {
      await page.close();
    }
  });
}

test("aborted solves reject", async () => {
  const page = await browser.newPage();
  try {
    await page.goto(origin);
    await page.addScriptTag({ content: bundle });
    const name = await page.evaluate(async () => {
      const c = new AbortController();
      c.abort();
      try {
        await window.solve(
          { basePrefix: "/prefix", version: "test", algorithm: "hashwx" },
          "00".repeat(64),
          64,
          c.signal,
          undefined,
          1,
        );
      } catch (e) {
        return e.name;
      }
    });
    assert.equal(name, "AbortError");
  } finally {
    await page.close();
  }
});

const vectors = JSON.parse(
  await readFile("wasm/hashwx/testdata/vectors.json", "utf8"),
);
const helperBuild = await build({
  entryPoints: ["web/js/lib/hashwx.ts"],
  bundle: true,
  write: false,
  format: "esm",
  platform: "browser",
});
const helpers = await import(
  `data:text/javascript;base64,${Buffer.from(helperBuild.outputFiles[0].text).toString("base64")}`
);
const cases = vectors.map((v) => ({
  ...v,
  low: Number(BigInt(v.nonce) & 0xffffffffn),
  high: Number(BigInt(v.nonce) >> 32n),
}));

test("worker epoch ranges cover the nonce space exactly once", () => {
  for (const threads of [1, 2, 3, 8, 255]) {
    const ranges = [];
    for (let worker = 0; worker < threads; worker++) {
      let epoch = helpers.initialEpoch(worker, threads);
      for (let step = 0; step < 4; step++) {
        const start = (BigInt(epoch.high) << 32n) | BigInt(epoch.low);
        ranges.push([start, start + 65536n]);
        epoch = helpers.advanceEpoch(epoch, threads);
      }
    }
    ranges.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
    assert.equal(ranges[0][0], 0n, `${threads} workers start at zero`);
    for (let i = 1; i < ranges.length; i++) {
      assert.equal(
        ranges[i][0],
        ranges[i - 1][1],
        `${threads} workers: no gap or overlap at ${ranges[i][0]}`,
      );
    }
  }
});

test("epoch advance carries low into high and rejects invalid workers", () => {
  assert.deepEqual(helpers.advanceEpoch({ low: 0xffff0000, high: 0 }, 1), {
    low: 0,
    high: 1,
  });
  assert.deepEqual(
    helpers.advanceEpoch({ low: 0xffff0000, high: 0xffffffff }, 1),
    { low: 0, high: 0x100000000 },
  );
  assert.deepEqual(helpers.initialEpoch(65534, 65535), {
    low: 0xfffe0000,
    high: 0,
  });
  assert.throws(() => helpers.initialEpoch(2, 2), /worker/);
  assert.throws(() => helpers.initialEpoch(-1, 2), /worker/);
});

for (const backend of ["compiled", "interpreted", "wasm2js"]) {
  test(`${backend} matches native vectors at epoch and uint64 boundaries`, async () => {
    const savedWASM = globalThis.WebAssembly,
      savedBigInt = globalThis.BigInt;
    try {
      let w;
      if (backend === "wasm2js") {
        globalThis.WebAssembly = undefined;
        globalThis.BigInt = undefined;
        const source = await readFile(
          "web/js/gen/wasm2js/hashwx.wasm.js",
          "utf8",
        );
        w = await import(
          `data:text/javascript;base64,${Buffer.from(source).toString("base64")}`
        );
      } else {
        w = (
          await WebAssembly.instantiate(
            await readFile("web/static/hashwx/hashwx.wasm"),
            {},
          )
        ).instance.exports;
      }
      w._initialize();
      assert.equal(w.hwx_init(backend === "compiled" ? 1 : 0), 1);
      for (const v of cases) {
        const seed = helpers.hashWXSeed(
          Buffer.from(v.data, "hex"),
          v.low,
          v.high,
        );
        assert.equal(Buffer.from(seed).toString("hex"), v.seed);
        assert.equal(helpers.nonceString(v.low, v.high), v.nonce);
        new Uint8Array(w.memory.buffer, w.hwx_seed_ptr(), 32).set(seed);
        w.hwx_make();
        if (backend === "compiled") {
          const generated = new WebAssembly.Module(
            new Uint8Array(
              w.memory.buffer,
              w.hwx_code_ptr(),
              w.hwx_code_size(),
            ),
          );
          const side = new WebAssembly.Instance(generated, {
            env: { memory: w.memory },
          });
          w.hwx_begin(v.low, v.high);
          side.exports.exec(w.hwx_registers_ptr(), w.hwx_memory_ptr());
          w.hwx_finish(0);
        } else {
          w.hwx_eval(v.low, v.high, 0);
        }
        assert.equal(
          Buffer.from(w.memory.buffer, w.hwx_result_ptr(), 8).toString("hex"),
          v.hash,
        );
      }
    } finally {
      globalThis.WebAssembly = savedWASM;
      globalThis.BigInt = savedBigInt;
    }
  });
}

test("random challenges solve with the default worker count", async () => {
  const page = await browser.newPage();
  try {
    await page.goto(origin);
    await page.addScriptTag({ content: bundle });
    const challenges = Array.from({ length: 16 }, (_, i) =>
      createHash("sha512").update(`HashWX random challenge ${i}`).digest("hex"),
    );
    const proofs = await page.evaluate(async (challenges) => {
      const results = [];
      for (const data of challenges) {
        const controller = new AbortController();
        const timer = setTimeout(() => controller.abort(), 15000);
        try {
          results.push(
            await window.solve(
              { basePrefix: "/prefix", version: "test", algorithm: "hashwx" },
              data,
              4,
              controller.signal,
            ),
          );
        } finally {
          clearTimeout(timer);
        }
      }
      return results;
    }, challenges);
    for (let i = 0; i < proofs.length; i++)
      await verify(proofs[i], challenges[i]);
  } finally {
    await page.close();
  }
});

for (const fallback of [false, true]) {
  test(`active ${fallback ? "wasm2js" : "WASM"} work aborts and stops`, async () => {
    const page = await browser.newPage();
    try {
      await page.goto(origin);
      if (fallback)
        await page.evaluate(() => {
          window.WebAssembly = undefined;
          window.BigInt = undefined;
        });
      await page.addScriptTag({ content: bundle });
      const outcome = await page.evaluate(async () => {
        const OriginalWorker = window.Worker;
        let created = 0;
        let stopped = 0;
        window.Worker = class extends OriginalWorker {
          constructor(...args) {
            super(...args);
            created++;
            this.addEventListener("message", (event) => {
              if (event.data === "stopped") stopped++;
            });
          }
        };
        const controller = new AbortController();
        let started = false;
        const timer = setTimeout(() => controller.abort(), 10000);
        try {
          await window.solve(
            { basePrefix: "/prefix", version: "test", algorithm: "hashwx" },
            "00".repeat(64),
            64,
            controller.signal,
            () => {
              started = true;
              controller.abort();
            },
            2,
          );
        } catch (error) {
          return { name: error.name, started, created, stopped };
        } finally {
          clearTimeout(timer);
        }
      });
      assert.equal(outcome?.name, "AbortError");
      assert.equal(outcome.started, true);
      assert.equal(outcome.created, 2);
      assert.equal(outcome.stopped, outcome.created);
    } finally {
      await page.close();
    }
  });
}
