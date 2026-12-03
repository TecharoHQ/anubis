import * as interpreter from "../gen/wasm2js/hashwx.wasm.js";
import { HashWXExports, hashWXSeed, nonceString } from "@lib/hashwx";
import { hexToUint8Array, uint8ArrayToHex } from "@lib/wasm";
import { WorkerArgs } from "@lib/worker";

interface Args extends WorkerArgs {
  module: WebAssembly.Module | null;
}

let stopped = false;
const channel = new MessageChannel();
const yieldControl = () =>
  new Promise<void>((resolve) => {
    channel.port1.onmessage = () => resolve();
    channel.port2.postMessage(null);
  });

addEventListener(
  "message",
  async ({ data: args }: MessageEvent<Args | "stop">) => {
    if (args === "stop") {
      stopped = true;
      postMessage("stopped");
      close();
      return;
    }
    try {
      const { data, difficulty, threads, nonce, module } = args;
      const challenge = hexToUint8Array(data);
      if (
        challenge.length !== 64 ||
        !Number.isInteger(difficulty) ||
        difficulty < 1 ||
        difficulty > 64
      ) {
        throw new Error("invalid HashWX challenge");
      }
      let compiled = module !== null;
      const wasm = compiled
        ? ((await WebAssembly.instantiate(module!, {}))
            .exports as unknown as HashWXExports)
        : (interpreter as unknown as HashWXExports);
      wasm._initialize();
      if (wasm.hwx_init(compiled ? 1 : 0) !== 1)
        throw new Error("HashWX allocation failed");

      // Each worker owns entire 65,536-nonce epochs to avoid duplicate compilation.
      let low = (nonce * 65536) >>> 0;
      let high = Math.floor(nonce / 65536);
      let attempts = 0;
      for (;;) {
        const seed = hashWXSeed(challenge, low, high);
        new Uint8Array(wasm.memory.buffer, wasm.hwx_seed_ptr(), 32).set(seed);
        wasm.hwx_make();
        let execute: (() => void) | undefined;
        if (compiled) {
          try {
            const generated = new WebAssembly.Module(
              new Uint8Array(
                wasm.memory.buffer,
                wasm.hwx_code_ptr(),
                wasm.hwx_code_size(),
              ),
            );
            const instance = new WebAssembly.Instance(generated, {
              env: { memory: wasm.memory },
            });
            const run = instance.exports.exec as (
              registers: number,
              scratchpad: number,
            ) => void;
            const registers = wasm.hwx_registers_ptr();
            const scratchpad = wasm.hwx_memory_ptr();
            execute = () => run(registers, scratchpad);
          } catch (err) {
            console.warn(
              "anubis: generated HashWX compilation failed, using interpreter",
              err,
            );
            compiled = false;
            if (wasm.hwx_init(0) !== 1)
              throw new Error("HashWX allocation failed");
            new Uint8Array(wasm.memory.buffer, wasm.hwx_seed_ptr(), 32).set(
              seed,
            );
            wasm.hwx_make();
          }
        }
        for (let offset = 0; offset < 65536; offset++) {
          const candidate = (low + offset) >>> 0;
          let valid: number;
          if (compiled) {
            wasm.hwx_begin(candidate, high);
            execute!();
            valid = wasm.hwx_finish(difficulty);
          } else {
            valid = wasm.hwx_eval(candidate, high, difficulty);
          }
          attempts++;
          if (valid) {
            postMessage({
              hash: uint8ArrayToHex(
                new Uint8Array(wasm.memory.buffer, wasm.hwx_result_ptr(), 8),
              ),
              nonce: nonceString(candidate, high),
              difficulty,
            });
            return;
          }
          if (attempts % 1024 === 0) {
            if (nonce === 0) postMessage(attempts * threads);
            await yieldControl();
            if (stopped) return;
          }
        }
        const next = low + threads * 65536;
        high += Math.floor(next / 4294967296);
        if (high > 0xffffffff) throw new Error("HashWX nonce space exhausted");
        low = next >>> 0;
      }
    } catch (err) {
      postMessage({ error: String(err) });
    }
  },
);
