import { useEffect, useState } from "react";
import { getJSON, postJSON } from "../api/client";
import { href, shortId, useResource } from "../lib/hooks";
import { tabForStage } from "../lib/stages";
import type { Selection } from "./Profiles";
type Target = { profile: string; paper?: string; count: number };
export function Attention({ s, kind }: { s: Selection; kind: string }) {
  const targets = useResource(() => getJSON<Target[]>("/api/attention?kind=" + kind), [kind, s.scope], ["run", "review"]);
  const [error, fail] = useState("");
  const selected = new URLSearchParams(location.search).get("owner");
  async function open(t: Target) {
    if (t.profile !== s.active) {
      try {
        await postJSON("/api/profiles", { id: t.profile, scope: s.scope });
        const u = new URL(location.href);
        u.searchParams.set("owner", t.profile);
        history.replaceState(null, "", u);
        location.reload();
      } catch (e) {
        fail((e as Error).message);
      }
      return;
    }
    if (t.paper) {
      const u = new URL(location.href);
      u.search = "";
      history.replaceState(null, "", u);
      // replace: Back returns to the page before this one. The hashchange event updates the router.
      location.replace(href({ screen: "paper", id: t.paper, tab: kind === "reviews" ? "review" : tabForStage("") }));
    }
  }
  const items = targets.data?.filter((t) => !selected || t.profile === selected);
  useEffect(() => {
    if (items?.length === 1) void open(items[0]);
  }, [targets.data, s.scope]);
  return (
    <section>
      <a href="#/library" onClick={() => history.replaceState(null, "", location.pathname + location.hash)}>
        Library
      </a>
      <h1>{kind === "reviews" ? "Items waiting for your review" : "Calls paused after a CLI change"}</h1>
      {items?.length === 0 && <p>No pending targets.</p>}
      {items?.map((t, i) => (
        <p key={i}>
          <button onClick={() => void open(t)}>
            {s.profiles.find((p) => p.id === t.profile)?.name} · {t.paper && "Paper " + shortId(t.paper)} · {t.count} {kind === "reviews" ? "items" : "calls"}
          </button>
        </p>
      ))}
      {(error || targets.error) && <p role="alert">{error || targets.error?.message}</p>}
    </section>
  );
}
