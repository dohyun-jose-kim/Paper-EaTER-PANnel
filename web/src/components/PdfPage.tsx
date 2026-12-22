// Renders one source page with PDF.js, outlines the candidate region and draws
// the boxes of the regions that are cropped as images.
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
  cleanup: () => boolean;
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

export type PageSize = { width: number; height: number };

const SCALE = 1.5;

/** The displayed size of every page, in PDF points. */
export function pageSizes(path: string): Promise<PageSize[]> {
  return loadDoc(path).then((doc) =>
    Promise.all(
      Array.from({ length: doc.numPages }, (_, i) =>
        doc.getPage(i + 1).then((p) => {
          const { width, height } = p.getViewport({ scale: 1 });
          return { width, height };
        }),
      ),
    ),
  );
}

/** A box limited to the page, or undefined when it has no area on the page (poppler.Crop). */
export function onPage(box: Box, page: PageSize): Box | undefined {
  const x = (v: number) => Math.min(Math.max(v, 0), page.width);
  const y = (v: number) => Math.min(Math.max(v, 0), page.height);
  const b = { XMin: x(box.XMin), YMin: y(box.YMin), XMax: x(box.XMax), YMax: y(box.YMax) };
  return b.XMax > b.XMin && b.YMax > b.YMin ? b : undefined;
}

/** boxes get the attention outline, regions the image boxes. size gives the canvas its shape before the render. */
export function PdfPage({ path, page, boxes, regions = [], size }: { path: string; page: number; boxes: Box[]; regions?: Box[]; size?: PageSize }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  // The page on the canvas, in PDF points. Page sizes can differ within one PDF.
  const [shown, setShown] = useState<PageSize & { page: number }>();
  const [error, setError] = useState("");

  useEffect(() => {
    let task: { cancel: () => void } | undefined;
    let proxy: { cleanup: () => unknown } | undefined;
    let live = true;
    setError("");
    loadDoc(path)
      .then((doc) => doc.getPage(page))
      .then((p) => {
        proxy = p;
        const c = canvas.current;
        if (!live || !c) return;
        const vp = p.getViewport({ scale: SCALE });
        c.width = vp.width;
        c.height = vp.height;
        const r = p.render({ canvas: c, canvasContext: c.getContext("2d"), viewport: vp });
        task = r;
        return r.promise.then(() => live && setShown({ page, width: vp.width / SCALE, height: vp.height / SCALE }));
      })
      .catch((e: Error) => live && e?.name !== "RenderingCancelledException" && setError("Could not render page " + page + "."));
    return () => {
      live = false;
      task?.cancel();
      proxy?.cleanup(); // free the page's decoded resources once it leaves the screen
    };
  }, [path, page]);

  const marks = (list: Box[], className: string) =>
    shown?.page === page &&
    list.map((box, i) => {
      const b = onPage(box, shown);
      return (
        b && (
          <i
            key={className + i}
            className={className}
            style={{
              left: `${(b.XMin / shown.width) * 100}%`,
              top: `${(b.YMin / shown.height) * 100}%`,
              width: `${((b.XMax - b.XMin) / shown.width) * 100}%`,
              height: `${((b.YMax - b.YMin) / shown.height) * 100}%`,
            }}
          />
        )
      );
    });

  return (
    <div className="sheet">
      <canvas
        ref={canvas}
        width={size && Math.floor(size.width * SCALE)}
        height={size && Math.floor(size.height * SCALE)}
        aria-label={`Source PDF, page ${page}`}
      />
      {marks(regions, "region-box")}
      {marks(boxes, "source-outline")}
      {error && <p className="notice error">{error}</p>}
    </div>
  );
}
