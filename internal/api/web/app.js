// Minimal shell for EV-05 primitives. The launch token arrives in the URL
// fragment, moves to sessionStorage, and the fragment is removed.
const m = /^#t=([0-9a-f]{64})$/.exec(location.hash);
if (m) {
  sessionStorage.setItem("token", m[1]);
  history.replaceState(null, "", location.pathname + location.search);
}
const token = () => sessionStorage.getItem("token") || "";

async function api(path, opts = {}) {
  const headers = Object.assign({}, opts.headers || {}, { "X-App-Token": token() });
  return fetch(path, Object.assign({}, opts, { headers }));
}

// Untrusted file bytes are shown as text only.
async function showFile(path) {
  const r = await api("/api/file?path=" + encodeURIComponent(path));
  const t = await r.text();
  document.getElementById("file").textContent = t;
  return r.status;
}

async function saveDoc(version, body) {
  const r = await api("/api/doc", { method: "PUT", headers: { "If-Match": String(version), "Content-Type": "application/json" }, body: JSON.stringify({ body }) });
  return { status: r.status, json: await r.json().catch(() => null) };
}

// stream reads text/event-stream through fetch so the token header can be sent.
async function stream(lastId, max, timeoutMs) {
  const ctl = new AbortController();
  const timer = setTimeout(() => ctl.abort(), timeoutMs);
  const headers = lastId ? { "Last-Event-ID": lastId } : {};
  const out = [];
  try {
    const r = await api("/api/events", { headers, signal: ctl.signal });
    await readEvents(r, ev => { out.push(ev); return out.length < max; });
  } catch (e) { /* aborted */ }
  clearTimeout(timer);
  ctl.abort();
  return out;
}

async function renderPDF(path, pageNo) {
  const pdfjs = await import("/vendor/pdfjs/build/pdf.mjs");
  pdfjs.GlobalWorkerOptions.workerSrc = "/vendor/pdfjs/build/pdf.worker.mjs";
  const doc = await pdfjs.getDocument({ url: "/api/file?path=" + encodeURIComponent(path), httpHeaders: { "X-App-Token": token() }, isEvalSupported: false }).promise;
  const page = await doc.getPage(pageNo);
  const vp = page.getViewport({ scale: 1.5 });
  const c = document.getElementById("page");
  c.width = vp.width; c.height = vp.height;
  await page.render({ canvas: c, canvasContext: c.getContext("2d"), viewport: vp }).promise;
  c.hidden = false;
  const d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
  let ink = 0;
  for (let i = 0; i < d.length; i += 4) if (d[i] < 128 && d[i + 3] > 0) ink++;
  return { pages: doc.numPages, width: c.width, height: c.height, ink, version: pdfjs.version };
}

window.app = { api, showFile, saveDoc, stream, renderPDF, hasToken: () => token() !== "", hash: () => location.hash };
document.getElementById("status").textContent = "ready";

async function readEvents(r, consume) {
  const rd = r.body.pipeThrough(new TextDecoderStream()).getReader();
  let buf = "";
  for (;;) {
    const { value, done } = await rd.read();
    if (done) break;
    buf += value;
    let i;
    while ((i = buf.indexOf("\n\n")) >= 0) {
      const block = buf.slice(0, i); buf = buf.slice(i + 2);
      const ev = {};
      for (const line of block.split("\n")) {
        const [k, ...v] = line.split(": ");
        if (k === "id" || k === "event" || k === "data") ev[k] = v.join(": ");
      }
      if (ev.id && consume(ev) === false) return;
    }
  }
}

async function dashboardLifecycle() {
  const byId = id => document.getElementById(id);
  const conn = byId("conn");
  const cancelCall = byId("cancelCall");
  const bar = byId("bar");
  const phases = {
    idle: "Idle", processing: "Processing", waiting: "Waiting for your review",
    stopping: "Stopping…", stopped: "Stopped — you can close this tab"
  };
  const quit = document.getElementById("quit");
  quit.hidden = true;
  const dialog = document.getElementById("quit-dialog");
  const title = document.getElementById("quit-title");
  const force = dialog.querySelector('[data-choice="force"]');
  let state, question, lastID;
  const post = (path, body, keepalive = false) => api(path, {
    method: "POST", keepalive, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body)
  });
  function show(q) {
    question = q;
    title.textContent = q ? "Quit requested from " + q.source : "Quit?";
    if (!dialog.open) {
      dialog.showModal();
      title.focus();
    }
  }
  function render(s) {
    const previousForce = state?.forceAvailable;
    state = s;
    const seconds = Math.floor(s.elapsedS);
    byId("phase").textContent = phases[s.phase] || s.phase;
    byId("elapsed").textContent = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")} elapsed`;
    bar.max = Math.max(1, s.planned);
    bar.value = s.done;
    const summary = `${s.done} of ${s.planned} calls done`;
    const activeCall = s.phase === "processing" && s.current;
    byId("current").textContent = activeCall
      ? `Call ${s.done + 1} of ${s.planned} · ${s.current} · ${Math.floor(s.callElapsedS)}s`
      : summary;
    byId("long").hidden = !s.longCall;
    const reviews = `${s.reviewsWaiting} review ${s.reviewsWaiting === 1 ? "item" : "items"} waiting`;
    byId("reviews").textContent = s.reviewsWaiting ? reviews : "";
    byId("bg").hidden = !s.background || s.phase === "stopped";
    byId("quit-body").textContent = `${summary}, ${reviews}. Choose what happens to processing.`;
    cancelCall.disabled = !activeCall;
    quit.hidden = false;
    quit.disabled = s.phase === "stopped";
    force.hidden = !s.forceAvailable;
    if (s.ask) show(s.ask);
    else if (question || s.phase === "stopped") { question = null; dialog.close(); }
    if (s.forceAvailable && !previousForce && !dialog.open) show(null);
  }
  addEventListener("beforeunload", e => {
    if (state && !state.background && ["processing", "waiting", "stopping"].includes(state.phase)) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
  addEventListener("pagehide", () => { post("/api/closing", {}, true).catch(() => {}); });
  cancelCall.onclick = async () => {
    const current = state.current;
    if (!confirm(`Cancel the current call for ${current}?`)) return;
    try {
      const response = await post("/api/cancel-call", { current });
      if (response.status === 409) alert("This call is no longer cancellable.");
      else if (!response.ok) alert("Could not cancel the current call.");
    } catch { alert("Could not reach the backend."); }
  };
  quit.onclick = () => {
    if (state.phase === "idle") post("/api/quit", { choice: "stop", source: "tab" });
    else show(null);
  };
  dialog.oncancel = e => e.preventDefault();
  dialog.onclick = async e => {
    const choice = e.target.dataset.choice;
    if (!choice) return;
    const answering = question;
    const response = answering
      ? await post("/api/answer", { id: answering.id, choice })
      : await post("/api/quit", { choice, source: "tab" });
    if (response.ok && question === answering) {
      if (!answering && choice === "background") state.background = true;
      question = null;
      dialog.close();
    }
  };
  conn.textContent = "connecting";
  while (!state || state.phase !== "stopped") {
    try {
      const headers = { "X-Client": "tab" };
      if (lastID) headers["Last-Event-ID"] = lastID;
      const r = await api("/api/events", { headers });
      if (!r.ok) throw new Error(r.status);
      conn.textContent = "connected";
      await readEvents(r, ev => {
        lastID = ev.id;
        const data = JSON.parse(ev.data);
        if (ev.event === "lifecycle") render(data);
        if (ev.event === "ask") show(data);
        if (ev.event === "asked" && question?.id === data.id) { question = null; dialog.close(); }
        if (state?.phase === "stopped") conn.textContent = "backend stopped";
      });
    } catch { /* Resume from the last complete event. */ }
    if (state?.phase === "stopped") break;
    conn.textContent = "reconnecting";
    await new Promise(resolve => setTimeout(resolve, 1000));
  }
}
if (document.querySelector("main[data-lifecycle]")) dashboardLifecycle();

// Read-only review of a selected paper. The snapshot owns all vote calculations.
async function showPaperReview(paper) {
  const panel = document.getElementById("paper-review");
  panel.hidden = false;
  const add = (parent, tag, value) => {
    const el = document.createElement(tag);
    el.textContent = value;
    parent.append(el);
    return el;
  };
  const showGroups = (parent, groups, candidates) => {
    for (const { Order, Tally } of groups) {
      const list = add(parent, "ul", "");
      list.setAttribute("aria-label", "Element " + Order);
      for (const group of Tally.groups) {
        const candidate = candidates.get(group.candidateIds[0]);
        add(list, "li", `${group.votes}/${Tally.planned} · ${candidate.Kind} · ${candidate.Text}`);
      }
      if (!Tally.usable) add(list, "li", `0/${Tally.planned} usable`);
    }
  };
  try {
    const response = await api("/api/review?paper=" + encodeURIComponent(paper));
    if (!response.ok) throw new Error(response.status);
    const { Runs } = await response.json();
    if (!Runs.length) add(panel, "p", "No approved runs for this paper.");
    for (const run of Runs) {
      add(panel, "h2", "Run " + run.RunID);
      const candidates = new Map();
      for (const page of run.Pages || []) {
        for (const call of page.Observations) {
          for (const candidate of call.Candidates || []) candidates.set(candidate.ID, candidate);
        }
      }
      for (const page of run.Pages || []) {
        const section = add(panel, "section", "");
        add(section, "h3", `Page ${page.Number} · ${page.CallKind}`);
        showGroups(section, page.Groups, candidates);
        if (page.Comparison) {
          const comparison = add(section, "details", "");
          add(comparison, "summary", `Compare ${page.Comparison.CallKind} result (LLM-Proposed)`);
          showGroups(comparison, page.Comparison.Groups, candidates);
        }
      }
      for (const page of run.Unscored || []) {
        add(panel, "p", `Page ${page.Number} · ${page.CallKind} unscored · ${page.Reason}`);
      }
    }
  } catch {
    add(panel, "p", "Could not load this paper’s review.");
  }
}
const selectedPaper = new URLSearchParams(location.search).get("paper");
if (selectedPaper) showPaperReview(selectedPaper);
