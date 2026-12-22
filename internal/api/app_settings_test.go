package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/appsettings"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

func settingsServer(t *testing.T, file string) (*Server, *scheduler.Scheduler) {
	t.Helper()
	root := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sched, err := scheduler.Open(db, scheduler.Config{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	s, err := Start(Config{Root: root, Loop: &Loop{Scheduler: sched, TempDir: t.TempDir()}, Settings: appsettings.Open(file)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, sched
}

func postSettings(t *testing.T, s *Server, n int) (int, AppSettings) {
	t.Helper()
	return postFields(t, s, map[string]int{"concurrency": n})
}

func postFields(t *testing.T, s *Server, fields map[string]int) (int, AppSettings) {
	t.Helper()
	body, _ := json.Marshal(fields)
	req, _ := http.NewRequest("POST", s.Origin()+"/api/app-settings", bytes.NewReader(body))
	req.Header.Set("X-App-Token", s.Token())
	req.Header.Set("Origin", s.Origin())
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out AppSettings
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestConcurrencySettingAppliesWithoutRestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	s, sched := settingsServer(t, file)
	if sched.Concurrency() != 1 {
		t.Fatal("default is not 1")
	}
	if code, got := postSettings(t, s, 3); code != 200 || got.Concurrency != 3 || sched.Concurrency() != 3 {
		t.Fatalf("%d %+v %d", code, got, sched.Concurrency())
	}
	if b, _ := os.ReadFile(file); !bytes.Contains(b, []byte(`"concurrency": 3`)) {
		t.Fatalf("not saved: %s", b)
	}
	for _, n := range []int{0, appsettings.MaxConcurrency + 1} {
		if code, _ := postSettings(t, s, n); code != 400 || sched.Concurrency() != 3 {
			t.Fatalf("%d: %d", n, code)
		}
	}
}

func TestTrashPeriodAndOneFieldPost(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	s, sched := settingsServer(t, file)
	if code, _ := postSettings(t, s, 3); code != 200 {
		t.Fatal(code)
	}
	for _, n := range []int{1, 365} {
		code, got := postFields(t, s, map[string]int{"trashRetentionDays": n})
		if code != 200 || got.TrashRetentionDays != n || got.Concurrency != 3 || sched.Concurrency() != 3 ||
			got.MaxTrashRetentionDays != appsettings.MaxTrashRetentionDays {
			t.Fatalf("%d: %d %+v", n, code, got)
		}
	}
	for _, n := range []int{-1, 0, 366} {
		if code, _ := postFields(t, s, map[string]int{"trashRetentionDays": n}); code != 400 {
			t.Fatalf("%d: %d", n, code)
		}
	}
	if code, got := postSettings(t, s, 2); code != 200 || got.TrashRetentionDays != 365 {
		t.Fatalf("%d %+v", code, got)
	}
	if got := appsettings.Open(file).Get(); got != (appsettings.Values{Concurrency: 2, TrashRetentionDays: 365}) {
		t.Fatalf("saved: %+v", got)
	}
}

func TestEarlierTrashPeriodIsKeptButNotWritten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(file, []byte(`{"concurrency":2,"trashRetentionDays":1000}`), 0600)
	s, _ := settingsServer(t, file)
	if code, got := postSettings(t, s, 3); code != 200 || got.TrashRetentionDays != 1000 {
		t.Fatalf("other field: %d %+v", code, got)
	}
	if code, _ := postFields(t, s, map[string]int{"trashRetentionDays": 1000}); code != 400 {
		t.Fatalf("explicit earlier value: %d", code)
	}
}

func TestBrokenSettingsFileIsReportedAndKept(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(file, []byte("{broken"), 0600)
	s, sched := settingsServer(t, file)
	if code, _ := postSettings(t, s, 2); code != 400 || sched.Concurrency() != 1 {
		t.Fatal(code)
	}
	if b, _ := os.ReadFile(file); string(b) != "{broken" {
		t.Fatalf("overwritten: %s", b)
	}
	res := do(t, s, "GET", "/api/app-settings", map[string]string{"X-App-Token": s.Token()})
	var got AppSettings
	json.NewDecoder(res.Body).Decode(&got)
	if got.Problem == "" {
		t.Fatal("problem not reported")
	}
}
