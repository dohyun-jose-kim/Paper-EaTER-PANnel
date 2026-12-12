// Decision prototype client. Token: URL fragment → sessionStorage.
const m = /^#t=([0-9a-f]{64})$/.exec(location.hash);
if (m) { sessionStorage.setItem("token", m[1]); history.replaceState(null, "", location.pathname); }
const token = () => sessionStorage.getItem("token") || "";
const $ = (id) => document.getElementById(id);
const post = (path, body, extra = {}) => fetch(path, Object.assign({ method: "POST", headers: { "X-App-Token": token(), "Content-Type": "application/json" }, body: JSON.stringify(body || {}) }, extra));

let st = null;
let askID = null; // set while answering a question from the launcher
const phaseText = { processing: "Processing", waiting: "Waiting for your review", idle: "Idle", stopping: "Stopping…", stopped: "Stopped — you can close this tab" };

// The close guard is on while work is active and the user has not chosen background or stop.
const guarded = () => st && ["processing", "waiting", "stopping"].includes(st.phase) && !st.background;
addEventListener("beforeunload", (e) => {
  if (!guarded()) return;
  e.preventDefault();
  e.returnValue = "Processing is still running."; // Chrome shows its own fixed text
});
// Tell the backend that this was a close, not a network drop. keepalive lets the request outlive the page.
addEventListener("pagehide", () => { post("/api/closing", {}, { keepalive: true }).catch(() => {}); });

function render() {
  if (!st) return;
  $("phase").textContent = phaseText[st.phase] || st.phase;
  $("elapsed").textContent = `${Math.floor(st.elapsedS / 60)}:${String(st.elapsedS % 60).padStart(2, "0")} elapsed`;
  $("bar").max = st.planned; $("bar").value = st.done;
  $("current").textContent = st.phase === "processing" ? `Call ${st.done + 1} of ${st.planned} · ${st.current} · ${st.callElapsedS}s` : `${st.done} of ${st.planned} calls done`;
  $("long").hidden = !st.longCall;
  $("reviews").textContent = st.reviewsWaiting ? `${st.reviewsWaiting} review items waiting` : "";
  $("bg").hidden = !st.background || st.phase === "stopped";
  $("quit").disabled = $("cancelCall").disabled = st.phase === "stopping" || st.phase === "stopped";
}

function openDialog(source) {
  $("dlgTitle").textContent = source ? `Quit requested from ${source}` : "Processing is still running";
  $("dlgBody").textContent = `${st.done} of ${st.planned} calls done, ${st.reviewsWaiting} review items waiting. Choose what happens to processing.`;
  const d = $("dlg");
  if (!d.open) d.showModal();
  d.focus(); // keep focus off the buttons: no preselected choice
}

for (const b of document.querySelectorAll("#dlg button")) {
  b.addEventListener("click", async () => {
    const choice = b.dataset.choice;
    $("dlg").close();
    if (askID) { const id = askID; askID = null; await post("/api/answer", { id, choice }); }
    else await post("/api/quit", { choice, source: "tab Quit button" });
  });
}
$("dlg").addEventListener("cancel", (e) => e.preventDefault()); // Esc does not pick a choice
$("dlg").tabIndex = -1;
$("quit").addEventListener("click", () => { askID = null; openDialog(""); });
$("cancelCall").addEventListener("click", async () => { if (confirm("Cancel the current call? It is recorded as cancelled, not failed.")) await post("/api/cancel-call"); });

// fetch-based SSE so the token can go in a header; reconnect after a drop.
async function connect() {
  for (;;) {
    try {
      const r = await fetch("/api/events", { headers: { "X-App-Token": token(), "X-Client": "tab" } });
      if (!r.ok) throw new Error(r.status);
      $("conn").textContent = "connected";
      const rd = r.body.pipeThrough(new TextDecoderStream()).getReader();
      let buf = "";
      for (;;) {
        const { value, done } = await rd.read();
        if (done) break;
        buf += value;
        let i;
        while ((i = buf.indexOf("\n\n")) >= 0) {
          const block = buf.slice(0, i); buf = buf.slice(i + 2);
          let type = "", data = "";
          for (const line of block.split("\n")) {
            if (line.startsWith("event: ")) type = line.slice(7);
            else if (line.startsWith("data: ")) data = line.slice(6);
          }
          if (!data) continue;
          const v = JSON.parse(data);
          if (type === "state") { st = v; render(); }
          else if (type === "ask") { askID = v.id; openDialog(v.source); }
          else if (type === "asked" && v.id !== askID && $("dlg").open && askID) { askID = null; $("dlg").close(); }
        }
      }
    } catch (e) { /* retry */ }
    $("conn").textContent = st && st.phase === "stopped" ? "backend stopped" : "reconnecting";
    if (st && st.phase === "stopped") return;
    await new Promise((res) => setTimeout(res, 1000));
  }
}
connect();
window.proto = { state: () => st, guarded };
