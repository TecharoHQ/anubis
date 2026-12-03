import assert from "node:assert/strict";
import { test } from "node:test";
import {
  summarize,
  compare,
  successfulSHATier,
  isCompiledHashWX,
} from "./hashwx-stats.mjs";

test("rates use total measured work rather than an unweighted average", () => {
  const result = summarize([
    { attempts: 100, workerMs: 10, wallMs: 20 },
    { attempts: 900, workerMs: 30, wallMs: 40 },
  ]);
  assert.equal(result.attempts, 1000);
  assert.equal(result.workerHashesPerSecond, 25000);
  assert.equal(result.wallHashesPerSecond, 1000 / 0.06);
});

test("fourfold per-attempt cost subtracts two difficulty bits", () => {
  const sha = summarize([{ attempts: 1024, workerMs: 2, wallMs: 4 }]);
  const hwx = summarize([{ attempts: 256, workerMs: 2, wallMs: 4 }]);
  const result = compare(sha, hwx, 20);
  assert.equal(result.costRatio, 4);
  assert.equal(result.bitsToSubtract, 2);
  assert.equal(result.equivalentHashWXBits, 18);
  assert.equal(result.roundedHashWXBits, 18);
});

test("equal throughput preserves bit difficulty", () => {
  const sample = summarize([{ attempts: 100, workerMs: 10, wallMs: 10 }]);
  assert.equal(compare(sample, sample, 22).equivalentHashWXBits, 22);
});

test("invalid and empty observations fail instead of producing a factor", () => {
  for (const rows of [
    [],
    [{ attempts: 0, workerMs: 1, wallMs: 1 }],
    [{ attempts: 1, workerMs: 0, wallMs: 1 }],
    [{ attempts: 1, workerMs: NaN, wallMs: 1 }],
    [{ attempts: 1, workerMs: 2, wallMs: 1 }],
  ]) {
    assert.throws(() => summarize(rows));
  }
});

test("SHA tier accounting follows the final successful compile", () => {
  assert.equal(
    successfulSHATier([
      "/wasm/simd128/sha256.wasm",
      "/wasm/baseline/sha256.wasm",
    ]),
    "baseline",
  );
  assert.equal(
    successfulSHATier(["/wasm/simd128/sha256.wasm", "/wasm/mvp/sha256.wasm"]),
    "mvp",
  );
  assert.equal(successfulSHATier([]), undefined);
});

test("generated compilation does not hide an interpreted HashWX fallback", () => {
  assert.equal(
    isCompiledHashWX({ benchmarkPrograms: 1, benchmarkInterpreterCalls: 0 }),
    true,
  );
  assert.equal(
    isCompiledHashWX({ benchmarkPrograms: 1, benchmarkInterpreterCalls: 1 }),
    false,
  );
  assert.equal(
    isCompiledHashWX({ benchmarkPrograms: 0, benchmarkInterpreterCalls: 0 }),
    false,
  );
});

test("conversion respects fast's four-bit difficulty steps", async () => {
  const { equivalentDifficulty } = await import("./hashwx-stats.mjs");
  const reference = { workerHashesPerSecond: 1024 };
  const candidate = { workerHashesPerSecond: 64 };
  assert.deepEqual(equivalentDifficulty(reference, candidate, 20, "fast"), {
    bits: 16,
    difficulty: 4,
    difficultyUnits: "hex digits",
  });
  assert.deepEqual(equivalentDifficulty(reference, candidate, 20, "argon2id"), {
    bits: 16,
    difficulty: 16,
    difficultyUnits: "bits",
  });
  assert.equal(
    equivalentDifficulty(reference, { workerHashesPerSecond: 1 }, 2, "fast")
      .difficulty,
    null,
  );
});

test("tier selection works for every Rust algorithm", async () => {
  const { successfulWASMTier } = await import("./hashwx-stats.mjs");
  assert.equal(
    successfulWASMTier(
      ["/wasm/simd128/hashx.wasm", "/wasm/mvp/hashx.wasm"],
      "hashx",
    ),
    "mvp",
  );
  assert.equal(
    successfulWASMTier(["/wasm/baseline/argon2id.wasm"], "argon2id"),
    "baseline",
  );
  assert.equal(
    successfulWASMTier(["/wasm/mvp/sha256.wasm"], "hashx"),
    undefined,
  );
});
