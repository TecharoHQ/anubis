import assert from "node:assert/strict";
import { test } from "node:test";
import { messageWords, template, wordsToBytes } from "../lib/sha256-webgpu.ts";

// expectedMessage builds the padded SHA-256 input independently of the shader's
// host math: challenge || nonce || 0x80 || zeros || 64-bit bit length.
const expectedMessage = (challenge, nonce, littleEndian) => {
  const total = challenge.length + 4;
  const blocks = Math.ceil((total + 9) / 64);
  const out = Buffer.alloc(blocks * 64);
  Buffer.from(challenge).copy(out, 0);
  const n = Buffer.alloc(4);
  if (littleEndian) {
    n.writeUInt32LE(nonce >>> 0);
  } else {
    n.writeUInt32BE(nonce >>> 0);
  }
  n.copy(out, challenge.length);
  out[total] = 0x80;
  out.writeUInt32BE((total * 8) >>> 0, out.length - 4);
  return out;
};

const challengeOf = (length, lastByte) => {
  const bytes = new Uint8Array(length);
  for (let i = 0; i < length; i++) {
    bytes[i] = (i * 37 + 11) & 0xff;
  }
  bytes[length - 1] = lastByte;
  return bytes;
};

const nonces = [0, 1, 12345, 0xdeadbeef];

for (const length of [32, 33, 34, 35, 55, 63]) {
  for (const lastByte of [0x11, 0x91]) {
    const challenge = challengeOf(length, lastByte);
    const littleEndian = lastByte >= 0x80;
    for (const nonce of nonces) {
      test(`length=${length} last=0x${lastByte.toString(16)} nonce=0x${nonce.toString(16)}`, () => {
        const tpl = template(challenge);
        const got = Buffer.from(wordsToBytes(messageWords(tpl, nonce)));
        const want = expectedMessage(challenge, nonce, littleEndian);
        assert.equal(tpl.swap, littleEndian ? 1 : 0);
        assert.equal(tpl.blocks, want.length / 64);
        assert.deepEqual(got, want);
      });
    }
  }
}
