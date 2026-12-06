import { registerExtension } from "@lib/extensions";

const namespace = "http://www.w3.org/2000/svg";
const script = document.currentScript as HTMLScriptElement;

function bodyReady(): Promise<void> {
  if (document.readyState !== "loading") return Promise.resolve();
  return new Promise((resolve) => {
    document.addEventListener("DOMContentLoaded", () => resolve(), {
      once: true,
    });
  });
}

// Reconstruct geometry instead of importing active SVG content from a response.
function copyGeometry(source: Element): SVGElement {
  const attributes: Record<string, string[]> = {
    svg: ["width", "height", "viewBox"],
    g: ["transform"],
    rect: ["id", "x", "y", "width", "height"],
  };
  if (
    source.namespaceURI !== namespace ||
    !Object.prototype.hasOwnProperty.call(attributes, source.localName)
  ) {
    throw new Error("Invalid SVG geometry");
  }
  const allowed = attributes[source.localName];
  const target = document.createElementNS(namespace, source.localName);
  for (const attribute of Array.from(source.attributes)) {
    if (attribute.name === "xmlns" && source.localName === "svg") continue;
    if (
      attribute.namespaceURI !== null ||
      allowed.indexOf(attribute.name) < 0
    ) {
      throw new Error("Invalid SVG geometry attribute");
    }
    target.setAttribute(attribute.name, attribute.value);
  }
  for (const child of Array.from(source.children)) {
    target.appendChild(copyGeometry(child));
  }
  return target;
}

function integer(value: number): number {
  const rounded = Math.round(value);
  if (!Number.isFinite(value) || Math.abs(value - rounded) > 0.0001) {
    throw new Error("Invalid SVG geometry measurement");
  }
  return rounded;
}

function measure(scene: SVGSVGElement): string {
  const rectangles = Array.from(scene.querySelectorAll("rect"));
  if (rectangles.length !== 8) throw new Error("Invalid SVG rectangle count");
  const rootMatrix = scene.getScreenCTM();
  if (rootMatrix === null) throw new Error("SVG coordinates are unavailable");
  const inverse = rootMatrix.inverse();
  return rectangles
    .map((rectangle, index) => {
      if (rectangle.id !== `rect-${index}`)
        throw new Error("Invalid SVG rectangle");
      const box = rectangle.getBBox();
      const matrix = rectangle.getScreenCTM();
      if (matrix === null) throw new Error("SVG coordinates are unavailable");
      const relative = inverse.multiply(matrix);
      const corners = [
        [box.x, box.y],
        [box.x + box.width, box.y],
        [box.x, box.y + box.height],
        [box.x + box.width, box.y + box.height],
      ].map(([x, y]) => {
        const point = scene.createSVGPoint();
        point.x = x;
        point.y = y;
        return point.matrixTransform(relative);
      });
      const x = Math.min(...corners.map((point) => point.x));
      const y = Math.min(...corners.map((point) => point.y));
      const width = Math.max(...corners.map((point) => point.x)) - x;
      const height = Math.max(...corners.map((point) => point.y)) - y;
      return [x, y, width, height].map(integer).join(",");
    })
    .join(";");
}

async function check(): Promise<void> {
  const response = await fetch(script.dataset.sceneUrl!, {
    credentials: "same-origin",
  });
  if (!response.ok) throw new Error("SVG geometry did not load");
  const parsed = new DOMParser().parseFromString(
    await response.text(),
    "image/svg+xml",
  );
  if (parsed.documentElement.localName !== "svg")
    throw new Error("Invalid SVG document");
  const scene = copyGeometry(parsed.documentElement) as SVGSVGElement;
  scene.setAttribute("aria-hidden", "true");
  scene.style.cssText =
    "position:fixed;left:-10000px;top:0;width:256px;height:256px;opacity:0;pointer-events:none";
  try {
    await bodyReady();
    document.body.appendChild(scene);
    const answer = measure(scene);
    const result = await fetch(script.dataset.answerUrl!, {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "text/plain" },
      body: answer,
    });
    if (!result.ok) throw new Error("SVG geometry answer was rejected");
  } finally {
    scene.remove();
  }
}

const pending = check();
registerExtension(pending);
void pending.catch(() => undefined);
