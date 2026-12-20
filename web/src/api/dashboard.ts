// The one working Dashboard page. The backend grants the role to one page at
// a time. Every other page is a duplicate and only explains why.
import { useEffect, useSyncExternalStore } from "react";
import { api, parse, watchDuplicate } from "./client";

export type Role = "checking" | "active" | "duplicate";

let role: Role = "checking";
const watchers = new Set<() => void>();

function setRole(r: Role) {
  if (role === r) return;
  role = r;
  watchers.forEach((w) => w());
}

watchDuplicate(() => setRole("duplicate"));

/** claim asks the backend for the role. It resolves to the answer. */
export async function claim(): Promise<Role> {
  try {
    const r = await parse<{ role: string }>(await api("/api/dashboard/claim", { method: "POST" }));
    setRole(r.role === "active" ? "active" : "duplicate");
  } catch {
    // The backend is not reachable. The app shows its own error. The backend
    // still refuses state changes from a page that does not hold the role.
    setRole("active");
  }
  return role;
}

export function useRole(): Role {
  useEffect(() => {
    void claim();
  }, []);
  return useSyncExternalStore(
    (w) => {
      watchers.add(w);
      return () => watchers.delete(w);
    },
    () => role,
  );
}
