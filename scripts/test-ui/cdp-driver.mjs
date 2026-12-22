// Minimal Chrome DevTools Protocol driver for scripts/test (Node 22+: global fetch and WebSocket).
import { writeFileSync } from "node:fs";

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// Connect to the first page of a Chrome that listens on the given DevTools port.
export async function connect(port) {
  let page;
  for (let i = 0; i < 100 && !page; i++) {
    try {
      page = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((t) => t.type === "page");
    } catch {}
    if (!page) await sleep(100);
  }
  if (!page) throw new Error("no Chrome page on port " + port);
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r, j) => {
    ws.addEventListener("open", r, { once: true });
    ws.addEventListener("error", j, { once: true });
  });
  let id = 0;
  const pending = new Map();
  const logs = [];
  ws.addEventListener("message", (ev) => {
    const m = JSON.parse(ev.data);
    if (m.id && pending.has(m.id)) {
      const { resolve, reject } = pending.get(m.id);
      pending.delete(m.id);
      m.error ? reject(new Error(JSON.stringify(m.error))) : resolve(m.result);
    } else if (m.method === "Runtime.consoleAPICalled" && m.params.type === "error") {
      logs.push("console error: " + m.params.args.map((a) => a.value ?? a.description).join(" "));
    } else if (m.method === "Page.javascriptDialogOpening") {
      // Accept leave-page and confirm dialogs, so a reload does not block.
      send("Page.handleJavaScriptDialog", { accept: true }).catch(() => {});
    } else if (m.method === "Runtime.exceptionThrown") {
      logs.push("exception: " + (m.params.exceptionDetails.exception?.description ?? m.params.exceptionDetails.text));
    }
  });
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const n = ++id;
      pending.set(n, { resolve, reject });
      ws.send(JSON.stringify({ id: n, method, params }));
    });
  await send("Runtime.enable");
  await send("Page.enable");
  const b = {
    logs,
    async eval(expr) {
      const r = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
      if (r.exceptionDetails) throw new Error("eval: " + (r.exceptionDetails.exception?.description ?? r.exceptionDetails.text));
      return r.result.value;
    },
    async wait(expr, label, ms = 20000) {
      const end = Date.now() + ms;
      while (Date.now() < end) {
        try {
          if (await b.eval(expr)) return;
        } catch {}
        await sleep(150);
      }
      throw new Error("timeout: " + label);
    },
    async viewport(width, height, scale = 1) {
      await send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: scale, mobile: false });
    },
    // A hash-only change does not reload the page; load about:blank first when a reload is needed.
    async go(url) {
      await send("Page.navigate", { url });
      await sleep(500);
    },
    // reload keeps the URL; the token stays in sessionStorage.
    async reload() {
      await send("Page.reload", {});
      await sleep(800);
    },
    async files(selector, paths) {
      const { root } = await send("DOM.getDocument", {});
      const { nodeId } = await send("DOM.querySelector", { nodeId: root.nodeId, selector });
      if (!nodeId) throw new Error("files: no " + selector);
      await send("DOM.setFileInputFiles", { nodeId, files: paths });
      await sleep(300);
    },
    async shot(path) {
      const r = await send("Page.captureScreenshot", { format: "png" });
      writeFileSync(path, Buffer.from(r.data, "base64"));
    },
    async click(selector, text) {
      const ok = await b.eval(
        `(() => { const el = [...document.querySelectorAll(${JSON.stringify(selector)})].find(e => e.textContent.trim().includes(${JSON.stringify(text)}) && !e.disabled); if (!el) return false; el.click(); return true; })()`,
      );
      if (!ok) throw new Error(`click: no enabled ${selector} with "${text}"`);
      await sleep(250);
    },
    close() {
      ws.close();
    },
  };
  return b;
}
