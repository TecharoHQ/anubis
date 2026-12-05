import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("./bench.mjs", import.meta.url));

test("benchmark reports checked proofs and exactly bounded throughput work", () => {
  const report = JSON.parse(
    execFileSync(
      process.execPath,
      [
        script,
        "--samples=2",
        "--warmup=0",
        "--hashes=1024",
        "--difficulties=8",
        "--json",
      ],
      { encoding: "utf8" },
    ),
  );
  assert.equal(report.environment.runtime, process.version);
  assert.equal(report.config.tier, "simd128");
  assert.equal(report.results.length, 2);
  assert.deepEqual(
    report.results.map((row) => row.bytes),
    [32, 64],
  );
  for (const row of report.results) {
    assert.equal(row.difficulty, 8);
    assert.equal(row.samples.length, 2);
    assert.equal(
      new Set(row.samples.map((sample) => sample.challenge)).size,
      2,
    );
    for (const sample of row.samples) {
      assert.equal(sample.proofVerified, true);
      assert.ok(Number.isInteger(sample.nonce));
      for (const kind of ["interpreter", "jit"]) {
        const timing = sample[kind];
        assert.equal(timing.hashes, 1024);
        assert.ok(timing.setupMs >= 0);
        assert.ok(timing.solveMs > 0);
        assert.equal(timing.totalMs, timing.setupMs + timing.solveMs);
        assert.ok(timing.mhashPerSecond > 0);
      }
      assert.ok(sample.jit.emitMs > 0);
    }
    assert.ok(row.totalSpeedup > 0);
    assert.ok(row.throughputSpeedup > 0);
  }
});

for (const argument of [
  "--samples=0",
  "--warmup=-1",
  "--hashes=1000",
  "--difficulties=32",
  "--tier=unknown",
]) {
  test(`rejects invalid benchmark setting ${argument}`, () => {
    const result = spawnSync(process.execPath, [script, argument], {
      encoding: "utf8",
    });
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /invalid/i);
  });
}
