import { registerExtension } from "./lib/extensions";

declare global {
  interface Window {
    __anubisModuleChainCallbacks?: Record<string, (token: string) => void>;
  }
}

// This entry point is a classic script so registration happens during parsing,
// before the challenge's deferred module script can attempt redemption.
const bootstrap = document.currentScript as HTMLScriptElement;
const challengeID = bootstrap.dataset.challengeId!;
const rootURL = bootstrap.dataset.rootUrl!;
const answerURL = bootstrap.dataset.answerUrl!;

const pending = new Promise<void>((resolve, reject) => {
  const callbacks = (window.__anubisModuleChainCallbacks ??= {});
  const module = document.createElement("script");
  module.type = "module";
  module.src = rootURL;

  const cleanup = () => {
    delete callbacks[challengeID];
    module.remove();
  };

  callbacks[challengeID] = (token: string) => {
    fetch(answerURL, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "text/plain" },
      body: token,
    })
      .then((response) => {
        if (!response.ok) throw new Error("module-chain answer rejected");
        cleanup();
        resolve();
      })
      .catch((error) => {
        cleanup();
        reject(error);
      });
  };

  module.onerror = () => {
    cleanup();
    reject(new Error("module-chain dependency failed"));
  };
  document.head.appendChild(module);
});

registerExtension(pending);
// A failed resource may reject before the main script starts awaiting work.
// Server validation remains responsible for rejecting incomplete challenges.
void pending.catch(() => undefined);
