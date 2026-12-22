package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestLauncherShow(t *testing.T) {
	s := lifecycleServer(t)
	post := func(body, page string, browser bool) int {
		t.Helper()
		req, _ := http.NewRequest("POST", s.Origin()+"/api/launcher/show", strings.NewReader(body))
		req.Header.Set("X-App-Token", s.Token())
		req.Header.Set("Origin", s.Origin())
		if page != "" {
			req.Header.Set("X-Page", page)
		}
		if browser {
			req.Header.Set("Sec-Fetch-Site", "same-origin")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if !s.dashboard.claim("a") {
		t.Fatal("claim")
	}
	// Without a launcher there is nothing to show.
	if got := post(`{"view":"window"}`, "a", true); got != 409 {
		t.Fatalf("no launcher: %d", got)
	}
	events, stop := clientEvents(t, s, "spine")
	defer stop()
	for deadline := time.Now().Add(5 * time.Second); s.cfg.Lifecycle.Snapshot().Spines == 0; {
		if time.Now().After(deadline) {
			t.Fatal("launcher did not connect")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, body := range []string{`{}`, `{"view":"chrome"}`, `x`} {
		if got := post(body, "a", true); got != 400 {
			t.Fatalf("%s: %d", body, got)
		}
	}
	if got := post(`{"view":"window"}`, "b", true); got != 403 {
		t.Fatalf("duplicate page: %d", got)
	}
	for _, view := range []string{"window", "panel"} {
		if got := post(`{"view":"`+view+`"}`, "a", true); got != 200 {
			t.Fatalf("%s: %d", view, got)
		}
		timeout := time.After(5 * time.Second)
		for found := false; !found; {
			select {
			case e := <-events:
				if e.typ != "show" {
					continue
				}
				var got struct{ View string }
				if err := json.Unmarshal([]byte(e.data), &got); err != nil || got.View != view {
					t.Fatalf("show event: %s %v", e.data, err)
				}
				found = true
			case <-timeout:
				t.Fatal("no show event")
			}
		}
	}
}

func TestValidViewCoversPaperStages(t *testing.T) {
	paper := "paper/" + strings.Repeat("a", 64) + "/"
	for _, tab := range []string{"plan", "run", "review", "finalize", "done"} {
		if !ValidView(paper + tab) {
			t.Fatal(tab)
		}
	}
	if ValidView(paper+"other") || ValidView("window") {
		t.Fatal("accepted an unknown view")
	}
}

// Without a Dashboard tab, navigate refuses, so the launcher opens a tab.
func TestNavigateWithoutTab(t *testing.T) {
	s := lifecycleServer(t)
	req, _ := http.NewRequest("POST", s.Origin()+"/api/dashboard/navigate", strings.NewReader(`{"view":"reviews"}`))
	req.Header.Set("X-App-Token", s.Token())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("navigate without a tab: %d", resp.StatusCode)
	}
}
