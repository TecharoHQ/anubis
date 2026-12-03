export function summarize(samples) {
  if (!samples.length) throw new Error("no benchmark samples");
  let attempts = 0,
    workerMs = 0,
    wallMs = 0;
  for (const sample of samples) {
    if (
      !Number.isSafeInteger(sample.attempts) ||
      sample.attempts <= 0 ||
      !Number.isFinite(sample.workerMs) ||
      sample.workerMs <= 0 ||
      !Number.isFinite(sample.wallMs) ||
      sample.wallMs < sample.workerMs
    ) {
      throw new Error("invalid benchmark observation");
    }
    attempts += sample.attempts;
    workerMs += sample.workerMs;
    wallMs += sample.wallMs;
  }
  const sorted = samples.map((s) => s.wallMs).sort((a, b) => a - b);
  return {
    samples: samples.length,
    attempts,
    workerMs,
    wallMs,
    workerHashesPerSecond: attempts / (workerMs / 1000),
    wallHashesPerSecond: attempts / (wallMs / 1000),
    meanWallMs: wallMs / samples.length,
    medianWallMs: sorted[Math.floor(sorted.length / 2)],
    p90WallMs: sorted[Math.ceil(sorted.length * 0.9) - 1],
  };
}

export function compare(sha256, hashwx, referenceBits) {
  const costRatio = sha256.workerHashesPerSecond / hashwx.workerHashesPerSecond;
  const bitsToSubtract = Math.log2(costRatio);
  const equivalentHashWXBits = referenceBits - bitsToSubtract;
  const rounded = Math.round(equivalentHashWXBits);
  return {
    costRatio,
    bitsToSubtract,
    referenceSHA256Bits: referenceBits,
    equivalentHashWXBits,
    roundedHashWXBits: rounded >= 1 && rounded <= 64 ? rounded : null,
  };
}

export function successfulSHATier(requests) {
  return successfulWASMTier(requests, "sha256");
}

export function successfulWASMTier(requests, algorithm) {
  return requests
    .map(
      (url) =>
        url.match(
          new RegExp(`wasm/(simd128|baseline|mvp)/${algorithm}\\.wasm`),
        )?.[1],
    )
    .filter(Boolean)
    .at(-1);
}

export function equivalentDifficulty(
  reference,
  candidate,
  referenceBits,
  algorithm,
) {
  const bits =
    referenceBits -
    Math.log2(
      reference.workerHashesPerSecond / candidate.workerHashesPerSecond,
    );
  const step = algorithm === "fast" ? 4 : 1;
  const rounded = Math.round(bits / step);
  return {
    bits,
    difficulty: rounded >= 1 && rounded * step <= 64 ? rounded : null,
    difficultyUnits: step === 4 ? "hex digits" : "bits",
  };
}

export function isCompiledHashWX(proof) {
  return proof.benchmarkPrograms > 0 && proof.benchmarkInterpreterCalls === 0;
}
