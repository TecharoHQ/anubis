// Host-side message preparation for web/static/wgpu/sha256.wgsl.
//
// The shader hashes four nonces per invocation and expects the padded message
// as big-endian u32 words. The four nonce bytes are not in those words: the
// shader patches them into word wpA (and wpB when the nonce straddles a word)
// using the masks and shifts below. Keep this in sync with patched() in the
// shader.

export interface Template {
  challenge: Uint8Array;
  blocks: number;
  words: Uint32Array;
  wpA: number;
  wpB: number;
  keepA: number;
  shiftA: number;
  keepB: number;
  shiftB: number;
  swap: number;
}

/** Padded message words for a challenge, with the four nonce bytes left out. */
export const template = (challenge: Uint8Array): Template => {
  const len = challenge.length;
  const total = len + 4;
  const blocks = Math.ceil((total + 9) / 64);
  const msg = new Uint8Array(blocks * 64);
  msg.set(challenge, 0);
  msg[len + 4] = 0x80;
  // 64-bit big-endian bit length. Anubis challenges are tiny (32 bytes), so the
  // high word is always zero here.
  const bits = total * 8;
  const end = blocks * 64;
  for (let i = 0; i < 4; i++) msg[end - 1 - i] = (bits >>> (8 * i)) & 0xff;
  for (let i = 4; i < 8; i++) msg[end - 1 - i] = 0;

  const words = new Uint32Array(blocks * 16);
  for (let i = 0; i < words.length; i++) {
    words[i] =
      ((msg[4 * i] << 24) |
        (msg[4 * i + 1] << 16) |
        (msg[4 * i + 2] << 8) |
        msg[4 * i + 3]) >>>
      0;
  }

  const r = len & 3;
  const wpA = len >>> 2;
  let wpB = 0xffffffff;
  let keepA = 0;
  let shiftA = 0;
  let keepB = 0;
  let shiftB = 0;
  if (r > 0) {
    const b = 4 - r;
    keepA = (0xffffffff << (8 * b)) >>> 0;
    shiftA = 8 * r;
    wpB = wpA + 1;
    // The nonce owns the high r bytes of word B, so keep the low 4 - r bytes.
    // (The upstream demo used (1 << (8 * r)) - 1, which only works when the
    // nonce fills word B, i.e. r == 0 or 4; Anubis challenges are 32 bytes, but
    // keep the general case correct.)
    keepB = (0xffffffff >>> (8 * r)) >>> 0;
    shiftB = 8 * b;
  }

  return {
    challenge,
    blocks,
    words,
    wpA,
    wpB,
    keepA,
    shiftA,
    keepB,
    shiftB,
    swap: len > 0 && challenge[len - 1] >= 0x80 ? 1 : 0,
  };
};

/**
 * messageWords returns the words the shader hashes for one nonce, with the
 * nonce already patched in. This mirrors patched() in the shader and exists so
 * the host math can be checked without a GPU.
 */
export const messageWords = (tpl: Template, nonce: number): Uint32Array => {
  const words = tpl.words.slice();
  const v = (tpl.swap ? bswap32(nonce) : nonce) >>> 0;

  words[tpl.wpA] = ((words[tpl.wpA] & tpl.keepA) | (v >>> tpl.shiftA)) >>> 0;
  if (tpl.wpB !== 0xffffffff) {
    words[tpl.wpB] =
      (((v << tpl.shiftB) >>> 0) | (words[tpl.wpB] & tpl.keepB)) >>> 0;
  }
  return words;
};

const bswap32 = (value: number): number =>
  (((value & 0xff) << 24) |
    ((value & 0xff00) << 8) |
    ((value >>> 8) & 0xff00) |
    ((value >>> 24) & 0xff)) >>>
  0;

/** Big-endian bytes, i.e. the message the shader feeds to SHA-256. */
export const wordsToBytes = (words: Uint32Array): Uint8Array => {
  const bytes = new Uint8Array(words.length * 4);
  for (let i = 0; i < words.length; i++) {
    const word = words[i] >>> 0;
    bytes[4 * i] = (word >>> 24) & 0xff;
    bytes[4 * i + 1] = (word >>> 16) & 0xff;
    bytes[4 * i + 2] = (word >>> 8) & 0xff;
    bytes[4 * i + 3] = word & 0xff;
  }
  return bytes;
};
