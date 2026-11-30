import { fetchWithBackoff } from "@lib/backoff";
import {
  defaultThreads,
  runWorkers,
  ProcessOptions,
  ProgressCallback,
  ProcessResult,
} from "@lib/worker";
import isWASMSupported from "@lib/wasm-supported";

export default async function process(
  options: ProcessOptions,
  data: string,
  difficulty: number,
  signal: AbortSignal | null = null,
  progressCallback?: ProgressCallback,
  threads: number = defaultThreads(),
): Promise<ProcessResult> {
  if (!Number.isInteger(difficulty) || difficulty < 1 || difficulty > 64) {
    throw new Error("invalid HashWX difficulty");
  }
  if (!Number.isInteger(threads) || threads < 1 || threads > 65535) {
    throw new Error("invalid HashWX worker count");
  }
  const { basePrefix, version } = options;
  let module: WebAssembly.Module | null = null;
  if (isWASMSupported) {
    const response = await fetchWithBackoff(
      `${basePrefix}/.within.website/x/cmd/anubis/static/hashwx/hashwx.wasm?cacheBuster=${version}`,
      { signal },
    );
    const bytes = await response.arrayBuffer();
    try {
      module = await WebAssembly.compile(bytes);
    } catch (err) {
      // CSP and old engines may forbid compilation. The interpreter proves the same work.
      console.warn("anubis: HashWX compilation failed, using JavaScript", err);
    }
  }
  const stops: Promise<void>[] = [];
  try {
    return await runWorkers({
      webWorkerURL: `${basePrefix}/.within.website/x/cmd/anubis/static/js/worker/hashwx.mjs?cacheBuster=${version}`,
      message: { data, difficulty, module },
      threads,
      signal,
      progressCallback,
      stopWorker: (worker) => {
        stops.push(stopWorker(worker));
      },
    });
  } finally {
    await Promise.all(stops);
  }
}

// Firefox can crash when a worker is terminated during generated-WASM execution.
// Let the worker leave WASM and close itself before the caller navigates away.
function stopWorker(worker: Worker): Promise<void> {
  return new Promise((resolve) => {
    const timeout = setTimeout(() => {
      worker.onmessage = null;
      worker.terminate();
      resolve();
    }, 1000);
    worker.onmessage = (event) => {
      if (event.data !== "stopped") return;
      clearTimeout(timeout);
      worker.onmessage = null;
      resolve();
    };
    try {
      worker.postMessage("stop");
    } catch {
      clearTimeout(timeout);
      worker.terminate();
      resolve();
    }
  });
}
