// Renders the Markdown result of a whole-paper call. The text is untrusted
// model output: this file builds React elements only, shows unknown HTML as
// text. It shows an image only when the caller gives a blob URL for that file
// (see ImagesContext); it never loads a URL from the text. Every scan is linear in the text length and
// nesting is limited, so malformed Markdown cannot block the page.
import { createContext, createElement, memo, useContext, useMemo, type ReactNode } from "react";
import type { Box } from "../api/types";

/** Moves the PDF pane to a page. box is absent when the result gives no usable region. */
export type ShowRegion = (page: number, box?: Box) => void;
type Context = { pages: number; onShow: ShowRegion };

const MAX_BLOCK_DEPTH = 12;
const MAX_INLINE_DEPTH = 64;

// ---- inline ----

const ESCAPABLE = /[!-/:-@[-`{-~]/;
const SPACE = /\s/;
const PUNCTUATION = /[\p{P}\p{S}]/u;
const ENTITIES: Record<string, string> = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: "\u00a0" };

type Frame = { mark: string; literal: string; start: number; children: ReactNode[] };

function append(to: ReactNode[], node: ReactNode) {
  if (typeof node === "string" && typeof to[to.length - 1] === "string") to[to.length - 1] += node;
  else to.push(node);
}

/** The index of a closing mark after from, or -1. Remembers failures so that repeated openers stay linear. */
function closer(src: string, last: Map<string, number>, mark: string, from: number): number {
  let l = last.get(mark);
  if (l === undefined) last.set(mark, (l = src.lastIndexOf(mark)));
  return l < from ? -1 : src.indexOf(mark, from);
}

/** Reads "(destination "title")" at i and returns the destination and the next index. */
function destination(src: string, i: number): { url: string; end: number } | undefined {
  const limit = Math.min(src.length, i + 1000);
  let depth = 0;
  for (let j = i; j < limit; j++) {
    const c = src[j];
    if (c === "\\") j++;
    else if (c === "(") depth++;
    else if (c === ")" && --depth === 0) {
      const inner = src.slice(i + 1, j).trim();
      const space = inner.search(SPACE);
      const url = space < 0 ? inner : inner.slice(0, space);
      const title = space < 0 ? "" : inner.slice(space).trim();
      if (title && !(title.length > 1 && /^["'(]/.test(title) && /["')]$/.test(title))) return undefined;
      return { url: url.startsWith("<") && url.endsWith(">") ? url.slice(1, -1) : url, end: j + 1 };
    }
  }
  return undefined;
}

const slug = (text: string) =>
  text
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, "")
    .replace(/\s/g, "-");
const anchorId = (name: string) => "md-" + name;

function link(url: string, children: ReactNode[], key: number): ReactNode {
  if (url.length > 1 && url.startsWith("#"))
    return (
      <a
        key={key}
        href={url}
        onClick={(e) => {
          // The app routes by the URL fragment: scroll without changing it.
          e.preventDefault();
          let name = url.slice(1);
          try {
            name = decodeURIComponent(name);
          } catch {
            /* keep the text as written */
          }
          document.getElementById(anchorId(name))?.scrollIntoView();
        }}
      >
        {children}
      </a>
    );
  if (!/^(https?:\/\/|mailto:)/i.test(url)) return undefined;
  return (
    <a key={key} href={url} target="_blank" rel="noopener noreferrer">
      {children}
    </a>
  );
}

function inline(src: string): ReactNode[] {
  let key = 0;
  const root: Frame = { mark: "", literal: "", start: 0, children: [] };
  const stack: Frame[] = [root];
  const opened = new Map<string, number>(); // open frames per mark
  const last = new Map<string, number>();
  let codeEnds: Map<number, number> | undefined;
  const special = /[\\`*_$[\]!<&\n]|https?:\/\//g;

  const top = () => stack[stack.length - 1];
  const text = (s: string) => append(top().children, s);
  const isOpen = (mark: string) => !!opened.get(mark);
  const open = (mark: string, literal: string, start: number) => {
    if (stack.length > MAX_INLINE_DEPTH) return text(literal);
    stack.push({ mark, literal, start, children: [] });
    opened.set(mark, (opened.get(mark) ?? 0) + 1);
  };
  /** Closes the innermost frame with this mark. Unclosed marks inside it become text. */
  const close = (mark: string): Frame => {
    let i = stack.length - 1;
    while (stack[i].mark !== mark) i--;
    const frame = stack[i];
    for (const f of stack.splice(i)) {
      opened.set(f.mark, opened.get(f.mark)! - 1);
      if (f === frame) continue;
      append(frame.children, f.literal);
      for (const c of f.children) append(frame.children, c);
    }
    return frame;
  };
  const element = (tag: string, children: ReactNode[]) => append(top().children, createElement(tag, { key: key++ }, children));
  const lineBreak = () => append(top().children, <br key={key++} />);

  let i = 0;
  while (i < src.length) {
    special.lastIndex = i;
    const m = special.exec(src);
    if (!m) {
      text(src.slice(i));
      break;
    }
    if (m.index > i) text(src.slice(i, m.index));
    i = m.index;
    const c = src[i];

    if (c === "\\") {
      const next = src[i + 1] ?? "";
      const end = next === "(" ? closer(src, last, "\\)", i + 2) : next === "[" ? closer(src, last, "\\]", i + 2) : -1;
      if (end > 0) {
        append(top().children, <code key={key++} className="math">{src.slice(i, end + 2)}</code>);
        i = end + 2;
      } else if (next === "\n") {
        lineBreak();
        i += 2;
      } else if (next && ESCAPABLE.test(next)) {
        text(next);
        i += 2;
      } else {
        text(c);
        i++;
      }
    } else if (c === "`") {
      let n = 1;
      while (src[i + n] === "`") n++;
      if (!codeEnds) {
        // For each run of backticks, the next run of the same length.
        codeEnds = new Map();
        const next = new Map<number, number>();
        for (const r of [...src.matchAll(/`+/g)].reverse()) {
          const end = next.get(r[0].length);
          if (end !== undefined) codeEnds.set(r.index, end);
          next.set(r[0].length, r.index);
        }
      }
      const end = codeEnds.get(i);
      if (end === undefined) {
        text(src.slice(i, i + n));
        i += n;
      } else {
        let code = src.slice(i + n, end).replace(/\n/g, " ");
        if (code.startsWith(" ") && code.endsWith(" ") && code.trim()) code = code.slice(1, -1);
        append(top().children, <code key={key++}>{code}</code>);
        i = end + n;
      }
    } else if (c === "$") {
      // Equations stay as LaTeX source, with their delimiters.
      const mark = src[i + 1] === "$" ? "$$" : "$";
      let end = closer(src, last, mark, i + mark.length);
      if (mark === "$") {
        while (end > 0 && src[end - 1] === "\\") end = src.indexOf("$", end + 1);
        if (end > 0 && (end === i + 1 || SPACE.test(src[i + 1]) || SPACE.test(src[end - 1]) || /\d/.test(src[end + 1] ?? ""))) end = -1;
      }
      if (end < 0) {
        text(mark);
        i += mark.length;
      } else {
        append(top().children, <code key={key++} className="math">{src.slice(i, end + mark.length)}</code>);
        i = end + mark.length;
      }
    } else if (c === "*" || c === "_") {
      let n = 1;
      while (src[i + n] === c) n++;
      const before = src[i - 1] ?? " ";
      const after = src[i + n] ?? " ";
      const left = !SPACE.test(after) && (!PUNCTUATION.test(after) || SPACE.test(before) || PUNCTUATION.test(before));
      const right = !SPACE.test(before) && (!PUNCTUATION.test(before) || SPACE.test(after) || PUNCTUATION.test(after));
      const canOpen = left && (c === "*" || !right || PUNCTUATION.test(before));
      const canClose = right && (c === "*" || !left || PUNCTUATION.test(after));
      i += n;
      if (n > 3) {
        text(c.repeat(n));
        continue;
      }
      while (n > 0 && canClose) {
        let mark = "";
        if (n === 3 && (top().mark === c || top().mark === c + c)) mark = top().mark;
        else if (n >= 2 && isOpen(c + c)) mark = c + c;
        else if (isOpen(c) && (n !== 2 || !canOpen)) mark = c;
        if (!mark) break;
        const frame = close(mark);
        element(mark.length === 2 ? "strong" : "em", frame.children);
        n -= mark.length;
      }
      if (n >= 2 && canOpen) {
        open(c + c, c + c, i);
        n -= 2;
      }
      if (n === 1 && canOpen) open(c, c, i);
      else if (n) text(c.repeat(n));
    } else if (c === "[" || (c === "!" && src[i + 1] === "[")) {
      const literal = c === "[" ? "[" : "![";
      i += literal.length;
      open("[", literal, i);
    } else if (c === "]") {
      if (!isOpen("[")) {
        text(c);
        i++;
        continue;
      }
      const frame = close("[");
      const label = src.slice(frame.start, i);
      const target = src[i + 1] === "(" ? destination(src, i + 1) : undefined;
      const node = !target ? undefined : frame.literal === "![" ? <Figure key={key} label={label} file={target.url} /> : link(target.url, frame.children, key);
      if (target && node) {
        key++;
        append(top().children, node);
        i = target.end;
      } else {
        text(frame.literal);
        for (const child of frame.children) append(top().children, child);
        text("]");
        i++;
      }
    } else if (c === "<") {
      const tag = /^<(\/?)(sup|sub)>/i.exec(src.slice(i, i + 6));
      const br = /^<br\s?\/?>/i.exec(src.slice(i, i + 6));
      const auto = !tag && /^<(?:https?:\/\/|mailto:)/i.test(src.slice(i, i + 9)) ? src.slice(i + 1, i + 2000).search(/[\s<>]/) : -1;
      if (tag) {
        const mark = tag[2].toLowerCase();
        if (!tag[1]) open(mark, tag[0], i);
        else if (isOpen(mark)) {
          const frame = close(mark);
          element(mark, frame.children);
        } else text(tag[0]);
        i += tag[0].length;
      } else if (br) {
        lineBreak();
        i += br[0].length;
      } else if (auto > 0 && src[i + 1 + auto] === ">") {
        const url = src.slice(i + 1, i + 1 + auto);
        append(top().children, isOpen("[") ? url : link(url, [url], key++));
        i += auto + 2;
      } else {
        text(c);
        i++;
      }
    } else if (c === "&") {
      const e = /^&(\w{2,4});/.exec(src.slice(i, i + 6));
      const value = e && Object.hasOwn(ENTITIES, e[1]) ? ENTITIES[e[1]] : undefined;
      text(value ?? c);
      i += value ? e![0].length : 1;
    } else if (c === "\n") {
      if (src.endsWith("  ", i) && i > 1) lineBreak();
      else text("\n");
      i++;
    } else if (c === "!") {
      text(c);
      i++;
    } else {
      // A bare web address. Trailing punctuation belongs to the sentence.
      const stop = /[\s<>"\]]/g;
      stop.lastIndex = i;
      const limit = stop.exec(src)?.index ?? src.length;
      let end = limit;
      let extra = 0; // closing parentheses without an opening one
      for (let j = i; j < limit; j++) {
        if (src[j] === "(") extra--;
        else if (src[j] === ")") extra++;
      }
      for (; end > i; end--) {
        const p = src[end - 1];
        if (p === ")" && extra > 0) extra--;
        else if (!".,;:!?'*_".includes(p)) break;
      }
      const url = src.slice(i, end);
      const address = url.length > m[0].length && !/\w/.test(src[i - 1] ?? "") && !isOpen("[");
      append(top().children, address ? link(url, [url], key++) : url);
      i = Math.max(end, i + m[0].length);
    }
  }

  // Marks that were never closed are text.
  for (const f of stack.slice(1)) {
    append(root.children, f.literal);
    for (const child of f.children) append(root.children, child);
  }
  return root.children;
}

/**
 * The images of the shown result: file name in the text (figures/<id>.png) to a
 * blob URL made by the caller, or to undefined when the image does not exist.
 * Without a map, the text names the image and loads nothing.
 */
export const ImagesContext = createContext<Record<string, string | undefined> | undefined>(undefined);

function Figure({ label, file }: { label: string; file: string }) {
  const images = useContext(ImagesContext);
  if (images) {
    const url = images[file];
    return url ? (
      <img className="result-image" src={url} alt={label || "Image"} title={file} />
    ) : (
      <span className="figure-placeholder" title={file}>
        {label || "Image"} <small>(no image for this link)</small>
      </span>
    );
  }
  return (
    <span className="figure-placeholder" title={file}>
      {label || "Image"} <small>(image not shown)</small>
    </span>
  );
}

// ---- blocks ----

const FENCE = /^ {0,3}(`{3,}|~{3,})([^`]*)$/;
const HEADING = /^ {0,3}(#{1,6})(?:[ \t]+(.*))?$/;
const QUOTE = /^ {0,3}>/;
const ITEM = /^( *)([-+*]|\d{1,9}[.)])(?: +(.*))?$/;
const MATH: [RegExp, (open: RegExpExecArray) => string][] = [
  [/^\s*\$\$/, () => "$$"],
  [/^\s*\\\[/, () => "\\]"],
  [/^\s*\\begin\{([a-zA-Z]{1,20}\*?)\}/, (m) => `\\end{${m[1]}}`],
];

const blank = (line: string) => line.trim() === "";
const indentOf = (line: string) => line.length - line.trimStart().length;

function isRule(line: string): boolean {
  if (indentOf(line) > 3 || !/^\s*[-*_]/.test(line)) return false;
  return /^(?:-{3,}|\*{3,}|_{3,})$/.test(line.replace(/\s/g, ""));
}

function splitRow(line: string): string[] {
  const s = line.trim();
  const cells: string[] = [];
  let cell = "";
  for (let i = s.startsWith("|") ? 1 : 0; i < s.length; i++) {
    if (s[i] === "\\" && s[i + 1] === "|") {
      cell += "|";
      i++;
    } else if (s[i] === "|") {
      cells.push(cell.trim());
      cell = "";
    } else cell += s[i];
  }
  if (cell.trim()) cells.push(cell.trim());
  return cells;
}

function isTable(lines: string[], i: number): boolean {
  const rule = lines[i + 1];
  if (!lines[i].includes("|") || !rule?.includes("-") || !/^[\s|:-]+$/.test(rule)) return false;
  const cells = splitRow(rule);
  return cells.every((c) => /^:?-+:?$/.test(c)) && cells.length === splitRow(lines[i]).length;
}

/** The last line of a display equation that starts at line i, or -1 when line i starts none. */
function mathEnd(lines: string[], i: number): number {
  for (const [start, end] of MATH) {
    const m = start.exec(lines[i]);
    if (!m) continue;
    const mark = end(m);
    const at = lines[i].indexOf(mark, m[0].length);
    if (at >= 0) return blank(lines[i].slice(at + mark.length)) ? i : -1;
    const limit = Math.min(lines.length, i + 200);
    for (let j = i + 1; j < limit && !blank(lines[j]); j++) if (lines[j].trimEnd().endsWith(mark)) return j;
    return -1;
  }
  return -1;
}

function startsBlock(lines: string[], i: number): boolean {
  const line = lines[i];
  if (HEADING.test(line) || FENCE.test(line) || QUOTE.test(line) || isRule(line) || isTable(lines, i)) return true;
  // As in CommonMark, only "1." interrupts a paragraph: "12. May" can be text.
  const item = ITEM.exec(line);
  return !!item?.[3] && (item[2].length === 1 || /^1[.)]$/.test(item[2]));
}

type Document = { context: Context; slugs: Map<string, number> };

function heading(doc: Document, level: number, raw: string, key: number): ReactNode {
  let text = raw.trim();
  let end = text.length;
  while (text[end - 1] === "#") end--;
  if (end === 0 || (end < text.length && SPACE.test(text[end - 1]))) text = text.slice(0, end).trimEnd();
  const name = slug(text);
  const n = doc.slugs.get(name) ?? 0;
  doc.slugs.set(name, n + 1);
  return createElement("h" + level, { key, id: anchorId(n ? `${name}-${n}` : name) }, inline(text));
}

function blocks(doc: Document, lines: string[], depth: number, tight = false): ReactNode[] {
  const out: ReactNode[] = [];
  let i = 0;
  while (i < lines.length) {
    const line = lines[i];
    const key = i;
    if (blank(line)) {
      i++;
      continue;
    }

    const fence = FENCE.exec(line);
    if (fence) {
      const indent = indentOf(line);
      const body: string[] = [];
      for (i++; i < lines.length; i++) {
        const t = lines[i].trim();
        if (t.length >= fence[1].length && t === fence[1][0].repeat(t.length)) break;
        body.push(lines[i].slice(Math.min(indent, indentOf(lines[i]))));
      }
      i++;
      const code = body.join("\n");
      const region = fence[2].trim().toLowerCase() === "json" ? parseRegion(code) : undefined;
      out.push(region ? <Region key={key} region={region} context={doc.context} /> : <pre key={key}>{code}</pre>);
      continue;
    }

    const h = HEADING.exec(line);
    if (h) {
      out.push(heading(doc, h[1].length, h[2] ?? "", key));
      i++;
      continue;
    }

    if (isRule(line)) {
      out.push(<hr key={key} />);
      i++;
      continue;
    }

    if (QUOTE.test(line) && depth < MAX_BLOCK_DEPTH) {
      const body: string[] = [];
      for (; i < lines.length && QUOTE.test(lines[i]); i++) body.push(lines[i].replace(/^ {0,3}> ?/, ""));
      out.push(<blockquote key={key}>{blocks(doc, body, depth + 1)}</blockquote>);
      continue;
    }

    if (ITEM.test(line) && depth < MAX_BLOCK_DEPTH) {
      const list = readList(lines, i);
      i = list.end;
      const items = list.items.map((it, n) => (
        // The printed number is kept, also when the model skips one.
        <li key={n} value={it.number}>
          {blocks(doc, it.lines, depth + 1, !list.loose)}
        </li>
      ));
      out.push(list.ordered ? <ol key={key}>{items}</ol> : <ul key={key}>{items}</ul>);
      continue;
    }

    if (isTable(lines, i)) {
      const align = splitRow(lines[i + 1]).map((c) => (c.endsWith(":") ? (c.startsWith(":") ? "center" : "right") : undefined));
      const head = splitRow(line);
      const rows: string[][] = [];
      for (i += 2; i < lines.length && lines[i].includes("|"); i++) rows.push(splitRow(lines[i]));
      out.push(
        <div key={key} className="table-scroll">
          <table>
            <thead>
              <tr>
                {head.map((c, n) => (
                  <th key={n} scope="col" data-align={align[n]}>
                    {inline(c)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((r, n) => (
                <tr key={n}>
                  {r.map((c, k) => (
                    <td key={k} data-align={align[k]}>
                      {inline(c)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>,
      );
      continue;
    }

    const equation = mathEnd(lines, i);
    if (equation >= 0) {
      out.push(
        <pre key={key} className="math">
          {lines.slice(i, equation + 1).join("\n")}
        </pre>,
      );
      i = equation + 1;
      continue;
    }

    const start = i;
    for (i++; i < lines.length && !blank(lines[i]) && !startsBlock(lines, i); i++);
    const text = inline(
      lines
        .slice(start, i)
        .map((l) => l.trimStart())
        .join("\n")
        .trimEnd(),
    );
    out.push(tight ? <span key={key}>{text}</span> : <p key={key}>{text}</p>);
  }
  return out;
}

type ListItem = { number?: number; lines: string[] };

/** Reads the list that starts at line i. Two spaces are enough to nest under a numbered item. */
function readList(lines: string[], i: number): { items: ListItem[]; ordered: boolean; loose: boolean; end: number } {
  const type = (marker: string) => marker[marker.length - 1];
  const first = ITEM.exec(lines[i])!;
  const items: ListItem[] = [];
  let loose = false;
  let inner = 0; // the least indent of a line inside the current item
  let content = 0; // the indent of the text of the current item
  let gap = false;
  for (; i < lines.length; i++) {
    const line = lines[i];
    const item = items[items.length - 1];
    if (blank(line)) {
      gap = true;
      continue;
    }
    const indent = indentOf(line);
    if (item && indent >= inner) {
      if (gap) {
        item.lines.push("");
        loose = true;
      }
      item.lines.push(line.slice(Math.min(indent, content)));
    } else {
      const m = isRule(line) ? null : ITEM.exec(line);
      if (m && type(m[2]) === type(first[2])) {
        inner = indent + 2;
        content = m[3] === undefined ? inner : line.length - m[3].length;
        if (content > indent + m[2].length + 4) content = indent + m[2].length + 1;
        items.push({ number: m[2].length > 1 ? parseInt(m[2], 10) : undefined, lines: [line.slice(content)] });
        if (gap) loose = true;
      } else if (item && !gap && !m && !startsBlock(lines, i)) item.lines.push(line); // continued text without indent
      else break;
    }
    gap = false;
  }
  return { items, ordered: first[2].length > 1, loose, end: i };
}

// ---- figure, table and equation positions ----

type RegionData = { id: string; page?: number; box?: Box; rest: string[] };

/** Reads a json block that holds a position. Other json blocks stay code. */
function parseRegion(code: string): RegionData | undefined {
  try {
    const v: unknown = JSON.parse(code);
    if (!v || typeof v !== "object" || Array.isArray(v) || !("id" in v) || !("page" in v || "bbox" in v)) return undefined;
    const { id, page, bbox, ...rest } = v as Record<string, unknown>;
    const show = (x: unknown) => (typeof x === "string" ? x : JSON.stringify(x));
    return {
      id: show(id),
      page: Number.isInteger(page) && (page as number) > 0 ? (page as number) : undefined,
      box: toBox(bbox),
      rest: Object.entries(rest).map(([k, x]) => `${k}: ${Array.isArray(x) ? x.map(show).join(", ") || "none" : show(x)}`),
    };
  } catch {
    return undefined;
  }
}

/** bbox is [x0, y0, x1, y1] in PDF points, CropBox frame, origin at the top left. */
function toBox(v: unknown): Box | undefined {
  if (!Array.isArray(v) || v.length !== 4 || !v.every((n) => Number.isFinite(n))) return undefined;
  const [XMin, YMin, XMax, YMax] = v as number[];
  return XMin < XMax && YMin < YMax ? { XMin, YMin, XMax, YMax } : undefined;
}

/** The usable position of every region entry in the text, by page. */
export function regionBoxes(text: string): Map<number, Box[]> {
  const out = new Map<number, Box[]>();
  const lines = text.split(/\r\n|\r|\n/);
  for (let i = 0; i < lines.length; i++) {
    const fence = FENCE.exec(lines[i].trimStart()); // a block inside a list is indented
    if (!fence) continue;
    const body: string[] = [];
    for (i++; i < lines.length; i++) {
      const t = lines[i].trim();
      if (t.length >= fence[1].length && t === fence[1][0].repeat(t.length)) break;
      body.push(lines[i]);
    }
    const r = fence[2].trim().toLowerCase() === "json" ? parseRegion(body.join("\n")) : undefined;
    if (r?.page === undefined || !r.box) continue;
    out.set(r.page, [...(out.get(r.page) ?? []), r.box]);
  }
  return out;
}

function Region({ region: r, context }: { region: RegionData; context: Context }) {
  const inPaper = r.page !== undefined && (!context.pages || r.page <= context.pages);
  return (
    <div className="region">
      <span className="mono">{r.id}</span>
      {r.rest.map((t) => (
        <small key={t}>{t}</small>
      ))}
      {!r.box && <small>no usable region</small>}
      {inPaper ? (
        <button type="button" onClick={() => context.onShow(r.page!, r.box)}>
          Show on page {r.page}
        </button>
      ) : (
        <small>{r.page === undefined ? "no usable page number" : `page ${r.page} is not in this PDF`}</small>
      )}
    </div>
  );
}

const expandIndent = (line: string) => {
  const indent = line.slice(0, indentOf(line));
  return indent.includes("\t") ? indent.replace(/\t/g, "    ") + line.slice(indent.length) : line;
};

/** Markdown renders text once per text: keep onShow stable. pages is the page count of the PDF. */
export const Markdown = memo(function Markdown({
  text,
  pages,
  onShow,
  images,
}: {
  text: string;
  pages: number;
  onShow: ShowRegion;
  images?: Record<string, string | undefined>;
}) {
  const content = useMemo(
    () => blocks({ context: { pages, onShow }, slugs: new Map() }, text.split(/\r\n|\r|\n/).map(expandIndent), 0),
    [text, pages, onShow],
  );
  return (
    <div className="markdown">
      <ImagesContext.Provider value={images}>{content}</ImagesContext.Provider>
    </div>
  );
});
