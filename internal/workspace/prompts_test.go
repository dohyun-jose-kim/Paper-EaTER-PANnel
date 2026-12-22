package workspace

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
)

func TestNamedPrompts(t *testing.T) {
	ctx := context.Background()
	s, _ := namesTestStore(t)
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		_, e := tx.ExecContext(ctx, "INSERT INTO user_profiles VALUES('q','Q','{}')")
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.SavePrompt(ctx, "p", "  Brief  ", "add", "Be brief.", "p011")
	if err != nil || a.Name != "Brief" || a.Digest == "" || a.Hidden {
		t.Fatalf("save: %+v %v", a, err)
	}
	if _, err := s.SavePrompt(ctx, "p", "brief", "add", "x", "p011"); !errors.Is(err, ErrPromptExists) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := s.SavePrompt(ctx, "p", " ", "add", "x", "p011"); !errors.Is(err, ErrPromptName) {
		t.Errorf("empty name: %v", err)
	}
	if _, err := s.SavePrompt(ctx, "q", "Brief", "replace", "y", "p011"); err != nil {
		t.Errorf("other profile: %v", err)
	}
	b, err := s.SavePrompt(ctx, "p", "Other", "replace", "z", "p011")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenamePrompt(ctx, "p", b.ID, "BRIEF"); !errors.Is(err, ErrPromptExists) {
		t.Errorf("rename duplicate: %v", err)
	}
	r, err := s.RenamePrompt(ctx, "p", b.ID, "Longer")
	if err != nil || r.Name != "Longer" || r.Text != "z" || r.Mode != "replace" {
		t.Fatalf("rename: %+v %v", r, err)
	}
	if _, err := s.RenamePrompt(ctx, "q", b.ID, "Foreign"); !errors.Is(err, ErrNoPrompt) {
		t.Errorf("foreign rename: %v", err)
	}
	if h, err := s.HidePrompt(ctx, "p", a.ID, true); err != nil || !h.Hidden {
		t.Fatalf("hide: %+v %v", h, err)
	}
	if l, _ := s.Prompts(ctx, "p", false); len(l) != 1 || l[0].ID != b.ID {
		t.Errorf("visible list: %+v", l)
	}
	if l, _ := s.Prompts(ctx, "p", true); len(l) != 2 {
		t.Errorf("full list: %+v", l)
	}
	if _, err := s.SavePrompt(ctx, "p", "Été", "add", "x", "p011"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SavePrompt(ctx, "p", "été", "add", "x", "p011"); !errors.Is(err, ErrPromptExists) {
		t.Fatalf("non-ASCII case duplicate: %v", err)
	}
	if _, err := s.SavePrompt(ctx, "p", "Big", "add", strings.Repeat("x", 64<<10+1), "p011"); err == nil {
		t.Fatal("oversized text accepted")
	}
	if _, err := s.SavePrompt(ctx, "p", "Brief", "add", "x", "p011"); !errors.Is(err, ErrPromptExists) {
		t.Errorf("hidden name still taken: %v", err)
	}
	if _, err := s.Prompt(ctx, "q", a.ID); !errors.Is(err, ErrNoPrompt) {
		t.Errorf("foreign get: %v", err)
	}
}
