import {
  ProgressCallback,
  ProcessOptions,
  ProcessResult,
  defaultThreads,
  runWorkers,
} from "@lib/worker";
import { hexToUint8Array } from "@lib/wasm";
import { isAbortError } from "@lib/backoff";
import isWASMSupported from "@lib/wasm-supported";
import wasm from "./wasm";

// At low difficulty, preparing a specialized module can cost more than solving.
const HASHX_JIT_MIN_DIFFICULTY = 15;

// Dynamic imports cannot cancel their download. Reject the solve promptly and
// skip emission if the import completes after cancellation.
function prepareModule(
  options: ProcessOptions,
  data: string,
  signal: AbortSignal | null,
): Promise<WebAssembly.Module> {
  return new Promise((resolve, reject) => {
    const onAbort = () => {
      signal?.removeEventListener("abort", onAbort);
      reject(new DOMException("Aborted", "AbortError"));
    };
    if (signal?.aborted) {
      onAbort();
      return;
    }
    signal?.addEventListener("abort", onAbort, { once: true });

    import(
      `${options.basePrefix}/.within.website/x/cmd/anubis/static/js/lib/hashx-jit.mjs?cacheBuster=${options.version}`
    )
      .then((jit) => {
        if (signal?.aborted) throw new DOMException("Aborted", "AbortError");
        return WebAssembly.compile(jit.buildModule(hexToUint8Array(data)));
      })
      .then(resolve, reject)
      .finally(() => signal?.removeEventListener("abort", onAbort));
  });
}

/**
 * HashX has a fixed 512-instruction program for the whole challenge, so the
 * interpreter's dispatch per instruction is avoidable: derive that program from
 * the challenge bytes, emit a wasm module with it baked in, and run that. The
 * emitted module has the same anubis_work/data_ptr/result_hash_* ABI as the
 * interpreter, so the existing worker runs it unchanged.
 *
 * If loading, derivation, or compilation fails, fall back to the
 * interpreter that the server also uses.
 */
export default async function process(
  options: ProcessOptions,
  data: string,
  difficulty: number = 5,
  signal: AbortSignal | null = null,
  progressCallback?: ProgressCallback,
  threads: number = defaultThreads(),
): Promise<ProcessResult> {
  // The emitter uses BigInt literals, which are ES2020 syntax. It is built as
  // a separate es2020 asset and only loaded when the engine can parse it;
  // older engines keep the interpreter instead of failing on the whole bundle.
  if (
    isWASMSupported &&
    typeof BigInt === "function" &&
    difficulty >= HASHX_JIT_MIN_DIFFICULTY
  ) {
    let module: WebAssembly.Module;
    try {
      module = await prepareModule(options, data, signal);
    } catch (err) {
      if (isAbortError(err) || signal?.aborted) throw err;
      console.warn(
        "anubis: HashX JIT preparation failed, using the interpreter",
        err,
      );
      return wasm(options, data, difficulty, signal, progressCallback, threads);
    }

    return runWorkers({
      webWorkerURL: `${options.basePrefix}/.within.website/x/cmd/anubis/static/js/worker/wasm.mjs?cacheBuster=${options.version}`,
      message: { data, difficulty, algorithm: options.algorithm, module },
      threads,
      signal,
      progressCallback,
    });
  }

  return wasm(options, data, difficulty, signal, progressCallback, threads);
}
