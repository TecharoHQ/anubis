import { registerExtension } from "@lib/extensions";

const script = document.currentScript as HTMLScriptElement;

function bodyReady(): Promise<void> {
  if (document.readyState !== "loading") {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    document.addEventListener("DOMContentLoaded", () => resolve(), {
      once: true,
    });
  });
}

async function check(): Promise<void> {
  const sheet = document.createElement("link");
  sheet.rel = "stylesheet";
  sheet.href = script.dataset.cssUrl!;
  const loaded = new Promise<void>((resolve, reject) => {
    sheet.onload = () => resolve();
    sheet.onerror = () => reject(new Error("css-image stylesheet failed"));
  });
  document.head.appendChild(sheet);

  const probe = document.createElement("div");
  probe.id = script.dataset.probeId!;
  probe.setAttribute("aria-hidden", "true");
  probe.style.cssText =
    "position:fixed;left:0;top:0;width:1px;height:1px;opacity:0;pointer-events:none";
  try {
    await Promise.all([loaded, bodyReady()]);
    document.body.appendChild(probe);
    const background = getComputedStyle(probe).backgroundImage;
    const match = /^url\(["']?(.*?)["']?\)$/.exec(background);
    if (!match) {
      throw new Error("css-image background is missing");
    }
    const image = new Image();
    const imageLoaded = new Promise<void>((resolve, reject) => {
      image.onload = () => resolve();
      image.onerror = () => reject(new Error("css-image image failed"));
    });
    image.src = match[1];
    await imageLoaded;
    if (typeof image.decode === "function") {
      await image.decode();
    }
    if (image.naturalWidth !== 1 || image.naturalHeight !== 1) {
      throw new Error("css-image dimensions are invalid");
    }
    const token = new URL(image.src).pathname.split("/").pop()!.slice(0, -4);
    const response = await fetch(script.dataset.completeUrl!, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "text/plain" },
      body: token,
    });
    if (!response.ok) {
      throw new Error("css-image completion failed");
    }
  } finally {
    probe.remove();
    sheet.remove();
  }
}

// Handle rejection immediately: challenge redemption performs the final check.
registerExtension(check().catch(() => undefined));
