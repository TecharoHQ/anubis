import {
  ProgressCallback,
  ProcessOptions,
  ProcessResult,
  defaultThreads,
  runWorkers,
} from "@lib/worker";
import { hexToUint8Array } from "@lib/wasm";
import isWASMSupported from "@lib/wasm-supported";
import wasm from "./wasm";

// Deriving the program costs ~36 ms once. Below this the interpreter finishes
// sooner than the emitter can start, so keep it on the interpreter; above it
// the specialized module wins (about 3x at 15, 7x at 20).
const HASHX_JIT_MIN_DIFFICULTY = 15;

/**
 * HashX has a fixed 512-instruction program for the whole challenge, so the
 * interpreter's dispatch per instruction is avoidable: derive that program from
 * the challenge bytes, emit a wasm module with it baked in, and run that. The
 * emitted module has the same anubis_work/data_ptr/result_hash_* ABI as the
 * interpreter, so the existing worker runs it unchanged.
 *
 * If derivation or compilation fails for any reason, fall back to the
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
    try {
      const jit = (await import(
        `${options.basePrefix}/.within.website/x/cmd/anubis/static/js/lib/hashx-jit.mjs?cacheBuster=${options.version}`
      )) as { buildModule: (challenge: Uint8Array) => Uint8Array };
      const module = await WebAssembly.compile(
        jit.buildModule(hexToUint8Array(data)),
      );

      return await runWorkers({
        webWorkerURL: `${options.basePrefix}/.within.website/x/cmd/anubis/static/js/worker/wasm.mjs?cacheBuster=${options.version}`,
        message: { data, difficulty, algorithm: options.algorithm, module },
        threads,
        signal,
        progressCallback,
      });
    } catch (err) {
      console.warn(
        "anubis: HashX JIT failed, falling back to the interpreter",
        err,
      );
    }
  }

  return wasm(options, data, difficulty, signal, progressCallback, threads);
}
