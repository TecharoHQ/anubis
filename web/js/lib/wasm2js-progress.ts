let reportProgress = false;

export function setProgressReporting(enabled: boolean) {
  reportProgress = enabled;
}

// Host import used by the generated wasm2js modules.
export function anubis_update_nonce(nonce: number) {
  if (reportProgress) {
    postMessage(nonce);
  }
}
