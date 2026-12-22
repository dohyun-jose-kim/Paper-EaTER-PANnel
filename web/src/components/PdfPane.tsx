// The source PDF as one scrollable column of all pages. A page is rendered only
// while it is near the visible part, so a long paper stays fast.
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { Box } from "../api/types";
import { onPage, PdfPage, pageSizes, type PageSize } from "./PdfPage";

const PAD = 10; // the padding of .doc-scroll

/** A new target object scrolls to its page, and to its first box. A user's
 * "Show on page" sets explicit, which also brings the pane into view. */
export type PdfTarget = { page: number; boxes: Box[]; explicit?: boolean };

export function PdfPane({ path, pages, target, regions }: { path: string; pages: number; target: PdfTarget; regions: Map<number, Box[]> }) {
  const scroll = useRef<HTMLDivElement>(null);
  const [sizes, setSizes] = useState<PageSize[]>([]);
  const [error, setError] = useState("");
  const [current, setCurrent] = useState(1);
  const [near, setNear] = useState<ReadonlySet<number>>(new Set());
  // The position of the last jump. Its scroll event must not change the page number.
  const jumped = useRef<number>(undefined);

  useEffect(() => {
    let live = true;
    setSizes([]);
    setError("");
    setNear(new Set());
    setCurrent(1);
    jumped.current = undefined;
    pageSizes(path).then(
      (s) => live && setSizes(s),
      () => live && setError("Could not open the PDF."),
    );
    return () => {
      live = false;
    };
  }, [path]);

  const pageElement = (n: number) => scroll.current?.querySelector<HTMLElement>(`[data-page="${n}"]`);

  useEffect(() => {
    const root = scroll.current;
    if (!root || !sizes.length) return;
    const seen = new IntersectionObserver(
      (entries) =>
        setNear((old) => {
          const next = new Set(old);
          for (const e of entries) {
            const n = Number((e.target as HTMLElement).dataset.page);
            if (e.isIntersecting) next.add(n);
            else next.delete(n);
          }
          return next;
        }),
      { root, rootMargin: "100% 0px" },
    );
    root.querySelectorAll("[data-page]").forEach((el) => seen.observe(el));
    return () => seen.disconnect();
  }, [sizes]);

  function jump(n: number, box?: Box) {
    const root = scroll.current;
    const el = pageElement(n);
    if (!root || !el) return;
    let top = el.offsetTop - PAD;
    const size = sizes[n - 1];
    const b = box && onPage(box, size);
    if (b) {
      // A box below the visible part of the page top scrolls further, its top first.
      const y = (v: number) => el.offsetTop + (v / size.height) * el.offsetHeight;
      const bottom = y(b.YMax) + PAD - root.clientHeight;
      if (bottom > top) top = Math.min(y(b.YMin) - PAD, bottom);
    }
    root.scrollTop = top;
    jumped.current = root.scrollTop;
    setCurrent(n);
  }

  useLayoutEffect(() => {
    if (!sizes.length) return;
    jump(target.page, target.boxes[0]);
    // On a narrow window the pane itself can be off screen.
    if (target.explicit) scroll.current?.scrollIntoView({ block: "nearest" });
  }, [target, sizes]);

  function onScroll() {
    const root = scroll.current;
    if (!root || !sizes.length) return;
    if (jumped.current !== undefined && Math.abs(root.scrollTop - jumped.current) <= 1) return;
    jumped.current = undefined;
    // The current page is the last one that starts in the upper third.
    const mark = root.scrollTop + root.clientHeight / 3;
    let n = 1;
    root.querySelectorAll<HTMLElement>("[data-page]").forEach((el) => {
      if (el.offsetTop <= mark) n = Number(el.dataset.page);
    });
    if (root.scrollTop + root.clientHeight >= root.scrollHeight - 1) n = sizes.length;
    setCurrent(n);
  }

  return (
    <>
      <PageBar page={current} pages={sizes.length || pages} onPage={(n) => jump(n)} />
      <div ref={scroll} className="doc-scroll" tabIndex={0} role="group" aria-label="PDF pages" onScroll={onScroll}>
        {error && <p className="notice error">{error}</p>}
        {sizes.map((size, i) => (
          <div key={i} className="pdf-page" data-page={i + 1}>
            {near.has(i + 1) ? (
              <PdfPage
                path={path}
                page={i + 1}
                size={size}
                boxes={target.page === i + 1 ? target.boxes : []}
                regions={regions.get(i + 1)}
              />
            ) : (
              <div className="sheet" style={{ aspectRatio: `${size.width} / ${size.height}` }} />
            )}
          </div>
        ))}
      </div>
    </>
  );
}

function PageBar({ page, pages, onPage }: { page: number; pages: number; onPage: (page: number) => void }) {
  const [draft, setDraft] = useState<string>(); // set while the field is edited
  const commit = () => {
    const n = Number(draft);
    if (draft && Number.isInteger(n) && n >= 1 && n <= pages && n !== page) onPage(n);
    setDraft(undefined);
  };
  return (
    <div className="doc-bar">
      <button type="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>
        Previous page
      </button>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          commit();
        }}
      >
        <label htmlFor="doc-page">Page</label>
        <input
          id="doc-page"
          className="mono"
          type="text"
          inputMode="numeric"
          autoComplete="off"
          value={draft ?? page}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={commit}
        />
        <span>
          of <span className="mono">{pages}</span>
        </span>
      </form>
      <button type="button" disabled={page >= pages} onClick={() => onPage(page + 1)}>
        Next page
      </button>
    </div>
  );
}
