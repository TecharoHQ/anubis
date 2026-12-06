// Single-threaded Node/V8 benchmark. Build the Wasm assets before running.
// Setup includes emission, compilation, instantiation, and challenge copying.
// File loading, network transfers, worker startup, and proof verification are excluded.
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import { arch, cpus, platform } from "node:os";
import { performance } from "node:perf_hooks";
import { parseArgs } from "node:util";
import { buildModule } from "../../../web/js/lib/hashx-jit.mjs";

const { values } = parseArgs({
  options: {
    samples: { type: "string", default: "5" },
    warmup: { type: "string", default: "1" },
    hashes: { type: "string", default: "65536" },
    difficulties: { type: "string", default: "8,14,15,16,20" },
    tier: { type: "string", default: "simd128" },
    json: { type: "boolean", default: false },
  },
});
const config = {
  samples: Number(values.samples),
  warmup: Number(values.warmup),
  hashes: Number(values.hashes),
  difficulties: values.difficulties.split(",").map(Number),
  tier: values.tier,
};
for (const [name, value] of [
  ["samples", config.samples],
  ["warmup", config.warmup],
  ["hashes", config.hashes],
]) {
  if (!Number.isSafeInteger(value) || value < (name === "warmup" ? 0 : 1)) {
    throw new Error(`Invalid ${name}: ${value}`);
  }
}
if (config.hashes % 1024 !== 0 || config.hashes > 0xfffffc00) {
  throw new Error("Invalid hashes: use a multiple of 1024 below 2^32");
}
if (config.difficulties.some((d) => !Number.isInteger(d) || d < 0 || d > 24)) {
  throw new Error("Invalid difficulties: use integers from 0 to 24");
}
if (!["mvp", "baseline", "simd128"].includes(config.tier))
  throw new Error("Invalid tier");

const interpreterBytes = await readFile(
  new URL(
    `../../../web/static/wasm/${config.tier}/hashx.wasm`,
    import.meta.url,
  ),
);
const sha256 = (bytes) => createHash("sha256").update(bytes).digest("hex");
const environment = {
  runtime: process.version,
  v8: process.versions.v8,
  platform: platform(),
  arch: arch(),
  cpu: cpus()[0]?.model,
  threads: 1,
  interpreterSha256: sha256(interpreterBytes),
  emitterSha256: sha256(
    await readFile(
      new URL("../../../web/js/lib/hashx-jit.mjs", import.meta.url),
    ),
  ),
};
const stop = new Error("bounded search complete");

async function measure(kind, challenge, difficulty) {
  let stopAt = Infinity;
  let completedHashes = 0;
  const setupStart = performance.now();
  const bytes = kind === "jit" ? buildModule(challenge) : interpreterBytes;
  const emitMs = kind === "jit" ? performance.now() - setupStart : 0;
  const module = await WebAssembly.compile(bytes);
  const instance = await WebAssembly.instantiate(module, {
    anubis: {
      anubis_update_nonce(nonce) {
        if (nonce >>> 0 >= stopAt) {
          completedHashes = nonce >>> 0;
          throw stop;
        }
      },
    },
  });
  const ex = instance.exports;
  new Uint8Array(ex.memory.buffer).set(challenge, ex.data_ptr());
  ex.set_data_length(challenge.length);
  const setupMs = performance.now() - setupStart;

  const solveStart = performance.now();
  const nonce = ex.anubis_work(difficulty, 0, 1) >>> 0;
  const solveMs = performance.now() - solveStart;
  const digest = Buffer.from(
    new Uint8Array(
      ex.memory.buffer,
      ex.result_hash_ptr(),
      ex.result_hash_size(),
    ),
  );

  // Difficulty 256 makes a hit negligible. Stop through the normal progress
  // callback after exactly N failed hashes, without adding a benchmark ABI.
  function scan(count) {
    stopAt = count;
    try {
      ex.anubis_work(256, 0, 1);
      throw new Error("Unexpected difficulty-256 proof during bounded search");
    } catch (err) {
      if (err !== stop) throw err;
      return completedHashes;
    }
  }
  // Warm the emitted Wasm function separately from its first real solve.
  scan(8192);
  const steadyStart = performance.now();
  const hashes = scan(config.hashes);
  const steadyMs = performance.now() - steadyStart;
  assert.equal(hashes, config.hashes, "bounded search hash count");
  return {
    ex,
    nonce,
    digest,
    timing: {
      setupMs,
      emitMs,
      solveMs,
      totalMs: setupMs + solveMs,
      hashes,
      steadyMs,
      mhashPerSecond: hashes / steadyMs / 1000,
    },
  };
}

function median(values) {
  const sorted = [...values].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  return sorted.length % 2 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
}

const results = [];
for (const bytes of [32, 64]) {
  for (const difficulty of config.difficulties) {
    const samples = [];
    for (let i = 0; i < config.warmup + config.samples; i++) {
      // Unique programs prevent identical emitted bytes hitting V8's module
      // cache. Interpreter bytes remain reusable, as they are in the app.
      const challenge = createHash("sha512")
        .update(`anubis-hashx-bench:v1:${bytes}:${difficulty}:${i}`)
        .digest()
        .subarray(0, bytes);
      const measured = {};
      for (const kind of i % 2
        ? ["jit", "interpreter"]
        : ["interpreter", "jit"]) {
        measured[kind] = await measure(kind, challenge, difficulty);
      }
      const { interpreter, jit } = measured;
      assert.equal(jit.nonce, interpreter.nonce, "nonce parity");
      assert.deepEqual(jit.digest, interpreter.digest, "digest parity");
      const ex = interpreter.ex;
      new Uint8Array(ex.memory.buffer).set(
        jit.digest,
        ex.verification_hash_ptr(),
      );
      assert.equal(
        ex.anubis_validate(jit.nonce, difficulty),
        1,
        "interpreter verification",
      );
      if (i >= config.warmup)
        samples.push({
          challenge: challenge.toString("hex"),
          nonce: jit.nonce,
          proofVerified: true,
          interpreter: interpreter.timing,
          jit: jit.timing,
        });
    }
    const summary = {};
    for (const kind of ["interpreter", "jit"]) {
      summary[kind] = Object.fromEntries(
        ["setupMs", "emitMs", "solveMs", "totalMs", "mhashPerSecond"].map(
          (key) => [key, median(samples.map((sample) => sample[kind][key]))],
        ),
      );
    }
    const row = {
      bytes,
      difficulty,
      ...summary,
      totalSpeedup: summary.interpreter.totalMs / summary.jit.totalMs,
      throughputSpeedup:
        summary.jit.mhashPerSecond / summary.interpreter.mhashPerSecond,
      samples,
    };
    results.push(row);
    console.error(
      `${bytes} bytes, difficulty ${difficulty}: ${row.totalSpeedup.toFixed(2)}x including setup; ${row.throughputSpeedup.toFixed(2)}x throughput`,
    );
  }
}
const report = {
  environment,
  config,
  methodology: {
    summary:
      "Medians across fresh deterministic challenges; alternating execution order",
    setup:
      "Emission (JIT only), compilation, instantiation, and challenge copy; engine caches allowed",
    solve: "First anubis_work call, before throughput warmup",
    steady:
      "8192 warmup hashes followed by a fixed hash count; includes progress callbacks",
    excluded:
      "Disk reads, module imports, network, worker startup, verification",
    scope: "Single-thread Node/V8; not a browser end-to-end measurement",
  },
  results,
};
if (values.json) {
  console.log(JSON.stringify(report, null, 2));
} else {
  console.log(environment);
  console.log(report.methodology);
  console.table(
    results.map((row) => ({
      bytes: row.bytes,
      difficulty: row.difficulty,
      "interpreter total ms": row.interpreter.totalMs.toFixed(2),
      "JIT setup ms": row.jit.setupMs.toFixed(2),
      "JIT solve ms": row.jit.solveMs.toFixed(2),
      "JIT total ms": row.jit.totalMs.toFixed(2),
      "total speedup": row.totalSpeedup.toFixed(2),
      "interpreter Mhash/s": row.interpreter.mhashPerSecond.toFixed(2),
      "JIT Mhash/s": row.jit.mhashPerSecond.toFixed(2),
      "throughput speedup": row.throughputSpeedup.toFixed(2),
    })),
  );
}
