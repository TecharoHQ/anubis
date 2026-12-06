import { registerExtension } from "@lib/extensions";

function loadImage(url: string): Promise<HTMLImageElement> {
  const image = new Image();
  return new Promise((resolve, reject) => {
    image.onload = () => resolve(image);
    image.onerror = () => reject(new Error("Image answer did not load"));
    image.src = url;
  });
}

async function answerImage(imageURL: string, answerURL: string): Promise<void> {
  const image = await loadImage(imageURL);
  if (typeof image.decode === "function") {
    await image.decode();
  }
  if (image.naturalWidth !== 128 || image.naturalHeight !== 1) {
    throw new Error("Invalid image answer dimensions");
  }
  const canvas = document.createElement("canvas");
  canvas.width = 128;
  canvas.height = 1;
  const context = canvas.getContext("2d");
  if (context === null) {
    throw new Error("Image answer canvas is unavailable");
  }
  context.drawImage(image, 0, 0);
  const pixels = context.getImageData(0, 0, 128, 1).data;
  let answer = "";
  for (let x = 0; x < 128; x++) {
    const offset = x * 4;
    const value = pixels[offset];
    if (
      (value !== 0 && value !== 255) ||
      pixels[offset + 1] !== value ||
      pixels[offset + 2] !== value ||
      pixels[offset + 3] !== 255
    ) {
      throw new Error("Image answer pixels were modified");
    }
    answer += value === 0 ? "0" : "1";
  }
  const response = await fetch(answerURL, {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "text/plain" },
    body: answer,
  });
  if (!response.ok) {
    throw new Error("Image answer was rejected");
  }
}

const script = document.currentScript as HTMLScriptElement;
const work = answerImage(
  script.getAttribute("data-image-url")!,
  script.getAttribute("data-answer-url")!,
);
registerExtension(work);
// Validation remains server-side; avoid a rejection before the main script waits.
void work.catch(() => undefined);
