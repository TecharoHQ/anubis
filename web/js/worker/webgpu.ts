import { hexToUint8Array, uint8ArrayToHex } from "@lib/wasm";
import { template, Template, wordsToBytes } from "@lib/sha256-webgpu";

// SHA-256 on WebGPU. The shader is anubis-solver's webgpu/sha256.wgsl, whose
// ABI is documented at the top of that file: four nonces per invocation, the
// padded message prepared on the host, and a results buffer of 76 u32 words.
//
// The GPU is never trusted on its own. Before searching, the worker hashes a
// handful of known nonces and compares the digests with the Rust module, and
// every hit is re-validated by anubis_validate before it is reported. A driver
// that miscompiles the shader (Intel ANV on gen-12lp is the known case) ends up
// demoting to WebAssembly instead of returning a wrong answer.
const LANES = 4;
const WORKGROUP = 64;
const NONCES_PER_GROUP = LANES * WORKGROUP;
const PARAMS_U32 = 12;
const RESULTS_U32 = 76; // 4 header + 8 nonces + 64 digest words
const MSG_BYTES = 4096;
const SEARCH_WINDOW = 1 << 20;

interface WebGPUExports {
  anubis_work: (
    difficulty: number,
    initialNonce: number,
    iterand: number,
  ) => number;
  anubis_validate: (nonce: number, difficulty: number) => number;
  data_ptr: () => number;
  set_data_length: (len: number) => void;
  result_hash_ptr: () => number;
  result_hash_size: () => number;
  verification_hash_ptr: () => number;
  verification_hash_size: () => number;
  memory: WebAssembly.Memory;
}

interface GpuArgs {
  data: string;
  difficulty: number;
  module: WebAssembly.Module;
  // Fetched on the main thread: a blob-URL worker has no base to resolve a
  // relative asset URL against.
  code: string;
}

const bytesBigEndianToHex = (words: ArrayLike<number>): string =>
  uint8ArrayToHex(wordsToBytes(Uint32Array.from(words)));

const hitsFrom = (
  u32: Uint32Array,
): { total: number; hits: { nonce: number; words: number[] }[] } => {
  const total = u32[0];
  const hits = [];
  for (let slot = 0; slot < Math.min(8, total); slot++) {
    hits.push({
      nonce: u32[4 + slot],
      words: Array.from(u32.slice(12 + slot * 8, 12 + slot * 8 + 8)),
    });
  }
  return { total, hits };
};

addEventListener("message", async (event: MessageEvent<GpuArgs>) => {
  const { data, difficulty, module, code } = event.data;

  const demote = (reason: string) => postMessage({ demote: reason });

  try {
    const gpu = (navigator as unknown as { gpu?: any }).gpu;
    if (!gpu) {
      return demote("navigator.gpu is missing");
    }

    const adapter = await gpu.requestAdapter({
      powerPreference: "high-performance",
    });
    if (!adapter) {
      return demote("no WebGPU adapter");
    }

    // Software adapters are slower than the WASM kernels; the GPU only earns its
    // shader compilation when there is real hardware behind it.
    const info = adapter.info ?? {};
    const label = [
      info.vendor,
      info.architecture,
      info.description,
      info.device,
    ]
      .filter(Boolean)
      .join(" ")
      .toLowerCase();
    if (
      info.isFallbackAdapter === true ||
      /swiftshader|llvmpipe|lavapipe|software rasterizer/.test(label)
    ) {
      return demote("software WebGPU adapter");
    }

    const device = await adapter.requestDevice();
    let lost: string | null = null;
    device.lost.then((info: { reason: string; message: string }) => {
      lost = `${info.reason}: ${info.message}`;
    });
    device.addEventListener("uncapturederror", (err: any) => {
      console.warn("anubis: WebGPU error", err.error?.message ?? err);
    });

    let pipeline: any;
    try {
      const shader = device.createShaderModule({
        code,
        label: "anubis-sha256",
      });
      pipeline = device.createComputePipeline({
        layout: "auto",
        compute: { module: shader, entryPoint: "main" },
      });
    } catch (err) {
      return demote(`the shader does not compile on this backend: ${err}`);
    }

    const paramsBuf = device.createBuffer({
      size: PARAMS_U32 * 4,
      usage: GPUBufferUsage.UNIFORM | GPUBufferUsage.COPY_DST,
    });
    const resultsBuf = device.createBuffer({
      size: RESULTS_U32 * 4,
      usage:
        GPUBufferUsage.STORAGE |
        GPUBufferUsage.COPY_SRC |
        GPUBufferUsage.COPY_DST,
    });
    const msgBuf = device.createBuffer({
      size: MSG_BYTES,
      usage: GPUBufferUsage.STORAGE | GPUBufferUsage.COPY_DST,
    });
    const readBuf = device.createBuffer({
      size: RESULTS_U32 * 4,
      usage: GPUBufferUsage.MAP_READ | GPUBufferUsage.COPY_DST,
    });
    const bind = device.createBindGroup({
      layout: pipeline.getBindGroupLayout(0),
      entries: [
        { binding: 0, resource: { buffer: paramsBuf } },
        { binding: 1, resource: { buffer: resultsBuf } },
        { binding: 2, resource: { buffer: msgBuf } },
      ],
    });

    // The Rust module is the reference and the authority, exactly as it is for
    // the server and for the C module's hits.
    const verifier = (
      await WebAssembly.instantiate(module, {
        anubis: { anubis_update_nonce: () => {} },
      })
    ).exports as unknown as WebGPUExports;

    const writeChallenge = (ex: WebGPUExports, challenge: Uint8Array) => {
      new Uint8Array(ex.memory.buffer).set(challenge, ex.data_ptr());
      ex.set_data_length(challenge.length);
    };

    const wasmDigestHex = (challenge: Uint8Array, nonce: number): string => {
      writeChallenge(verifier, challenge);
      const got = verifier.anubis_work(0, nonce >>> 0, 1) >>> 0;
      if (got !== nonce >>> 0) {
        throw new Error(`reference module returned nonce ${got}`);
      }
      const size = verifier.result_hash_size();
      return uint8ArrayToHex(
        new Uint8Array(
          verifier.memory.buffer,
          verifier.result_hash_ptr(),
          size,
        ),
      );
    };

    const wasmAccepts = (
      challenge: Uint8Array,
      nonce: number,
      words: number[],
      bits: number,
    ): boolean => {
      writeChallenge(verifier, challenge);
      const proof = new Uint8Array(
        verifier.memory.buffer,
        verifier.verification_hash_ptr(),
        verifier.verification_hash_size(),
      );
      const digest = new Uint8Array(words.length * 4);
      for (let i = 0; i < words.length; i++) {
        const word = words[i] >>> 0;
        digest[4 * i] = (word >>> 24) & 0xff;
        digest[4 * i + 1] = (word >>> 16) & 0xff;
        digest[4 * i + 2] = (word >>> 8) & 0xff;
        digest[4 * i + 3] = word & 0xff;
      }
      proof.set(digest);
      return verifier.anubis_validate(nonce >>> 0, bits) === 1;
    };

    const runGPU = async (
      tpl: Template,
      base: number,
      count: number,
      bits: number,
    ): Promise<Uint32Array> => {
      if (tpl.blocks * 64 > MSG_BYTES) {
        throw new Error("challenge is too long for the WebGPU message buffer");
      }
      device.queue.writeBuffer(msgBuf, 0, tpl.words);
      device.queue.writeBuffer(
        paramsBuf,
        0,
        new Uint32Array([
          base >>> 0,
          count >>> 0,
          bits >>> 0,
          tpl.blocks,
          tpl.wpA,
          tpl.wpB,
          tpl.keepA,
          tpl.shiftA,
          tpl.keepB,
          tpl.shiftB,
          tpl.swap,
          0,
        ]),
      );
      device.queue.writeBuffer(resultsBuf, 0, new Uint32Array(RESULTS_U32));

      const groups = Math.ceil(count / NONCES_PER_GROUP);
      const encoder = device.createCommandEncoder();
      const pass = encoder.beginComputePass();
      pass.setPipeline(pipeline);
      pass.setBindGroup(0, bind);
      pass.dispatchWorkgroups(groups);
      pass.end();
      encoder.copyBufferToBuffer(resultsBuf, 0, readBuf, 0, RESULTS_U32 * 4);
      device.queue.submit([encoder.finish()]);
      await device.queue.onSubmittedWorkDone();
      await readBuf.mapAsync(GPUMapMode.READ);
      const u32 = new Uint32Array(readBuf.getMappedRange()).slice(0);
      readBuf.unmap();
      return u32;
    };

    const challenge = hexToUint8Array(data);

    // Known-answer self-check. Two byte orders and zero/nonzero nonces cover
    // both nonce-insertion paths in the shader.
    const flipped = challenge.slice();
    if (flipped.length > 0) {
      flipped[flipped.length - 1] ^= 0x80;
    }
    for (const probe of [challenge, flipped]) {
      const tpl = template(probe);
      for (const nonce of [0, 0xdeadbeef]) {
        const u32 = await runGPU(tpl, nonce, LANES, 0);
        const hit = hitsFrom(u32).hits.find((h) => h.nonce === nonce);
        if (!hit) {
          return demote(`self-check found no digest for nonce ${nonce}`);
        }
        const got = bytesBigEndianToHex(hit.words);
        const want = wasmDigestHex(probe, nonce);
        if (got !== want) {
          return demote(
            `self-check digest mismatch at nonce ${nonce}: gpu ${got} wasm ${want}`,
          );
        }
      }
    }

    // The digest comparison above runs at difficulty 0, where every nonce is a
    // hit. This second check also exercises the leading-zero-bit test and the
    // per-hit validation path with a real difficulty.
    const calibration = template(challenge);
    const calibrationHits = hitsFrom(
      await runGPU(calibration, 0, 1 << 16, Math.min(difficulty, 8)),
    );
    if (calibrationHits.total === 0 || calibrationHits.hits.length === 0) {
      return demote("self-check found no hits at difficulty 8");
    }
    const calibrationBits = Math.min(difficulty, 8);
    for (const hit of calibrationHits.hits) {
      if (!wasmAccepts(challenge, hit.nonce, hit.words, calibrationBits)) {
        return demote("self-check hit was rejected by the reference module");
      }
    }

    const maxGroups: number =
      device.limits?.maxComputeWorkgroupsPerDimension ?? 65535;
    const step = Math.max(
      NONCES_PER_GROUP,
      Math.min(SEARCH_WINDOW, maxGroups * NONCES_PER_GROUP),
    );

    let base = 0;
    for (;;) {
      if (lost !== null) {
        return demote(`WebGPU device lost: ${lost}`);
      }

      // Stay inside one u32 lap; the search space is the same one the workers use.
      const count = Math.min(step, 0x100000000 - base);
      const u32 = await runGPU(calibration, base, count, difficulty);
      const { total, hits } = hitsFrom(u32);

      for (const hit of hits) {
        if (wasmAccepts(challenge, hit.nonce, hit.words, difficulty)) {
          postMessage({
            hash: bytesBigEndianToHex(hit.words),
            difficulty,
            nonce: hit.nonce,
          });
          return;
        }
      }

      if (total > 0) {
        return demote(
          "the GPU reported a solution that the reference module rejected",
        );
      }

      base = (base + count) >>> 0;
      if (base === 0) {
        // One full lap of the nonce space without a solution. The Rust worker
        // does the same thing (it wraps too), so keep going.
        postMessage(0);
      } else {
        postMessage(base);
      }
    }
  } catch (err) {
    // Any GPU-side failure is a fallback to the WASM path, never a failed
    // challenge.
    return demote(String(err));
  }
});
