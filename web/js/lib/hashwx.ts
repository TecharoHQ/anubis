import { Sha256 } from "@aws-crypto/sha256-js";

export interface HashWXExports {
  memory: { buffer: ArrayBuffer };
  _initialize: () => void;
  hwx_init: (compiled: number) => number;
  hwx_seed_ptr: () => number;
  hwx_result_ptr: () => number;
  hwx_make: () => void;
  hwx_eval: (low: number, high: number, bits: number) => number;
  hwx_begin: (low: number, high: number) => void;
  hwx_finish: (bits: number) => number;
  hwx_code_ptr: () => number;
  hwx_code_size: () => number;
  hwx_registers_ptr: () => number;
  hwx_memory_ptr: () => number;
}

export function hashWXSeed(
  data: Uint8Array,
  low: number,
  high: number,
): Uint8Array {
  const domain = new TextEncoder().encode("anubis/hashwx/v1\0");
  const input = new Uint8Array(domain.length + data.length + 8);
  input.set(domain);
  input.set(data, domain.length);
  const view = new DataView(input.buffer);
  view.setUint32(
    domain.length + data.length,
    (low >>> 16) | (high << 16),
    true,
  );
  view.setUint32(domain.length + data.length + 4, high >>> 16, true);
  const hash = new Sha256();
  hash.update(input);
  return hash.digestSync();
}

// Divide two uint32 words by ten without crossing Number's exact-integer range.
export function nonceString(low: number, high: number): string {
  let result = "";
  do {
    const remainder = (high % 10) * 4294967296 + low;
    result = String(remainder % 10) + result;
    low = Math.floor(remainder / 10);
    high = Math.floor(high / 10);
  } while (low !== 0 || high !== 0);
  return result;
}
