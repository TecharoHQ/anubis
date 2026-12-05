import { waitForExtensions } from "@lib/extensions";

const script = document.currentScript as HTMLScriptElement;
const redir = script.dataset.redir!;
const delay = Number(script.dataset.delay);

setTimeout(() => {
  void waitForExtensions().then(() => window.location.replace(redir));
}, delay);
