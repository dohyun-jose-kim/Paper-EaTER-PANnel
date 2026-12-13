// Renders one source page with PDF.js and outlines the candidate region.
// PDF.js (pdfjs-dist, Apache-2.0) is bundled and loaded on first use. WebAssembly
// decoders are off so the page CSP stays free of 'wasm-unsafe-eval'; pdf.js then
// uses its JavaScript fallbacks for JPEG 2000 and JBIG2 images.
import { useEffect, useRef, useState } from "react";
import workerUrl from "pdfjs-dist/build/pdf.worker.min.mjs?url";
import { token, profileScope } from "../api/client";
import { fileURL } from "../api/endpoints";
import type { Box } from "../api/types";

const DATA = "/ui/pdfjs/";

type PdfDoc = { numPages: number; getPage: (n: number) => Promise<PdfPageProxy> };
type PdfPageProxy = {
  getViewport: (o: { scale: number }) => { width: number; height: number };
  render: (o: object) => { promise: Promise<void>; cancel: () => void };
};

let pdfjs: Promise<typeof import("pdfjs-dist")> | undefined;
function loadPdfJs() {
  pdfjs ??= import("pdfjs-dist").then((m) => {
    m.GlobalWorkerOptions.workerSrc = workerUrl;
    return m;
  });
  return pdfjs;
}

const docs = new Map<string, Promise<PdfDoc>>();
function loadDoc(path: string): Promise<PdfDoc> {
  const key = profileScope + ":" + path;
  const scope = profileScope;
  let d = docs.get(key);
  if (!d) {
    d = loadPdfJs().then(
      (m) =>
        m.getDocument({
          url: fileURL(path),
          httpHeaders: { "X-App-Token": token(), "X-Profile-Scope": scope },
          enableXfa: false,
          useWasm: false,
          wasmUrl: DATA + "wasm/",
          cMapUrl: DATA + "cmaps/",
          cMapPacked: true,
          standardFontDataUrl: DATA + "standard_fonts/",
        }).promise as unknown as Promise<PdfDoc>,
    );
    d.catch(() => docs.delete(key));
    docs.set(key, d);
  }
  return d;
}

export function PdfPage({ path, page, boxes }: { path: string; page: number; boxes: Box[] }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const [scale, setScale] = useState(0);
  const [error, setError] = useState("");

  useEffect(() => {
    let task: { cancel: () => void } | undefined;
    let live = true;
    setError("");
    loadDoc(path)
      .then((doc) => doc.getPage(page))
      .then((p) => {
        const c = canvas.current;
        if (!live || !c) return;
        const s = 1.5;
        const vp = p.getViewport({ scale: s });
        c.width = vp.width;
        c.height = vp.height;
        const r = p.render({ canvas: c, canvasContext: c.getContext("2d"), viewport: vp });
        task = r;
        return r.promise.then(() => live && setScale(s));
      })
      .catch((e: Error) => live && e?.name !== "RenderingCancelledException" && setError("Could not render page " + page + "."));
    return () => {
      live = false;
      task?.cancel();
    };
  }, [path, page]);

  return (
    <div className="sheet">
      <canvas ref={canvas} aria-label={`Source PDF, page ${page}`} />
      {scale > 0 &&
        canvas.current &&
        boxes.map((b, i) => {
          const c = canvas.current!;
          return (
            <i
              key={i}
              style={{
                left: `${((b.XMin * scale) / c.width) * 100}%`,
                top: `${((b.YMin * scale) / c.height) * 100}%`,
                width: `${(((b.XMax - b.XMin) * scale) / c.width) * 100}%`,
                height: `${(((b.YMax - b.YMin) * scale) / c.height) * 100}%`,
              }}
            />
          );
        })}
      {error && <p className="notice error">{error}</p>}
    </div>
  );
}
