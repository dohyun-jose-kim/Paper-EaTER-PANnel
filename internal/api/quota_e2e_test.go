package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func TestFakeQuotaAndRecovery(t *testing.T) {
	e := newProfileE2E(t, true)
	id := profileDraft(t, e)
	marker := filepath.Join(e.bin, "fakecli.quota")
	if err := os.WriteFile(marker, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	e.voted(id)
	store := e.s.cfg.Workspace
	profiles, err := store.Profiles(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var hold workspace.Usage
	for limit := time.Now().Add(10 * time.Second); ; {
		records, err := store.Usage(t.Context(), profiles[0].ID, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		hold = records[1]
		if hold.Hold != "" && len(hold.Pending) == 2 {
			break
		}
		if time.Now().After(limit) {
			t.Fatal(hold, e.sched.Snapshot())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if hold.Counted != 1 || hold.Possible != 0 {
		t.Fatal(hold)
	}
	if err = os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{"cli": "claude", "generation": hold.Hold, "call": hold.Pending[0]})
	if err != nil {
		t.Fatal(err)
	}
	status := js[int](e, `(async()=>{const headers={"X-App-Token":sessionStorage.getItem("token"),"X-Page":window.__pageId};const p=await (await fetch("/api/profiles",{headers})).json();return (await fetch("/api/quota/attempt",{method:"POST",headers:{...headers,"Content-Type":"application/json","X-Profile-Scope":p.scope},body:JSON.stringify(`+string(payload)+`)})).status})()`)
	if status != 200 {
		t.Fatal(status)
	}
	e.settled(3)
	records, err := store.Usage(t.Context(), profiles[0].ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	after := records[1]
	if after.Counted != 3 || after.Hold != "" || after.Possible != 0 || len(after.Pending) != 0 {
		t.Fatal(after)
	}
}
