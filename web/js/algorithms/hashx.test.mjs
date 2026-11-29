import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";

import { buildModule } from "../lib/hashx-jit.mjs";

const interpreter = await readFile(
  new URL("../../static/wasm/simd128/hashx.wasm", import.meta.url),
);

const challenges = [
  Buffer.from(
    "6a1f8c2e4d0b9a7f3c5e2d1b0a9f8e7d6c5b4a39281706f5e4d3c2b1a09f8e7d",
    "hex",
  ),
  Buffer.alloc(64, 0x2a),
  Buffer.alloc(32, 0x5c),
  Buffer.from(
    "00112233445566778899aabbccddeeff0f1e2d3c4b5a69788796a5b4c3d2e1f0",
    "hex",
  ),
];

function leadingZeroBits(bytes) {
  let bits = 0;
  for (const byte of bytes) {
    if (byte === 0) {
      bits += 8;
      continue;
    }
    bits += Math.clz32(byte) - 24;
    break;
  }
  return bits;
}

async function instance(bytes, onUpdate = () => {}) {
  const module = await WebAssembly.compile(bytes);
  const { exports } = await WebAssembly.instantiate(module, {
    anubis: { anubis_update_nonce: onUpdate },
  });
  return exports;
}

function setChallenge(exports, challenge) {
  new Uint8Array(exports.memory.buffer).set(challenge, exports.data_ptr());
  exports.set_data_length(challenge.length);
}

function digest(exports) {
  return Buffer.from(
    new Uint8Array(
      exports.memory.buffer,
      exports.result_hash_ptr(),
      exports.result_hash_size(),
    ),
  );
}

test("the emitted module has the ABI and the progress import", async () => {
  const module = await WebAssembly.compile(buildModule(challenges[0]));
  const imports = WebAssembly.Module.imports(module);
  assert.deepEqual(imports, [
    { module: "anubis", name: "anubis_update_nonce", kind: "function" },
  ]);

  const exports = WebAssembly.Module.exports(module).map((entry) => entry.name);
  for (const name of [
    "memory",
    "anubis_work",
    "data_ptr",
    "set_data_length",
    "result_hash_ptr",
    "result_hash_size",
  ]) {
    assert.ok(exports.includes(name), `missing export ${name}`);
  }
});

test("emits the same bytes for the same challenge", () => {
  assert.deepEqual(buildModule(challenges[0]), buildModule(challenges[0]));
});

for (const challenge of challenges) {
  test(`matches the interpreter on a ${challenge.length}-byte challenge`, async () => {
    const reference = await instance(interpreter);
    setChallenge(reference, challenge);

    let updates = 0;
    const jit = await instance(buildModule(challenge), () => {
      updates++;
    });
    setChallenge(jit, challenge);

    for (const difficulty of [8, 16, 20]) {
      const expectedNonce = reference.anubis_work(difficulty, 0, 1) >>> 0;
      const expectedDigest = digest(reference);

      updates = 0;
      const gotNonce = jit.anubis_work(difficulty, 0, 1) >>> 0;
      const gotDigest = digest(jit);

      assert.equal(
        gotNonce,
        expectedNonce,
        `nonce at difficulty ${difficulty}`,
      );
      assert.deepEqual(
        gotDigest,
        expectedDigest,
        `digest at difficulty ${difficulty}`,
      );
      assert.ok(
        leadingZeroBits(gotDigest) >= difficulty,
        `difficulty ${difficulty} proof`,
      );
      // A hit inside the first 1024-nonce window has no window crossing yet.
      assert.ok(
        updates > 0 || expectedNonce < 1024,
        "the progress callback should have been called after a window",
      );
    }
  });
}
