// One shared event stream per tab. text/event-stream is read through fetch so
// the token header can be sent. The stream resumes from the last complete
// event; a "resync" event tells every subscriber to refetch its snapshot.
import { useEffect, useRef, useSyncExternalStore } from "react";
import { api } from "./client";

export type StreamEvent = { id: string; event: string; data: unknown };
type Handler = (ev: StreamEvent) => void;
export type Connection = "connecting" | "connected" | "reconnecting" | "stopped";

const handlers = new Set<Handler>();
const watchers = new Set<() => void>();
let connection: Connection = "connecting";
let started = false;
let stopped = false;

function setConnection(c: Connection) {
  connection = c;
  watchers.forEach((w) => w());
}

/** stop ends reconnection after the backend reports that it stopped. */
export function stopStream(): void {
  stopped = true;
  setConnection("stopped");
}

async function read(body: ReadableStream<Uint8Array>, consume: (ev: StreamEvent) => void) {
  const reader = body.pipeThrough(new TextDecoderStream() as unknown as ReadableWritablePair<string, Uint8Array>).getReader();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) return;
    buf += value;
    let i: number;
    while ((i = buf.indexOf("\n\n")) >= 0) {
      const block = buf.slice(0, i);
      buf = buf.slice(i + 2);
      const ev: Record<string, string> = {};
      for (const line of block.split("\n")) {
        const at = line.indexOf(": ");
        if (at < 0) continue;
        const k = line.slice(0, at);
        if (k === "id" || k === "event" || k === "data") ev[k] = line.slice(at + 2);
      }
      if (!ev.id) continue;
      let data: unknown = ev.data;
      try {
        data = JSON.parse(ev.data ?? "null");
      } catch {
        /* plain text payload */
      }
      consume({ id: ev.id, event: ev.event ?? "message", data });
    }
  }
}

async function run() {
  let lastId = "";
  while (!stopped) {
    try {
      const headers: Record<string, string> = { "X-Client": "tab" };
      if (lastId) headers["Last-Event-ID"] = lastId;
      const r = await api("/api/events", { headers });
      if (r.status === 403 && r.headers.get("X-Dashboard") === "duplicate") {
        started = false; // The duplicate page opens no stream. A later claim starts it again.
        return;
      }
      if (!r.ok || !r.body) throw new Error(String(r.status));
      setConnection("connected");
      await read(r.body, (ev) => {
        lastId = ev.id;
        handlers.forEach((h) => h(ev));
      });
    } catch {
      /* resume below */
    }
    if (stopped) break;
    setConnection("reconnecting");
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
}

function ensureStarted() {
  if (started) return;
  started = true;
  void run();
}

/** subscribeEvents calls handler for every event; it returns the unsubscribe function. */
export function subscribeEvents(handler: Handler): () => void {
  handlers.add(handler);
  ensureStarted();
  return () => {
    handlers.delete(handler);
  };
}

/** useEvents calls onEvent for every event whose name is in kinds ("*" = all). */
export function useEvents(kinds: readonly string[], onEvent: Handler): void {
  const ref = useRef(onEvent);
  ref.current = onEvent;
  const key = kinds.join(",");
  useEffect(() => {
    const wanted = new Set(key.split(","));
    const h: Handler = (ev) => {
      if (wanted.has("*") || wanted.has(ev.event)) ref.current(ev);
    };
    handlers.add(h);
    ensureStarted();
    return () => {
      handlers.delete(h);
    };
  }, [key]);
}

export function useConnection(): Connection {
  return useSyncExternalStore(
    (w) => {
      watchers.add(w);
      return () => watchers.delete(w);
    },
    () => connection,
  );
}
