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

/** With reveal, a new boxes array scrolls its first outline into view. */
export function PdfPage({ path, page, boxes, reveal }: { path: string; page: number; boxes: Box[]; reveal?: boolean }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const outline = useRef<HTMLElement>(null);
  // The page on the canvas, in PDF points. Page sizes can differ within one PDF.
  const [shown, setShown] = useState<{ page: number; width: number; height: number }>();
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
        return r.promise.then(() => live && setShown({ page, width: vp.width / s, height: vp.height / s }));
      })
      .catch((e: Error) => live && e?.name !== "RenderingCancelledException" && setError("Could not render page " + page + "."));
    return () => {
      live = false;
      task?.cancel();
    };
  }, [path, page]);

  useEffect(() => {
    if (reveal) outline.current?.scrollIntoView({ block: "nearest" });
  }, [reveal, boxes, shown]);

  return (
    <div className="sheet">
      <canvas ref={canvas} aria-label={`Source PDF, page ${page}`} />
      {shown?.page === page &&
        boxes
          // The outline stays on the page, as the figure crop does (poppler.Crop).
          // A box with no area on the page is not drawn.
          .map((box) => {
            const x = (v: number) => Math.min(Math.max(v, 0), shown.width);
            const y = (v: number) => Math.min(Math.max(v, 0), shown.height);
            return { XMin: x(box.XMin), YMin: y(box.YMin), XMax: x(box.XMax), YMax: y(box.YMax) };
          })
          .filter((b) => b.XMax > b.XMin && b.YMax > b.YMin)
          .map((b, i) => (
            <i
              key={i}
              ref={i === 0 ? outline : undefined}
              style={{
                left: `${(b.XMin / shown.width) * 100}%`,
                top: `${(b.YMin / shown.height) * 100}%`,
                width: `${((b.XMax - b.XMin) / shown.width) * 100}%`,
                height: `${((b.YMax - b.YMin) / shown.height) * 100}%`,
              }}
            />
          ))}
      {error && <p className="notice error">{error}</p>}
    </div>
  );
}
