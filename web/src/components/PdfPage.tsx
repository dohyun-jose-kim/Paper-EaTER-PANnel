// Renders one source page with PDF.js and outlines the candidate region.
// PDF.js is loaded at run time from the backend, not bundled.
import { useEffect, useRef, useState } from "react";
import { token } from "../api/client";
import { fileURL } from "../api/endpoints";
import type { Box } from "../api/types";

const PDFJS_BASE = "/vendor/pdfjs/build"; // LLM-Proposed; production path decided with packaging

type PdfJs = {
  GlobalWorkerOptions: { workerSrc: string };
  getDocument: (src: object) => { promise: Promise<PdfDoc> };
};
type PdfDoc = { numPages: number; getPage: (n: number) => Promise<PdfPageProxy>; destroy: () => Promise<void> };
type PdfPageProxy = {
  getViewport: (o: { scale: number }) => { width: number; height: number };
  render: (o: object) => { promise: Promise<void>; cancel: () => void };
};

let pdfjs: Promise<PdfJs> | undefined;
function loadPdfJs(): Promise<PdfJs> {
  pdfjs ??= import(/* @vite-ignore */ `${PDFJS_BASE}/pdf.mjs`).then((m: PdfJs) => {
    m.GlobalWorkerOptions.workerSrc = `${PDFJS_BASE}/pdf.worker.mjs`;
    return m;
  });
  return pdfjs;
}

const docs = new Map<string, Promise<PdfDoc>>();
function loadDoc(path: string): Promise<PdfDoc> {
  let d = docs.get(path);
  if (!d) {
    d = loadPdfJs().then(
      (m) => m.getDocument({ url: fileURL(path), httpHeaders: { "X-App-Token": token() }, isEvalSupported: false }).promise,
    );
    d.catch(() => docs.delete(path));
    docs.set(path, d);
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
