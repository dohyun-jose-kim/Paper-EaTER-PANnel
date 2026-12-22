// Loopback API client. The launch token arrives once in the URL fragment
// (#t=<64 hex>), moves to sessionStorage, and the fragment is replaced.
const KEY = "token";

/**
 * pageId names this page load. It lives in memory only: sessionStorage is
 * copied when the user duplicates a tab, so it cannot tell the copy apart.
 */
export const pageId: string = crypto.randomUUID();

/** hashForView maps a launcher view name to a route. Unknown names give "#/home". */
export function hashForView(view: string | null): string {
  if (view === "reviews") return "#/attention/reviews";
  if (view === "pauses") return "#/attention/pauses";
  if (view && /^paper\/[0-9a-f]{64}\/(plan|run|review|finalize|done|confirm|result)$/.test(view)) return "#/" + view;
  return "#/home";
}

let onDuplicate: () => void = () => {};
/** watchDuplicate registers the callback that runs when the backend refuses this page. */
export function watchDuplicate(f: () => void): void {
  onDuplicate = f;
}

export function captureToken(): void {
  const m = /^#t=([0-9a-f]{64})$/.exec(location.hash);
  if (!m) return;
  sessionStorage.setItem(KEY, m[1]);
  history.replaceState(
    null,
    "",
    location.pathname + location.search + hashForView(new URLSearchParams(location.search).get("view")),
  );
}

export const token = (): string => sessionStorage.getItem(KEY) ?? "";

export let profileScope = "";
export function setProfileScope(scope: string) {
  profileScope = scope;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly body: unknown,
  ) {
    super(describe(status, body));
  }
  get conflict(): boolean {
    return this.status === 409;
  }
}

function describe(status: number, body: unknown): string {
  if (body && typeof body === "object" && "error" in body) return String((body as { error: unknown }).error);
  if (typeof body === "string" && body.trim()) return body.trim();
  if (status === 401) return "The session token is missing or expired. Reopen the app from the launcher.";
  return `Request failed (HTTP ${status}).`;
}

export function api(path: string, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  headers.set("X-App-Token", token());
  headers.set("X-Page", pageId);
  if (profileScope) headers.set("X-Profile-Scope", profileScope);
  return fetch(path, { ...init, headers }).then((r) => {
    if (r.status === 403 && r.headers.get("X-Dashboard") === "duplicate") onDuplicate();
    return r;
  });
}

export async function parse<T>(r: Response): Promise<T> {
  const text = await r.text();
  let body: unknown = text;
  try {
    body = text ? JSON.parse(text) : null;
  } catch {
    /* keep text */
  }
  if (!r.ok) throw new ApiError(r.status, body);
  return body as T;
}

export async function getJSON<T>(path: string, signal?: AbortSignal): Promise<T> {
  return parse<T>(await api(path, { signal }));
}

export async function postJSON<T>(path: string, body: unknown, keepalive = false): Promise<T> {
  return parse<T>(
    await api(path, {
      method: "POST",
      keepalive,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    }),
  );
}

export async function upload<T>(path: string, file: File): Promise<T> {
  const form = new FormData();
  form.append("file", file, file.name);
  return parse<T>(await api(path, { method: "POST", body: form }));
}

export const newRequestId = (): string => crypto.randomUUID();
