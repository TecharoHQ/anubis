import { parseArgs } from "node:util";
import { createServer } from "node:http";
import { readFile, writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { createHash } from "node:crypto";
import { cpus, platform, arch, release } from "node:os";
import assert from "node:assert/strict";
import { build } from "esbuild";
import { chromium, firefox, webkit } from "playwright";
import {
  summarize,
  compare,
  successfulWASMTier,
  equivalentDifficulty,
  isCompiledHashWX,
} from "./hashwx-stats.mjs";

const root = fileURLToPath(new URL("../../", import.meta.url));
const { values } = parseArgs({
  options: {
    algorithms: { type: "string", default: "sha256,hashwx" },
    "hashx-bits": { type: "string", default: "14" },
    "argon2id-bits": { type: "string", default: "3" },
    "fast-difficulty": { type: "string", default: "4" },
    "fallback-hashx-bits": { type: "string", default: "10" },
    "fallback-argon2id-bits": { type: "string", default: "1" },
    browser: { type: "string", default: "chromium" },
    backend: { type: "string", default: "wasm,wasm2js" },
    samples: { type: "string", default: "12" },
    warmup: { type: "string", default: "2" },
    "validation-samples": { type: "string", default: "4" },
    "sha-bits": { type: "string", default: "22" },
    "hashwx-bits": { type: "string", default: "16" },
    "fallback-sha-bits": { type: "string", default: "18" },
    "fallback-hashwx-bits": { type: "string", default: "12" },
    "timeout-ms": { type: "string", default: "120000" },
    seed: { type: "string", default: "anubis-hashwx-scaling-v1" },
    output: { type: "string" },
    executable: { type: "string" },
    help: { type: "boolean" },
  },
});
if (values.help) {
  console.log(`Usage: npm run bench:hashwx -- [options]
  --algorithms sha256,hashwx|all (all adds fast, hashx, argon2id; slow aliases fast)
  --hashx-bits 14 --argon2id-bits 3 --fast-difficulty 4
  --fallback-hashx-bits 10 --fallback-argon2id-bits 1
  --browser chromium|firefox|webkit|all   --backend wasm,wasm2js
  --samples 12 --warmup 2 --validation-samples 4
  --sha-bits 22 --hashwx-bits 16
  --fallback-sha-bits 18 --fallback-hashwx-bits 12
  --seed TEXT --timeout-ms 120000 --output result.json --executable PATH
Measures production CPU workers with one worker per solve; SHA256 WebGPU is excluded.
Reports HashWX per-attempt cost and the equivalent additive offset in difficulty bits.
Build assets with npm run assets first.`);
  process.exit(0);
}
const integer = (name, min, max) => {
  const value = Number(values[name]);
  if (!Number.isInteger(value) || value < min || value > max)
    throw new Error(`invalid --${name}`);
  return value;
};
const samples = integer("samples", 2, 1000),
  warmup = integer("warmup", 0, 100),
  validationSamples = integer("validation-samples", 0, 1000);
const timeout = integer("timeout-ms", 1000, 3600000);
const bitSettings = {
  wasm: {
    sha256: integer("sha-bits", 1, 28),
    hashx: integer("hashx-bits", 1, 28),
    argon2id: integer("argon2id-bits", 1, 12),
    fast: integer("fast-difficulty", 1, 6),
    hashwx: integer("hashwx-bits", 1, 28),
  },
  wasm2js: {
    sha256: integer("fallback-sha-bits", 1, 28),
    hashx: integer("fallback-hashx-bits", 1, 28),
    argon2id: integer("fallback-argon2id-bits", 1, 12),
    fast: integer("fast-difficulty", 1, 6),
    hashwx: integer("fallback-hashwx-bits", 1, 28),
  },
};
const algorithms =
  values.algorithms === "all"
    ? ["sha256", "hashwx", "hashx", "argon2id", "fast"]
    : values.algorithms.split(",");
assert.equal(
  new Set(algorithms).size,
  algorithms.length,
  "duplicate algorithms",
);
assert.ok(
  algorithms.includes("sha256") && algorithms.includes("hashwx"),
  "include sha256 and hashwx for calibration",
);
for (const algorithm of algorithms)
  assert.ok(algorithm in bitSettings.wasm, "invalid --algorithms");
const browsers =
  values.browser === "all"
    ? ["chromium", "firefox", "webkit"]
    : [values.browser];
const backends = values.backend.split(",");
for (const name of browsers)
  if (!{ chromium, firefox, webkit }[name])
    throw new Error("invalid --browser");
for (const name of backends)
  if (!(name in bitSettings)) throw new Error("invalid --backend");

// Instrument the served worker source only. Product workers remain unchanged.
const workerPrelude = `
let benchmarkStart=0, benchmarkPrograms=0, benchmarkLast=0, benchmarkWrapped=false, benchmarkInterpreterCalls=0, benchmarkCryptoCalls=0;
addEventListener("message",event=>{
 if(event.data && typeof event.data==="object" && event.data.data){benchmarkStart=performance.now();}
});
if(typeof WebAssembly === "object"){
 const instantiate=WebAssembly.instantiate.bind(WebAssembly);
 WebAssembly.instantiate=async(...args)=>{
  const result=await instantiate(...args);
  const instance=result instanceof WebAssembly.Instance ? result : result.instance;
  if(instance?.exports.hwx_eval){
   const exports=instance.exports;
   return {exports:{...exports,hwx_eval:(...args)=>{benchmarkInterpreterCalls++;return exports.hwx_eval(...args)}}};
  }
  return result;
 };
 const OriginalModule=WebAssembly.Module;
 WebAssembly.Module=new Proxy(OriginalModule,{construct(target,args){
  const module=Reflect.construct(target,args);benchmarkPrograms++;return module;
 }});
}
if(self.crypto?.subtle){
 const digest=crypto.subtle.digest.bind(crypto.subtle);
 crypto.subtle.digest=(...args)=>{benchmarkCryptoCalls++;return digest(...args)};
}
const benchmarkPostMessage=postMessage.bind(self);
self.postMessage=(value,...rest)=>{
 if(typeof value==="number"){if(value<benchmarkLast)benchmarkWrapped=true;benchmarkLast=value;}
 if(value && typeof value==="object" && "hash" in value){
  value={...value,benchmarkWorkerMs:performance.now()-benchmarkStart,benchmarkPrograms,benchmarkWrapped,benchmarkInterpreterCalls,benchmarkCryptoCalls};
 }
 return benchmarkPostMessage(value,...rest);
};
`;
const bundled = await build({
  stdin: {
    contents: `
import sha256 from "./web/js/algorithms/wasm.ts";
import hashwx from "./web/js/algorithms/hashwx.ts";
import fast from "./web/js/algorithms/fast.ts";
const originalFetch=window.fetch.bind(window);
let requests=[];
window.fetch=(input,options)=>{requests.push(String(input));return originalFetch(input,options)};
window.benchmarkSolve=async(algorithm,data,bits,timeout)=>{
 requests=[];
 const controller=new AbortController();const timer=setTimeout(()=>controller.abort(),timeout);
 const start=performance.now();
 try{
  const proof=await ({sha256,hashwx,hashx:sha256,argon2id:sha256,fast})[algorithm]({basePrefix:"",version:"benchmark",algorithm},data,bits,controller.signal,undefined,1);
  return {...proof,wallMs:performance.now()-start,requests};
 }finally{clearTimeout(timer)}
};`,
    resolveDir: root,
  },
  bundle: true,
  write: false,
});
const hashwxModule = await WebAssembly.compile(
  await readFile(`${root}/web/static/hashwx/hashwx.wasm`),
);
const verifierModules = Object.fromEntries(
  await Promise.all(
    algorithms
      .filter((name) => ["hashx", "argon2id"].includes(name))
      .map(async (name) => [
        name,
        await WebAssembly.compile(
          await readFile(`${root}/web/static/wasm/baseline/${name}.wasm`),
        ),
      ]),
  ),
);
let currentBackend;
const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://localhost");
    if (url.pathname === "/") {
      res.setHeader("Content-Type", "text/html");
      res.end("<!doctype html><title>PoW calibration</title>");
      return;
    }
    const match = url.pathname.match(
      /^\/\.within\.website\/x\/cmd\/anubis\/static\/(hashwx\/hashwx\.wasm|wasm\/(?:simd128|baseline|mvp)\/(?:sha256|hashx|argon2id)\.wasm|js\/worker\/(?:hashwx|wasm|wasm2js|sha256)\.mjs)$/,
    );
    if (!match) {
      res.writeHead(404);
      res.end();
      return;
    }
    const name = match[1];
    let body = await readFile(`${root}/web/static/${name}`);
    res.setHeader(
      "Content-Type",
      name.endsWith(".wasm") ? "application/wasm" : "text/javascript",
    );
    if (name.endsWith(".mjs"))
      body = Buffer.concat([
        Buffer.from(
          (currentBackend === "wasm2js"
            ? "self.WebAssembly=undefined;self.BigInt=undefined;\n"
            : "") + workerPrelude,
        ),
        body,
      ]);
    res.end(body);
  } catch (error) {
    res.writeHead(500);
    res.end(String(error));
  }
});
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const origin = `http://127.0.0.1:${server.address().port}`;

async function verify(algorithm, data, proof, bits) {
  const nonce = BigInt(proof.nonce);
  const input = Buffer.from(data, "hex");
  if (algorithm === "fast") {
    const hash = createHash("sha256")
      .update(data + proof.nonce)
      .digest("hex");
    assert.equal(hash, proof.hash, "fast proof mismatch");
    assert.ok(hash.startsWith("0".repeat(bits)), "fast missed target");
  } else if (algorithm in verifierModules) {
    assert.ok(
      nonce >= 0n && nonce <= 0xffffffffn,
      "nonce outside uint32 space",
    );
    const w = (
      await WebAssembly.instantiate(verifierModules[algorithm], {
        anubis: { anubis_update_nonce: () => {} },
      })
    ).exports;
    new Uint8Array(w.memory.buffer, w.data_ptr(), input.length).set(input);
    w.set_data_length(input.length);
    const hash = Buffer.from(proof.hash, "hex");
    assert.equal(hash.length, w.verification_hash_size());
    new Uint8Array(w.memory.buffer, w.verification_hash_ptr(), hash.length).set(
      hash,
    );
    assert.equal(
      w.anubis_validate(Number(nonce), bits),
      1,
      `${algorithm} proof mismatch or missed target`,
    );
  } else if (algorithm === "sha256") {
    assert.ok(nonce <= 0xffffffffn, "SHA256 wrapped its nonce space");
    const counter = Buffer.alloc(4);
    if (input[63] < 128) counter.writeUInt32BE(Number(nonce));
    else counter.writeUInt32LE(Number(nonce));
    const hash = createHash("sha256").update(input).update(counter).digest();
    assert.equal(hash.toString("hex"), proof.hash, "SHA256 proof mismatch");
    assert.ok(
      BigInt(`0x${proof.hash}`) >> (256n - BigInt(bits)) === 0n,
      "SHA256 missed target",
    );
  } else {
    const epoch = Buffer.alloc(8);
    epoch.writeBigUInt64LE(nonce >> 16n);
    const seed = createHash("sha256")
      .update("anubis/hashwx/v1\0")
      .update(input)
      .update(epoch)
      .digest();
    const w = (await WebAssembly.instantiate(hashwxModule, {})).exports;
    w._initialize();
    assert.equal(w.hwx_init(0), 1);
    new Uint8Array(w.memory.buffer, w.hwx_seed_ptr(), 32).set(seed);
    w.hwx_make();
    assert.equal(
      w.hwx_eval(Number(nonce & 0xffffffffn), Number(nonce >> 32n), bits),
      1,
      "HashWX missed target",
    );
    assert.equal(
      Buffer.from(w.memory.buffer, w.hwx_result_ptr(), 8).toString("hex"),
      proof.hash,
      "HashWX proof mismatch",
    );
  }
}
const report = {
  complete: false,
  interpretation:
    "Effective CPU cost at the tested difficulties, including worker initialization and program compilation. Validate the rounded bit offset on target devices.",
  timestamp: new Date().toISOString(),
  environment: {
    platform: platform(),
    arch: arch(),
    release: release(),
    cpu: cpus()[0]?.model,
    node: process.version,
  },
  settings: {
    ...values,
    threads: 1,
    sha256Path: "CPU (no WebGPU)",
    difficultyUnits: "bits, except fast uses hex digits (4 bits each)",
    aliases: { slow: "fast" },
    algorithms,
  },
  results: [],
};
let browser;
try {
  for (const name of browsers) {
    browser = await { chromium, firefox, webkit }[name].launch(
      values.executable ? { executablePath: values.executable } : undefined,
    );
    for (const backend of backends) {
      currentBackend = backend;
      const page = await browser.newPage();
      try {
        if (backend === "wasm2js")
          await page.addInitScript(() => {
            window.WebAssembly = undefined;
            window.BigInt = undefined;
          });
        await page.goto(origin);
        await page.addScriptTag({ content: bundled.outputFiles[0].text });
        const bits = bitSettings[backend];
        const emptyObservations = () =>
          Object.fromEntries(algorithms.map((name) => [name, []]));
        const observations = emptyObservations();
        const run = async (algorithm, difficulty, index, phase) => {
          const data = createHash("sha512")
            .update(`${values.seed}:${phase}:${index}`)
            .digest("hex");
          const proof = await page.evaluate(
            ({ algorithm, data, difficulty, timeout }) =>
              window.benchmarkSolve(algorithm, data, difficulty, timeout),
            { algorithm, data, difficulty, timeout },
          );
          await verify(algorithm, data, proof, difficulty);
          assert.equal(
            proof.benchmarkWrapped,
            false,
            "nonce wrap makes work count ambiguous",
          );
          let attempts = Number(BigInt(proof.nonce) + 1n);
          assert.ok(Number.isSafeInteger(attempts));
          const tier = successfulWASMTier(proof.requests, algorithm);
          if (algorithm === "sha256" && tier === "simd128")
            attempts = Math.ceil(attempts / 4) * 4;
          if (backend === "wasm" && algorithm === "hashwx")
            assert.ok(
              isCompiledHashWX(proof),
              "HashWX fell back from generated WASM",
            );
          const row = {
            algorithm,
            bits: difficulty * (algorithm === "fast" ? 4 : 1),
            difficulty,
            difficultyUnits: algorithm === "fast" ? "hex digits" : "bits",
            index,
            data,
            nonce: String(proof.nonce),
            hash: proof.hash,
            attempts,
            workerMs: proof.benchmarkWorkerMs,
            wallMs: proof.wallMs,
            tier:
              algorithm === "fast"
                ? proof.benchmarkCryptoCalls > 0
                  ? "webcrypto"
                  : "javascript"
                : (tier ?? backend),
            generatedPrograms: proof.benchmarkPrograms,
            interpreterCalls: proof.benchmarkInterpreterCalls,
          };
          summarize([row]);
          return row;
        };
        console.error(
          `${name}/${backend}: warmup ${warmup}, measurement ${samples} rounds`,
        );
        for (let index = 0; index < warmup; index++)
          for (const algorithm of algorithms)
            await run(algorithm, bits[algorithm], index, "warmup");
        for (let index = 0; index < samples; index++) {
          for (const algorithm of [
            ...algorithms.slice(index % algorithms.length),
            ...algorithms.slice(0, index % algorithms.length),
          ])
            observations[algorithm].push(
              await run(algorithm, bits[algorithm], index, "measurement"),
            );
          console.error(`${name}/${backend}: round ${index + 1}/${samples}`);
        }
        const summary = Object.fromEntries(
          algorithms.map((name) => [name, summarize(observations[name])]),
        );
        const comparisons = Object.fromEntries(
          algorithms.map((name) => [
            name,
            {
              costRelativeToSHA256:
                summary.sha256.workerHashesPerSecond /
                summary[name].workerHashesPerSecond,
              costRelativeToHashWX:
                summary.hashwx.workerHashesPerSecond /
                summary[name].workerHashesPerSecond,
              equivalentToSHA256: equivalentDifficulty(
                summary.sha256,
                summary[name],
                bits.sha256,
                name,
              ),
            },
          ]),
        );
        const conversion = compare(summary.sha256, summary.hashwx, bits.sha256);
        const validation = emptyObservations();
        for (let index = 0; index < validationSamples; index++) {
          for (const algorithm of [
            ...algorithms.slice(index % algorithms.length),
            ...algorithms.slice(0, index % algorithms.length),
          ])
            if (comparisons[algorithm].equivalentToSHA256.difficulty !== null)
              validation[algorithm].push(
                await run(
                  algorithm,
                  comparisons[algorithm].equivalentToSHA256.difficulty,
                  index,
                  "validation",
                ),
              );
        }
        const entry = {
          browser: name,
          browserVersion: browser.version(),
          backend,
          summary,
          conversion,
          comparisons,
          observations,
          validation: validation.sha256.length
            ? {
                ...Object.fromEntries(
                  algorithms
                    .filter((name) => validation[name].length)
                    .map((name) => [name, summarize(validation[name])]),
                ),
                observations: validation,
              }
            : null,
        };
        report.results.push(entry);
        if (values.output)
          await writeFile(
            values.output,
            JSON.stringify(report, null, 2) + "\n",
          );
        for (const algorithm of algorithms)
          console.error(
            `${name}/${backend}/${algorithm}: ${summary[algorithm].workerHashesPerSecond.toFixed(1)} attempts/s; ${comparisons[algorithm].costRelativeToSHA256.toFixed(2)}x SHA256 cost; SHA256 ${bits.sha256} bits -> ${comparisons[algorithm].equivalentToSHA256.difficulty} ${comparisons[algorithm].equivalentToSHA256.difficultyUnits}`,
          );
        console.error(
          `${name}/${backend}: HashWX ${conversion.costRatio.toFixed(2)}x per attempt; subtract ${conversion.bitsToSubtract.toFixed(2)} bits (${bits.sha256} -> ${conversion.roundedHashWXBits})`,
        );
      } finally {
        await page.close();
      }
    }
    await browser.close();
    browser = undefined;
  }
  report.complete = true;
  const json = JSON.stringify(report, null, 2) + "\n";
  if (values.output) await writeFile(values.output, json);
  console.log(json);
} finally {
  await browser?.close();
  server.closeAllConnections();
  await new Promise((resolve) => server.close(resolve));
}
