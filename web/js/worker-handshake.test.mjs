import assert from "node:assert/strict";
import { test } from "node:test";
import { runInNewContext } from "node:vm";
import { build } from "esbuild";

const nonce = "b".repeat(32);
const answer = "a".repeat(32) + ":" + nonce;
const { outputFiles } = await build({
  entryPoints: ["web/js/worker-handshake.ts"],
  bundle: true,
  target: "chrome66",
  write: false,
});
const bundle = outputFiles[0].text;

function setup({ constructorError = false } = {}) {
  const workers = [];
  const timers = new Map();
  const fetches = [];
  let accept;
  let refuse;
  let nextTimer = 0;
  const response = new Promise((resolve, reject) => {
    accept = resolve;
    refuse = reject;
  });
  class FakeWorker {
    constructor(url) {
      if (constructorError) throw new Error("worker unavailable");
      this.url = url;
      this.messages = [];
      this.terminations = 0;
      workers.push(this);
    }
    postMessage(message) {
      this.messages.push(message);
    }
    terminate() {
      this.terminations++;
    }
  }
  const window = {};
  runInNewContext(bundle, {
    window,
    document: {
      currentScript: {
        dataset: {
          workerUrl: "/prefix/ext/worker-handshake/worker.js",
          answerUrl: "/prefix/ext/worker-handshake/answer",
          nonce,
        },
      },
    },
    Worker: FakeWorker,
    AbortController,
    setTimeout(callback, delay) {
      const id = ++nextTimer;
      timers.set(id, { callback, delay });
      return id;
    },
    clearTimeout(id) {
      timers.delete(id);
    },
    fetch(url, options) {
      fetches.push({ url, options });
      return response;
    },
  });
  assert.equal(window.__anubisExtensions.length, 1);
  return {
    pending: window.__anubisExtensions[0],
    workers,
    timers,
    fetches,
    accept,
    refuse,
  };
}

test("worker answer waits for server acknowledgement and cleans up once", async () => {
  const f = setup();
  assert.equal(f.workers.length, 1);
  const worker = f.workers[0];
  assert.equal(worker.url, "/prefix/ext/worker-handshake/worker.js");
  assert.equal(worker.messages[0].nonce, nonce);
  let settled = false;
  void f.pending.then(() => {
    settled = true;
  });
  worker.onmessage({ data: { nonce, answer } });
  assert.equal(worker.terminations, 1);
  assert.equal(f.fetches.length, 1);
  const request = f.fetches[0];
  assert.equal(request.url, "/prefix/ext/worker-handshake/answer");
  assert.equal(request.options.body, answer);
  assert.equal(request.options.method, "POST");
  assert.equal(request.options.credentials, "same-origin");
  await Promise.resolve();
  assert.equal(settled, false);
  f.accept({ ok: true });
  await f.pending;
  assert.equal(worker.terminations, 1);
  assert.equal(f.timers.size, 0);
});

test("worker timeout terminates the worker", async () => {
  const f = setup();
  const [timer] = f.timers.values();
  assert.equal(timer.delay, 5000);
  timer.callback();
  await assert.rejects(f.pending, /timed out/);
  assert.equal(f.workers[0].terminations, 1);
  assert.equal(f.timers.size, 0);
  assert.equal(f.fetches.length, 0);
});

test("terminated worker events cannot abort a pending answer", async () => {
  const f = setup();
  const worker = f.workers[0];
  worker.onmessage({ data: { nonce, answer } });
  worker.onerror?.();
  f.accept({ ok: true });
  await f.pending;
  assert.equal(worker.terminations, 1);
  assert.equal(worker.onerror, null);
  assert.equal(worker.onmessageerror, null);
  assert.equal(worker.onmessage, null);
});

test("timeout aborts a pending answer POST", async () => {
  const f = setup();
  f.workers[0].onmessage({ data: { nonce, answer } });
  const [timer] = f.timers.values();
  timer.callback();
  await assert.rejects(f.pending, /timed out/);
  assert.equal(f.fetches[0].options.signal.aborted, true);
  assert.equal(f.workers[0].terminations, 1);
  assert.equal(f.timers.size, 0);
  f.accept({ ok: true });
  await assert.rejects(f.pending, /timed out/);
});

for (const event of ["onerror", "onmessageerror"]) {
  test(`${event} rejects and terminates the worker`, async () => {
    const f = setup();
    f.workers[0][event]();
    await assert.rejects(f.pending, /failed/);
    assert.equal(f.workers[0].terminations, 1);
    assert.equal(f.timers.size, 0);
    assert.equal(f.fetches.length, 0);
  });
}

for (const data of [
  null,
  {},
  { nonce: "wrong", answer },
  { nonce, answer: "wrong" },
]) {
  test(`invalid worker reply ${JSON.stringify(data)} cannot submit an answer`, async () => {
    const f = setup();
    f.workers[0].onmessage({ data });
    await assert.rejects(f.pending, /invalid/);
    assert.equal(f.workers[0].terminations, 1);
    assert.equal(f.timers.size, 0);
    assert.equal(f.fetches.length, 0);
  });
}

test("worker constructor failure clears its timer", async () => {
  const f = setup({ constructorError: true });
  await assert.rejects(f.pending, /unavailable/);
  assert.equal(f.workers.length, 0);
  assert.equal(f.timers.size, 0);
});

for (const networkError of [false, true]) {
  test(`answer POST ${networkError ? "network failure" : "rejection"} cannot complete`, async () => {
    const f = setup();
    f.workers[0].onmessage({ data: { nonce, answer } });
    if (networkError) f.refuse(new Error("network failure"));
    else f.accept({ ok: false });
    await assert.rejects(f.pending, /failure|rejected/);
    assert.equal(f.workers[0].terminations, 1);
    assert.equal(f.timers.size, 0);
    assert.equal(f.fetches[0].options.signal.aborted, true);
  });
}
