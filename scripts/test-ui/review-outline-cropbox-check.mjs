// The Review outline on the CropBox and /Rotate 90 fixtures, at two viewport
// widths (#39). For each fixture: import, plan and run with the fake CLI, open
// Review, press "Show on page 1" of fig-1, then measure the outline and read
// pixels of the page canvas.
// The expected frame is the displayed CropBox after /Rotate, origin top-left,
// in PDF points.
// Usage: node review-outline-cropbox-check.mjs <launch URL> <DevTools port> <fixtures dir> <screenshot dir>
import { readFileSync } from "node:fs";
import { connect, sleep } from "./cdp-driver.mjs";

const [url, port, fixtures, shots] = process.argv.slice(2);
const origin = new URL(url).origin;
const expected = JSON.parse(readFileSync(`${fixtures}/expected-marker-boxes-in-displayed-cropbox-frame.json`, "utf8"));
const FIG1 = [50, 80, 545, 400]; // the fig-1 bbox of cmd/fakecli/markdown.go
const WIDTHS = [1280, 800];
const results = [];
const check = (name, ok, detail = "") => {
  results.push({ name, ok: !!ok });
  console.log(`${ok ? "PASS" : "FAIL"}  ${name}${detail ? "  (" + detail + ")" : ""}`);
};
const n = (v) => Number(v.toFixed(2));
const list = (a) => "[" + a.map(n).join(", ") + "]";
const b = await connect(Number(port));
const go = (hash) => b.go(origin + "/ui/" + hash);
const setValue = (sel, v) =>
  b.eval(`(() => { const el = document.querySelector(${JSON.stringify(sel)}); Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value").set.call(el, ${JSON.stringify(v)}); el.dispatchEvent(new Event("input", {bubbles:true})); el.dispatchEvent(new Event("change", {bubbles:true})); return true; })()`);
const api = (path) =>
  b.eval(`(async () => { const h = {"X-App-Token": sessionStorage.getItem("token")}; h["X-Profile-Scope"] = (await (await fetch("/api/profiles", {headers: h})).json()).scope; return await (await fetch(${JSON.stringify(path)}, {headers: h})).json(); })()`);

// Import one fixture, run it with the fake CLI and return its digest.
async function prepare(pdf) {
  const before = (await api("/api/papers")).map((p) => p.digest);
  await go("#/import");
  await b.wait(`!!document.querySelector(".import-drop input[type=file]:not(:disabled)")`, "import picker");
  await b.files(".import-drop input[type=file]", [`${fixtures}/${pdf}`]);
  await b.wait(`document.querySelectorAll("fieldset.import-file").length === 1`, "1 row", 30000);
  await b.eval(`(() => { const s = document.querySelector("fieldset.import-file select"); s.value = "register"; s.dispatchEvent(new Event("change", {bubbles:true})); return true; })()`);
  await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent === "Register batch" && !x.disabled)`, "register enabled");
  await b.click("button", "Register batch");
  await b.wait(`!location.hash.startsWith("#/import")`, "leave Import after register", 20000);
  const added = (await api("/api/papers")).map((p) => p.digest).filter((d) => !before.includes(d));
  if (added.length !== 1) throw new Error("register: " + added.length + " new papers");
  const id = added[0];
  await go(`#/paper/${id}/plan`);
  await b.wait(`[...document.querySelectorAll("label")].some(l => l.textContent.trim() === "claude")`, "routes");
  await b.eval(`(() => { const o = [...document.querySelectorAll("label")].find(l => l.textContent.trim() === "claude").querySelector("input"); if (!o.checked) o.click(); return true; })()`);
  await sleep(300);
  await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent.trim() === "Build plan" && !x.disabled)`, "Build plan enabled");
  await b.click("button", "Build plan");
  await b.wait(`location.hash.endsWith("/run")`, "Run after Build plan");
  await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent.startsWith("Approve and run") && !x.disabled)`, "approve enabled");
  await b.click("button", "Approve and run");
  await b.wait(`[...document.querySelectorAll(".run-facts dt")].some(d => d.textContent === "State" && d.nextElementSibling.textContent === "Finished")`, "run finished", 60000);
  return id;
}

// The page of fig-1. The pane holds all pages; only page 1 is read here.
const SHEET = '.doc-pdf [data-page="1"] .sheet';
const CANVAS = SHEET + " canvas";

// The outline relative to the canvas, as fractions of the canvas rectangle.
const MEASURE = `(() => {
  const el = document.querySelector('${CANVAS}');
  const c = el.getBoundingClientRect();
  const marks = document.querySelectorAll(".doc-pdf .sheet i.source-outline");
  const frac = (o) => [(o.left - c.left) / c.width, (o.top - c.top) / c.height, (o.right - c.left) / c.width, (o.bottom - c.top) / c.height];
  return {
    marks: marks.length,
    css: [c.width, c.height],
    pixels: [el.width, el.height],
    outline: frac(document.querySelector('${SHEET} i.source-outline').getBoundingClientRect()),
    regions: [...document.querySelectorAll('${SHEET} i.region-box')].map((r) => frac(r.getBoundingClientRect())),
  };
})()`;

// Luminance of the canvas pixel at each point, given in PDF points.
const luminance = (points, size) => `(() => {
  const c = document.querySelector('${CANVAS}');
  const g = c.getContext("2d");
  return ${JSON.stringify(points)}.map(([x, y]) => {
    const [r, gr, bl, a] = g.getImageData(Math.floor(x * c.width / ${size[0]}), Math.floor(y * c.height / ${size[1]}), 1, 1).data;
    return a === 255 ? 0.2126 * r + 0.7152 * gr + 0.0722 * bl : -1;
  });
})()`;

try {
  await b.viewport(WIDTHS[0], 900);
  await b.go(url);
  await b.wait(`!!document.querySelector('input[placeholder="e.g. default-research"]')`, "profile form");
  await setValue('input[placeholder="e.g. default-research"]', "researcher");
  await b.click("button", "Create profile");
  await b.wait(`!!document.querySelector(".home-continue")`, "Home continue card");

  for (const f of expected.fixtures) {
    const fixture = f.pdf.replace(/\.pdf$/, "");
    const [W, H] = f.displayed_size;
    try {
      await b.viewport(WIDTHS[0], 900);
      const id = await prepare(f.pdf);
      await go(`#/paper/${id}/review`);
      const press = `[...document.querySelectorAll(".region")].find(r => r.querySelector(".mono").textContent === "fig-1")?.querySelector("button")`;
      await b.wait(`!!(${press})`, "fig-1 entry", 30000);
      await b.eval(`(${press}).click(), true`);
      // The outline appears only after the page is on the canvas.
      await b.wait(`!!document.querySelector('${SHEET} i.source-outline')`, "outline", 30000);

      const canvasWidth = {};
      for (const width of WIDTHS) {
        const tag = `${fixture} @${width}`;
        await b.viewport(width, 900);
        await b.wait(`window.innerWidth === ${width}`, `viewport ${width}`);
        await b.eval(`new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))`);
        const m = await b.eval(MEASURE);
        canvasWidth[width] = m.css[0];
        const [cw, ch] = m.css;
        const [pw, ph] = m.pixels;
        const off = Math.max(Math.abs(cw / ch / (W / H) - 1), Math.abs(pw / ph / (W / H) - 1));
        check(`${tag} a: canvas aspect equals displayed size ${W}x${H}`, off <= 0.01, `canvas ${n(cw)}x${n(ch)} css px, off ${n(off * 100)}%`);

        const got = m.outline.map((v, i) => v * (i % 2 ? H : W));
        const clip = FIG1.map((v, i) => Math.min(Math.max(v, 0), i % 2 ? H : W));
        const worst = (want) => Math.max(...got.map((v, i) => Math.abs(v - want[i])));
        // b1 compares only the sides that lie on the page, so it checks the
        // frame and scale apart from the clamping that b2 checks.
        const onPage = FIG1.map((v, i) => v >= 0 && v <= (i % 2 ? H : W));
        const worstOn = Math.max(...got.map((v, i) => (onPage[i] ? Math.abs(v - FIG1[i]) : 0)));
        check(`${tag} b1: one outline; its on-page sides equal the fig-1 bbox`, m.marks === 1 && worstOn <= 1, `outline ${list(got)} pt, bbox ${list(FIG1)}, worst ${n(worstOn)} pt`);
        check(`${tag} b2: outline equals the fig-1 bbox clipped to the page`, worst(clip) <= 1, `outline ${list(got)} pt, clipped ${list(clip)}, worst ${n(worst(clip))} pt`);

        // The red region boxes of page 1 include one on the fig-1 area.
        const red = m.regions.map((r) => r.map((v, i) => v * (i % 2 ? H : W)));
        check(`${tag} d: a region box equals the fig-1 bbox clipped to the page`, red.some((r) => r.every((v, i) => Math.abs(v - clip[i]) <= 1)), red.map(list).join(" "));

        const [x0, y0, x1, y1] = expected.square_fig_1;
        const cx = (x0 + x1) / 2, cy = (y0 + y1) / 2;
        const points = [[cx, cy], [x0 - 3, cy], [x1 + 3, cy], [cx, y0 - 3], [cx, y1 + 3]];
        const [inside, ...outside] = await b.eval(luminance(points, f.displayed_size));
        check(`${tag} c: square_fig_1 centre dark, 3 pt outside each side light`, inside >= 0 && inside < 64 && outside.every((v) => v > 192), `centre ${n(inside)}; left, right, top, bottom ${list(outside)}`);

        await b.eval(`document.querySelector(".doc-pdf").scrollIntoView({ block: "start" }), true`);
        await sleep(200);
        await b.shot(`${shots}/${fixture}-${width}.png`);
      }
      // The two widths must give two layouts, or the second pass measured the first.
      check(`${fixture}: the canvas is narrower at ${WIDTHS[1]} px than at ${WIDTHS[0]} px`, canvasWidth[WIDTHS[1]] < canvasWidth[WIDTHS[0]], `${n(canvasWidth[WIDTHS[0]])} -> ${n(canvasWidth[WIDTHS[1]])} css px`);
    } catch (e) {
      check(`${fixture}: steps`, false, e.message);
      await b.shot(`${shots}/failed-${fixture}.png`).catch(() => {});
    }
  }
} catch (e) {
  check("setup", false, e.message);
}
if (b.logs.length) console.log("Browser errors:\n  " + b.logs.join("\n  "));
b.close();
const failed = results.filter((r) => !r.ok).length;
console.log(`\n${results.length - failed} passed, ${failed} failed`);
process.exit(failed || !results.length ? 1 : 0);
