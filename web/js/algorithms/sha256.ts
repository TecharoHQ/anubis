import {
  ProgressCallback,
  ProcessOptions,
  ProcessResult,
  defaultThreads,
  createWorkerSpawner,
} from "@lib/worker";
import isWASMSupported from "@lib/wasm-supported";
import { fetchWithBackoff, isAbortError } from "@lib/backoff";
import wasm, { compileAlgorithm } from "./wasm";

// Below this difficulty the GPU's dispatch and shader-compilation overhead costs
// more than the search, so the CPU kernel stays in front.
const GPU_MIN_DIFFICULTY = 22;

// A GPU dispatch that never reports back must not strand the challenge page.
// The first message arrives after shader compilation and the self-check, which
// can take a few seconds on a cold shader cache.
const GPU_STALL_MS = 60_000;

type GpuAttempt = ProcessResult | null | "load-error";

// processGPU runs a single worker: the GPU is one device, so handing it to
// several workers would only make them contend. A demotion (no adapter, shader
// compile failure, self-check mismatch, device loss, or a hit the Rust module
// rejects) resolves to null so the caller falls back to wasm.ts.
const processGPU = async (
  options: ProcessOptions,
  data: string,
  difficulty: number,
  signal: AbortSignal | null,
  progressCallback: ProgressCallback | undefined,
): Promise<ProcessResult | null> => {
  if (difficulty < GPU_MIN_DIFFICULTY) {
    return null;
  }
  if (typeof navigator === "undefined" || !("gpu" in navigator)) {
    return null;
  }

  const { basePrefix, version } = options;
  const module = await compileAlgorithm(options, signal);
  const code = await (
    await fetchWithBackoff(
      `${basePrefix}/.within.website/x/cmd/anubis/static/wgpu/sha256.wgsl?cacheBuster=${version}`,
      { signal },
    )
  ).text();
  const spawner = await createWorkerSpawner(
    `${basePrefix}/.within.website/x/cmd/anubis/static/js/worker/webgpu.mjs?cacheBuster=${version}`,
    signal,
  );

  const attempt = (): Promise<GpuAttempt> =>
    new Promise<GpuAttempt>((resolve, reject) => {
      let settled = false;
      let sawOutput = false;
      let watchdog: ReturnType<typeof setTimeout> | undefined;
      let worker: Worker;

      try {
        worker = spawner.spawn();
      } catch {
        resolve("load-error");
        return;
      }

      const cleanup = () => {
        clearTimeout(watchdog);
        worker.onmessage = null;
        worker.onerror = null;
        worker.onmessageerror = null;
        worker.terminate();
        signal?.removeEventListener("abort", onAbort);
      };
      const finish = (done: () => void) => {
        if (settled) {
          return;
        }
        settled = true;
        cleanup();
        done();
      };
      const onAbort = () =>
        finish(() => reject(new DOMException("Aborted", "AbortError")));
      const arm = () => {
        clearTimeout(watchdog);
        watchdog = setTimeout(() => {
          console.warn(
            "anubis: WebGPU SHA-256 went quiet, falling back to WebAssembly",
          );
          finish(() => resolve(null));
        }, GPU_STALL_MS);
      };

      if (signal?.aborted) {
        onAbort();
        return;
      }
      signal?.addEventListener("abort", onAbort, { once: true });

      worker.onmessage = (event) => {
        sawOutput = true;
        arm();
        const payload = event.data;
        if (typeof payload === "number") {
          progressCallback?.(payload);
          return;
        }
        if (payload?.software === true) {
          // Bind the marker to this challenge so stale cookies cannot reject
          // a later challenge. Keep it when GPU work falls back to WASM.
          const path = `${basePrefix}/.within.website/x/cmd/anubis/api/pass-challenge`;
          const secure = location.protocol === "https:" ? "; Secure" : "";
          document.cookie = `techaro.lol-anubis-webgpu-software=${encodeURIComponent(data)}; Path=${path}; SameSite=Lax${secure}`;
          return;
        }
        if (payload?.demote) {
          console.warn(`anubis: WebGPU SHA-256 demoted: ${payload.demote}`);
          finish(() => resolve(null));
          return;
        }
        if (payload?.error) {
          finish(() => resolve(null));
          return;
        }
        finish(() => resolve(payload as ProcessResult));
      };

      // A worker that dies before producing anything is usually a CSP that
      // forbids blob: workers. Report that separately so the spawner can retry
      // with its direct URL instead of giving up on WebGPU for this site.
      const loadFailure = () => {
        finish(() => resolve(sawOutput ? null : "load-error"));
      };
      worker.onerror = loadFailure;
      worker.onmessageerror = loadFailure;

      arm();
      worker.postMessage({ data, difficulty, module, code });
    });

  try {
    let result = await attempt();
    if (result === "load-error" && spawner.demote()) {
      result = await attempt();
    }
    return result === "load-error" ? null : result;
  } finally {
    spawner.dispose();
  }
};

// process runs the fastest available SHA-256 implementation:
//
//   1. WebGPU above GPU_MIN_DIFFICULTY, self-checked against the Rust module and
//      with every hit re-validated by it;
//   2. the Rust module (wasm.ts), which is four lanes wide when the simd128 tier
//      is selected and is also the server's authority;
//   3. wasm2js, for browsers without WebAssembly.
export default async function process(
  options: ProcessOptions,
  data: string,
  difficulty: number = 5,
  signal: AbortSignal | null = null,
  progressCallback?: ProgressCallback,
  threads: number = defaultThreads(),
): Promise<ProcessResult> {
  if (isWASMSupported) {
    try {
      const gpu = await processGPU(
        options,
        data,
        difficulty,
        signal,
        progressCallback,
      );
      if (gpu !== null) {
        return gpu;
      }
    } catch (err) {
      if (isAbortError(err)) {
        throw err;
      }
      console.warn("anubis: WebGPU SHA-256 fell back", err);
    }
  }

  return wasm(options, data, difficulty, signal, progressCallback, threads);
}
