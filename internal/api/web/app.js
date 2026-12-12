// Minimal shell for EV-05 primitives. The launch token arrives in the URL
// fragment, moves to sessionStorage, and the fragment is removed.
const m = /^#t=([0-9a-f]{64})$/.exec(location.hash);
if (m) {
  sessionStorage.setItem("token", m[1]);
  history.replaceState(null, "", location.pathname);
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
    const rd = r.body.pipeThrough(new TextDecoderStream()).getReader();
    let buf = "";
    while (out.length < max) {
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
        if (ev.id) out.push(ev);
      }
    }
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
  const d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
  let ink = 0;
  for (let i = 0; i < d.length; i += 4) if (d[i] < 128 && d[i + 3] > 0) ink++;
  return { pages: doc.numPages, width: c.width, height: c.height, ink, version: pdfjs.version };
}

window.app = { api, showFile, saveDoc, stream, renderPDF, hasToken: () => token() !== "", hash: () => location.hash };
document.getElementById("status").textContent = "ready";
