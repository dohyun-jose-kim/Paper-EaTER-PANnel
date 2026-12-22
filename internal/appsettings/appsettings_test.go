package appsettings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultsWhenAbsent(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "settings.json"))
	if s.Problem() != nil || s.Get() != Defaults() {
		t.Fatalf("got %+v, %v", s.Get(), s.Problem())
	}
}

func TestSaveKeepsUnknownFieldsAndReloads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"schema":1,"concurrency":2,"future":{"a":1}}`), 0600)
	s := Open(path)
	if got := s.Get(); got.Concurrency != 2 || got.TrashRetentionDays != DefaultTrashRetentionDays {
		t.Fatalf("got %+v", got)
	}
	if err := s.Set(Values{Concurrency: 3, TrashRetentionDays: 7}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"future"`) {
		t.Fatalf("unknown field lost: %s", b)
	}
	if got := Open(path).Get(); got != (Values{3, 7}) {
		t.Fatalf("reload: %+v", got)
	}
}

func TestRangeIsChecked(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "settings.json"))
	for _, n := range []int{0, -1, MaxConcurrency + 1} {
		if err := s.Set(Values{Concurrency: n, TrashRetentionDays: 30}); !errors.Is(err, ErrInvalid) {
			t.Errorf("concurrency %d: %v", n, err)
		}
	}
	for _, n := range []int{-1, 0, 366, 3650} {
		if err := s.Set(Values{Concurrency: 1, TrashRetentionDays: n}); !errors.Is(err, ErrInvalid) {
			t.Errorf("trash days %d: %v", n, err)
		}
	}
	for _, n := range []int{1, 365} {
		if err := s.Set(Values{Concurrency: 1, TrashRetentionDays: n}); err != nil {
			t.Errorf("trash days %d: %v", n, err)
		}
	}
}

func TestEarlierTrashPeriodsLoad(t *testing.T) {
	for stored, want := range map[string]int{"0": 30, "366": 366, "3650": 3650} {
		path := filepath.Join(t.TempDir(), "settings.json")
		os.WriteFile(path, []byte(`{"schema":1,"concurrency":2,"trashRetentionDays":`+stored+`}`), 0600)
		s := Open(path)
		if s.Problem() != nil || s.Get() != (Values{2, want}) {
			t.Fatalf("%s: %+v %v", stored, s.Get(), s.Problem())
		}
		// Changing the other field keeps the period.
		if _, err := s.Update(func(v *Values) { v.Concurrency = 3 }); err != nil {
			t.Fatalf("%s: %v", stored, err)
		}
		if got := Open(path).Get(); got != (Values{3, want}) {
			t.Fatalf("%s reload: %+v", stored, got)
		}
		// A new period must be inside the bounds.
		if err := s.Set(Values{3, 1000}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("%s set: %v", stored, err)
		}
		// Set writes every field: writing the earlier value again is a new value.
		if want > MaxTrashRetentionDays {
			if err := s.Set(Values{3, want}); !errors.Is(err, ErrInvalid) {
				t.Fatalf("%s set same: %v", stored, err)
			}
		}
	}
	for _, stored := range []string{"-1", "3651"} {
		path := filepath.Join(t.TempDir(), "settings.json")
		os.WriteFile(path, []byte(`{"trashRetentionDays":`+stored+`}`), 0600)
		if s := Open(path); s.Problem() == nil || s.Get() != Defaults() {
			t.Fatalf("%s: %+v %v", stored, s.Get(), s.Problem())
		}
	}
}

func TestBrokenFileIsReportedAndKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	const broken = `{"concurrency": "many"`
	os.WriteFile(path, []byte(broken), 0600)
	s := Open(path)
	if s.Problem() == nil || s.Get() != Defaults() {
		t.Fatalf("problem %v values %+v", s.Problem(), s.Get())
	}
	if err := s.Set(Defaults()); !errors.Is(err, ErrBroken) {
		t.Fatalf("set: %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != broken {
		t.Fatalf("file changed: %s", b)
	}
}
