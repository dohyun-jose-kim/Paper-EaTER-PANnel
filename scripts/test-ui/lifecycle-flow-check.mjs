// One pass through the paper lifecycle in headless Chrome against a fresh
// fake-CLI app: Profile → Home → Import → Plan → Run → Review → Finalize →
// Done, then the Dashboard filter, the shell layout at three sizes and a
// cancelled file picker on Import.
// Usage: node lifecycle-flow-check.mjs <launch URL> <DevTools port> <fixtures dir> <non-PDF file> <screenshot dir>
import { readFileSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";
import { connect, sleep } from "./cdp-driver.mjs";

const [url, port, fixtures, notPdf, shots] = process.argv.slice(2);
const origin = new URL(url).origin;
const PDFS = ["arxiv-2612.17337v1.pdf", "arxiv-2612.13658v1.pdf", "arxiv-2612.17307v1.pdf"].map((f) => `${fixtures}/${f}`);
const results = [];
const check = (name, ok, detail = "") => {
  results.push({ name, ok: !!ok });
  console.log(`${ok ? "PASS" : "FAIL"}  ${name}${detail ? "  (" + detail + ")" : ""}`);
};
const b = await connect(Number(port));
const go = (hash) => b.go(origin + "/ui/" + hash);
const setValue = (sel, v) =>
  b.eval(`(() => { const el = document.querySelector(${JSON.stringify(sel)}); Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value").set.call(el, ${JSON.stringify(v)}); el.dispatchEvent(new Event("input", {bubbles:true})); el.dispatchEvent(new Event("change", {bubbles:true})); return true; })()`);
const api = (path) =>
  b.eval(`(async () => { const h = {"X-App-Token": sessionStorage.getItem("token")}; h["X-Profile-Scope"] = (await (await fetch("/api/profiles", {headers: h})).json()).scope; return await (await fetch(${JSON.stringify(path)}, {headers: h})).json(); })()`);
const shellRects = `JSON.stringify([".bar1", ".bar2", ".stage-box", ".menu-item"].map(q => [...document.querySelectorAll(q)].map(e => { const r = e.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round).join(","); })))`;
const step = async (name, fn) => {
  try {
    await fn();
  } catch (e) {
    check(name, false, e.message);
    await b.shot(`${shots}/failed-${name.replace(/[^a-z0-9]+/gi, "-")}.png`).catch(() => {});
    throw e;
  }
};

try {
  await b.viewport(1024, 768);
  await step("profile", async () => {
    await b.go(url);
    await b.wait(`!!document.querySelector('input[placeholder="e.g. default-research"]')`, "profile form");
    await setValue('input[placeholder="e.g. default-research"]', "researcher");
    await b.click("button", "Create profile");
    await b.wait(`!!document.querySelector(".home-continue")`, "Home continue card");
    check("profile: created, Home shows the Continue card", true);
  });

  await step("home", async () => {
    const h = await b.eval(`(() => { const t = document.querySelector(".home-title"); const i = document.querySelector(".home-info"); return { aria: t.getAttribute("aria-label"), href: i && i.href, target: i && i.target, caps: getComputedStyle(t.querySelector(".home-title-cap")).color, small: parseFloat(getComputedStyle(t.querySelector(".home-title-small")).fontSize), big: parseFloat(getComputedStyle(t).fontSize) }; })()`);
    check("home: title name and README link in a new window", h.aria === "Paper-EaTER-PANnel" && /github\.com/.test(h.href) && h.target === "_blank");
    check("home: capitals green, lowercase 3 pt smaller", h.caps === "rgb(155, 182, 89)" && Math.abs(h.big - h.small - 4) < 0.5, `${h.caps} ${h.big}/${h.small}px`);
    await b.shot(`${shots}/01-home.png`);
  });

  await step("import", async () => {
    await go("#/import");
    await b.wait(`!!document.querySelector(".import-drop input[type=file]")`, "import picker");
    const stages = await b.eval(`document.querySelectorAll(".stage-box").length`);
    check("pipeline bar: seven stage boxes", stages === 7, String(stages));
    await b.files(".import-drop input[type=file]", [PDFS[0], notPdf]);
    await b.wait(`document.body.innerText.includes("Only PDF files can be imported")`, "non-PDF stop", 10000);
    check("import: a selection with a non-PDF file stops", true);
    await b.files(".import-drop input[type=file]", PDFS.slice(0, 2));
    await b.wait(`document.querySelectorAll("fieldset.import-file").length === 2`, "2 rows", 30000);
    await b.eval(`[...document.querySelectorAll("fieldset.import-file select")].forEach(s => { s.value = "register"; s.dispatchEvent(new Event("change", {bubbles:true})); }); true`);
    await b.files(".import-drop input[type=file]", [PDFS[2]]);
    await b.wait(`document.querySelectorAll("fieldset.import-file").length === 3`, "3 rows", 30000);
    const kept = await b.eval(`[...document.querySelectorAll("fieldset.import-file select")].map(s => s.value).join(",")`);
    check("import: added PDF joins the batch, earlier decisions kept", kept === "register,register,", kept);
    await b.eval(`[...document.querySelectorAll("fieldset.import-file select")].forEach(s => { s.value = "register"; s.dispatchEvent(new Event("change", {bubbles:true})); }); true`);
    await b.shot(`${shots}/03-import.png`);
    await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent === "Register batch" && !x.disabled)`, "register enabled");
    await b.click("button", "Register batch");
    await b.wait(`location.hash.startsWith("#/library")`, "library after register", 20000);
    const ps = await api("/api/papers");
    check("import: three papers registered at stage Import", ps.length === 3 && ps.every((p) => p.stage === "import"), ps.map((p) => p.stage).join(","));
  });

  const papers = await api("/api/papers");
  const id = papers[0].digest;
  await step("plan", async () => {
    await go(`#/paper/${id}/plan`);
    await b.wait(`document.querySelectorAll(".side-list input[type=checkbox]").length === 3`, "3 checkboxes");
    await b.wait(`[...document.querySelectorAll("label")].some(l => l.textContent.trim() === "claude")`, "routes");
    await b.eval(`(() => { const o = [...document.querySelectorAll("label")].find(l => l.textContent.trim() === "claude").querySelector("input"); if (!o.checked) o.click(); return true; })()`);
    await sleep(300);
    const btn = `(() => { const x = [...document.querySelectorAll("button")].find(b => b.textContent.trim() === "Build plan"); return JSON.stringify({ y: Math.round(x.getBoundingClientRect().y), disabled: x.disabled }); })()`;
    const one = JSON.parse(await b.eval(btn));
    await b.eval(`[...document.querySelectorAll(".side-list input[type=checkbox]")].find(c => !c.checked).click(); true`);
    await sleep(300);
    const two = JSON.parse(await b.eval(btn));
    const notice = await b.eval(`document.querySelector(".batch-slot").innerText`);
    check("plan: one paper enables Build plan", !one.disabled);
    check("plan: two papers show the batch notice and disable Build plan at the same place", two.disabled && two.y === one.y && notice.includes("single paper pipeline"));
    await b.shot(`${shots}/04-plan-two-papers.png`);
    await b.eval(`[...document.querySelectorAll(".side-list input[type=checkbox]")].filter(c => c.checked)[1].click(); true`);
    await sleep(300);
    await b.click("button", "Build plan");
    await b.wait(`location.hash.endsWith("/run")`, "Run after Build plan");
  });

  await step("run", async () => {
    await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent.startsWith("Approve and run") && !x.disabled)`, "approve enabled");
    const facts = `[...document.querySelectorAll(".run-facts dt")].map(d => d.textContent + "=" + d.nextElementSibling.textContent).join("|")`;
    const before = await b.eval(facts);
    check("run: preview shows putative title, prompt and State Run - Preview", /^Putative title=.+\|Prompt=Standard prompt\|State=Run - Preview/.test(before), before.slice(0, 80));
    check("run: route table without Kind, no benchmark records", await b.eval(`!document.body.innerText.includes("Benchmark records") && ![...document.querySelectorAll(".run-screen th")].some(t => t.textContent === "Kind")`));
    const rects = `JSON.stringify([".run-facts", ".run-screen table", ".run-screen .actions"].map(q => { const r = document.querySelector(q).getBoundingClientRect(); return [r.x, r.y].map(Math.round); }))`;
    const r0 = await b.eval(rects);
    await b.shot(`${shots}/05-run-preview.png`);
    // A reload keeps the plan: the server reads the frozen plan back.
    const spec = `[...document.querySelectorAll(".run-screen table, .run-facts")].map(e => e.innerText).join("|")`;
    const s0 = await b.eval(spec);
    await b.reload();
    await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent.startsWith("Approve and run") && !x.disabled)`, "approve enabled after reload");
    const s1 = await b.eval(spec);
    check("run: a reload keeps the plan table and prompt, and Approve stays", s1 === s0, s1 === s0 ? "" : s1.slice(0, 120));
    await b.click("button", "Approve and run");
    await b.wait(`[...document.querySelectorAll(".run-facts dt")].some(d => d.textContent === "State" && d.nextElementSibling.textContent === "Finished")`, "run finished", 60000);
    check("run: approved run finishes with the fake CLI", true);
    check("run: no layout shift between preview and run", (await b.eval(rects)) === r0);
    await b.shot(`${shots}/06-run-finished.png`);
  });

  await step("review", async () => {
    await go(`#/paper/${id}/review`);
    await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent.trim() === "Confirm" && !x.disabled)`, "Confirm enabled", 30000);
    const panes = await b.eval(`JSON.stringify([...document.querySelectorAll(".doc-pdf,.doc-markdown")].map(e => Math.round(e.getBoundingClientRect().y)))`);
    const ys = JSON.parse(panes);
    check("review: PDF and Markdown side by side at 1024 px", ys.length === 2 && ys[0] === ys[1], panes);
    check("review: side list holds the paper", await b.eval(`!!document.querySelector(".side-list a[aria-current]")`));
    check("review: Re-run buttons present", await b.eval(`["Re-run", "Re-run with custom prompt"].every(t => [...document.querySelectorAll("button,a")].some(x => x.textContent.trim() === t))`));
    await b.shot(`${shots}/07-review.png`);
    await b.click("button", "Confirm");
    await b.wait(`location.hash.endsWith("/finalize") || location.hash.endsWith("/done")`, "Finalize after Confirm", 20000);
    check("review: Confirm opens Finalize", true);
  });

  await step("done", async () => {
    const end = Date.now() + 30000;
    let stage = "";
    while (Date.now() < end) {
      stage = (await api(`/api/papers/${id}`)).stage;
      if (stage === "done") break;
      await sleep(500);
    }
    check("finalize: the paper reaches Done", stage === "done", stage);
    await go(`#/paper/${id}/done`);
    await b.wait(`document.body.innerText.includes("Stored name")`, "stored name");
    await b.click("button", "Export");
    await b.wait(`document.body.innerText.includes("Exported to")`, "export", 20000);
    check("done: stored name shown and export written", true);
    await b.shot(`${shots}/08-done.png`);
    await go("#/dashboard/done");
    await sleep(800);
    const title = papers[0].title || papers[0].filename;
    check("dashboard: Done filter lists the paper", await b.eval(`document.body.innerText.includes(${JSON.stringify(title.slice(0, 30))})`));
  });

  await step("layout", async () => {
    const routes = ["#/dashboard", "#/library", "#/import", "#/settings", "#/trash", `#/paper/${id}/plan`, `#/paper/${id}/run`, `#/paper/${id}/review`, `#/paper/${id}/finalize`, `#/paper/${id}/done`];
    for (const [name, w, h, s] of [["800x600", 800, 600, 1], ["1024x768", 1024, 768, 1], ["zoom200", 512, 384, 2]]) {
      await b.viewport(w, h, s);
      let base, same = true, overflow = [];
      for (const r of routes) {
        await go(r);
        await sleep(600);
        const m = await b.eval(shellRects);
        base ??= m;
        if (m !== base) same = false;
        if (await b.eval(`document.documentElement.scrollWidth > innerWidth`)) overflow.push(r.replace(/[0-9a-f]{64}/, "<id>"));
      }
      check(`layout ${name}: shell has the same rectangles on ${routes.length} routes`, same);
      check(`layout ${name}: no horizontal overflow`, overflow.length === 0, overflow.join(" "));
    }
  });

  await step("cancel", async () => {
    await b.viewport(1024, 768);
    await go("#/import");
    const input = ".import-drop input[type=file]";
    await b.wait(`!!document.querySelector("${input}:not(:disabled)")`, "import picker");
    // Record every request that is not a GET. An upload, a registration or a
    // run approval is one of them.
    await b.eval(`(() => { window.sent = []; const f = window.fetch; window.fetch = (u, o) => { if (o && o.method && o.method !== "GET") window.sent.push(o.method + " " + u); return f(u, o); }; return true; })()`);
    const sent = () => b.eval(`window.sent.join(" ")`);
    // Library entries and model call starts (dispatch grants) of this profile.
    const server = async () => {
      const u = await api("/api/usage");
      return { batch: (await api("/api/batch/status")).id, papers: (await api("/api/papers")).map((p) => p.digest).sort().join(), calls: u.reduce((n, c) => n + c.dayStarts + c.possible, 0) };
    };
    // This simulates a cancelled picker at the DOM level. It does not open the
    // native dialog, which headless Chrome cannot show. A browser reports a
    // cancel as a "cancel" event, or as a "change" with an empty FileList.
    const cancel = async () => {
      const n = await b.eval(`(() => { const el = document.querySelector("${input}"); el.dispatchEvent(new Event("cancel", {bubbles:true})); el.value = ""; el.dispatchEvent(new Event("change", {bubbles:true})); return el.files.length; })()`);
      if (n !== 0) throw new Error("cancel: the FileList is not empty");
      await sleep(800);
    };
    const rows = () => b.eval(`[...document.querySelectorAll("fieldset.import-file")].map(f => f.querySelector(".import-name").textContent + "=" + f.querySelector("select").value).join()`);

    const s0 = await server();
    await cancel();
    const s1 = await server();
    const w1 = await sent();
    check("cancel, no batch: no upload, batch, library entry or model call", !w1 && !s1.batch && !(await rows()) && s1.papers === s0.papers && s1.calls === s0.calls && s0.calls > 0, w1);

    // Two new PDFs: fixture copies with other bytes, so each has a new digest.
    const copies = [0, 1].map((i) => {
      const path = `${dirname(notPdf)}/single-${i + 1}.pdf`;
      writeFileSync(path, Buffer.concat([readFileSync(PDFS[i]), Buffer.from("\n% cancel check\n")]));
      return path;
    });
    const choose = async (path) => {
      await b.wait(`!!document.querySelector("${input}:not(:disabled)")`, "import picker");
      await b.files(input, [path]);
      await b.wait(`document.querySelectorAll("fieldset.import-file").length === 1`, "1 row", 30000);
      await b.eval(`(() => { const s = document.querySelector("fieldset.import-file select"); s.value = "register"; s.dispatchEvent(new Event("change", {bubbles:true})); return true; })()`);
    };
    const register = async () => {
      await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent === "Register batch" && !x.disabled)`, "register enabled");
      await b.click("button", "Register batch");
      await b.wait(`location.hash.endsWith("/plan")`, "Plan after register", 20000);
    };
    const count = (s) => s.papers.split(",").length;

    await choose(copies[0]);
    // The decision is in React state once Register is enabled.
    await b.wait(`[...document.querySelectorAll("button")].some(x => x.textContent === "Register batch" && !x.disabled)`, "register enabled");
    const s2 = await server();
    const r2 = await rows();
    const w2 = await sent();
    check("cancel: a single PDF then opens a batch", !!s2.batch && w2.includes("/api/batch/open"), w2);
    await cancel();
    const s3 = await server();
    const r3 = await rows();
    check("cancel, open batch: same batch, row and decision; no request", (await sent()) === w2 && s3.batch === s2.batch && r2.endsWith("=register") && r3 === r2 && s3.papers === s0.papers && s3.calls === s0.calls, `${r2} -> ${r3}`);
    await register();
    const s4 = await server();
    await go("#/import");
    await choose(copies[1]);
    await register();
    const s5 = await server();
    check("cancel: two successive single-PDF imports register", count(s4) === count(s0) + 1 && count(s5) === count(s0) + 2 && !s5.batch && s5.calls === s0.calls, `${count(s0)} ${count(s4)} ${count(s5)}`);
  });
} catch {
  // The failed step is already reported.
}
if (b.logs.length) console.log("Browser errors:\n  " + b.logs.join("\n  "));
b.close();
const failed = results.filter((r) => !r.ok).length;
console.log(`\n${results.length - failed} passed, ${failed} failed`);
process.exit(failed || !results.length ? 1 : 0);
