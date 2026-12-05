import { registerExtension } from "@lib/extensions";

const script = document.currentScript as HTMLScriptElement;
const workerURL = script.dataset.workerUrl!;
const answerURL = script.dataset.answerUrl!;
const nonce = script.dataset.nonce!;

const pending = new Promise<void>((resolve, reject) => {
  let worker: Worker | undefined;
  let settled = false;
  let answering = false;
  const controller = new AbortController();
  const terminateWorker = () => {
    if (worker !== undefined) {
      worker.onmessage = null;
      worker.onerror = null;
      worker.onmessageerror = null;
      worker.terminate();
      worker = undefined;
    }
  };
  const cleanup = () => {
    clearTimeout(timer);
    terminateWorker();
  };
  const fail = (error: unknown) => {
    if (settled) return;
    settled = true;
    controller.abort();
    cleanup();
    reject(error);
  };
  const timer = setTimeout(
    () => fail(new Error("worker-handshake timed out")),
    5000,
  );
  try {
    worker = new Worker(workerURL);
    worker.onerror = () => fail(new Error("worker-handshake worker failed"));
    worker.onmessageerror = () =>
      fail(new Error("worker-handshake message failed"));
    worker.onmessage = (event: MessageEvent) => {
      if (settled || answering) return;
      const message = event.data;
      if (
        message === null ||
        typeof message !== "object" ||
        message.nonce !== nonce ||
        typeof message.answer !== "string" ||
        !/^[a-f0-9]{32}:[a-f0-9]{32}$/.test(message.answer) ||
        message.answer.slice(33) !== nonce
      ) {
        fail(new Error("worker-handshake reply is invalid"));
        return;
      }
      answering = true;
      terminateWorker();
      fetch(answerURL, {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "text/plain" },
        body: message.answer,
        signal: controller.signal,
      })
        .then((response) => {
          if (settled) return;
          if (!response.ok) {
            fail(new Error("worker-handshake answer rejected"));
            return;
          }
          settled = true;
          cleanup();
          resolve();
        })
        .catch(fail);
    };
    worker.postMessage({ nonce });
  } catch (error) {
    fail(error);
  }
});

registerExtension(pending);
void pending.catch(() => undefined);
