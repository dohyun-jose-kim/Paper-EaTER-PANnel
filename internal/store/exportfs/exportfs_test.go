package exportfs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
)

func seedRevision(t *testing.T, entryDir string, md []byte, imgBytes []byte) resultfs.Provenance {
	t.Helper()
	staging := resultfs.Staging(entryDir, "seed")
	figs := filepath.Join(staging, resultfs.Figures)
	if err := os.MkdirAll(figs, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, resultfs.Markdown), md, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(figs, "fig-1.png"), imgBytes, 0600); err != nil {
		t.Fatal(err)
	}
	// An unlisted file must not be copied into the export.
	if err := os.WriteFile(filepath.Join(figs, "unlisted.png"), []byte("extra"), 0600); err != nil {
		t.Fatal(err)
	}
	prov, err := resultfs.Publish(entryDir, staging, nil, resultfs.Provenance{
		Entry:    strings.Repeat("a", 64),
		Source:   strings.Repeat("b", 64),
		Run:      "run-1",
		Call:     "call-1",
		Markdown: paperfs.Digest(md),
		Route:    resultfs.Route{CLI: "claude", Model: "example-model", Effort: "medium", PromptVersion: "p011", PromptDigest: "digest-1"},
		Approval: resultfs.Approval{PreviewID: "preview-1", Digest: "approval-1"},
		Warnings: []string{"sample warning"},
		Created:  time.Now().UTC(),
		Images: []result.Image{
			{ID: "fig-1", Page: 1, File: "figures/fig-1.png", Width: 10, Height: 10},
			{ID: "fig-2", Page: 2, Failure: "crop failed"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := resultfs.WritePointer(entryDir, prov.Revision); err != nil {
		t.Fatal(err)
	}
	return prov
}

func TestExportPackageAndNoOverwrite(t *testing.T) {
	root := t.TempDir()
	entryDir := filepath.Join(root, "entry")
	exportsDir := Dir(root)
	md := []byte("# Lumina: a toy model\n")
	img := []byte("\x89PNG\r\n\x1a\nfake")
	rev := seedRevision(t, entryDir, md, img)
	name := "2025__Tiny-Journal__Lumina__Lumina[colon]-a-toy-model__optics"

	prov, err := Export(Request{
		ExportsDir:       exportsDir,
		EntryDir:         entryDir,
		Name:             name,
		NameRevision:     "namerev-1",
		ExpectedRevision: rev.Revision,
	})
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(exportsDir, name)
	gotMD, err := os.ReadFile(filepath.Join(target, name+".md"))
	if err != nil || !bytes.Equal(gotMD, md) {
		t.Fatalf("markdown: %v", err)
	}
	gotImg, err := os.ReadFile(filepath.Join(target, "figures", "fig-1.png"))
	if err != nil || !bytes.Equal(gotImg, img) {
		t.Fatalf("image: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(target, "figures", "unlisted.png")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unlisted image copied: %v", err)
	}
	stored, err := ReadProvenance(exportsDir, name)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Schema != 1 || stored.Entry != rev.Entry || stored.Source != rev.Source || stored.Revision != "0001" ||
		stored.Markdown != rev.Markdown || stored.Name != name || stored.NameRevision != "namerev-1" ||
		stored.Run != "run-1" || stored.Call != "call-1" || stored.Approval != rev.Approval || stored.Approval.PreviewID == "" || stored.Route.PromptDigest != "digest-1" ||
		stored.Route.CLI != "claude" || stored.Route.PromptVersion != "p011" || len(stored.Images) != 2 ||
		len(stored.Warnings) != 1 || prov.ExportedAt.Location() != time.UTC {
		t.Fatalf("provenance: %+v", stored)
	}
	for _, mode := range [][2]string{
		{target, "drwx------"},
		{filepath.Join(target, "figures"), "drwx------"},
		{filepath.Join(target, name+".md"), "-rw-------"},
		{filepath.Join(target, "provenance.json"), "-rw-------"},
	} {
		if info, err := os.Stat(mode[0]); err != nil || info.Mode().String() != mode[1] {
			t.Fatalf("%s: %v %v", mode[0], info, err)
		}
	}

	// Refuses to overwrite an existing export and leaves no staging folder.
	if _, err := Export(Request{ExportsDir: exportsDir, EntryDir: entryDir, Name: name, NameRevision: "namerev-1"}); !errors.Is(err, ErrExists) {
		t.Fatalf("overwrite: got %v, want ErrExists", err)
	}
	assertNoStaging(t, exportsDir)
}

func TestExportErrorLeavesNoStaging(t *testing.T) {
	root := t.TempDir()
	entryDir := filepath.Join(root, "entry")
	exportsDir := Dir(root)
	seedRevision(t, entryDir, []byte("# Toy\n"), []byte("img"))
	// Remove fig-1.png so copying images fails after staging is created.
	if err := os.Remove(filepath.Join(resultfs.Dir(entryDir), "0001", "figures", "fig-1.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(Request{
		ExportsDir:   exportsDir,
		EntryDir:     entryDir,
		Name:         "2025__J__S__Toy__o",
		NameRevision: "r1",
	}); err == nil {
		t.Fatal("expected error for missing image")
	}
	assertNoStaging(t, exportsDir)

	// Tampered paper.md is refused through resultfs.Current.
	if err := os.WriteFile(filepath.Join(resultfs.Dir(entryDir), "0001", "paper.md"), []byte("# Changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(Request{
		ExportsDir:   exportsDir,
		EntryDir:     entryDir,
		Name:         "2025__J__S__Toy__o",
		NameRevision: "r1",
	}); err == nil || !strings.Contains(err.Error(), "paper.md changed") {
		t.Fatalf("tampered markdown: got %v", err)
	}
	assertNoStaging(t, exportsDir)
}

func TestExportRefusesSymlinkAtExports(t *testing.T) {
	root := t.TempDir()
	entryDir := filepath.Join(root, "entry")
	seedRevision(t, entryDir, []byte("# Toy\n"), []byte("img"))
	realDir := filepath.Join(root, "real-exports")
	if err := os.MkdirAll(realDir, 0700); err != nil {
		t.Fatal(err)
	}
	exportsDir := Dir(root)
	if err := os.Symlink(realDir, exportsDir); err != nil {
		t.Fatal(err)
	}
	if _, err := Export(Request{
		ExportsDir:   exportsDir,
		EntryDir:     entryDir,
		Name:         "2025__J__S__Toy__o",
		NameRevision: "r1",
	}); !errors.Is(err, ErrExportsSymlink) {
		t.Fatalf("symlink exports: got %v, want ErrExportsSymlink", err)
	}
	if _, err := Plan(exportsDir, strings.Repeat("a", 64), "0001", paperfs.Digest([]byte("# Toy\n")), "2025__J__S__Toy__o"); !errors.Is(err, ErrExportsSymlink) {
		t.Fatalf("plan symlink exports: got %v, want ErrExportsSymlink", err)
	}
}

func assertNoStaging(t *testing.T, exportsDir string) {
	t.Helper()
	ds, err := os.ReadDir(exportsDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if strings.HasPrefix(d.Name(), ".staging-") {
			t.Fatalf("leftover staging folder %s", d.Name())
		}
	}
}
