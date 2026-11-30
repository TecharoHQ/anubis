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
