// Package importer owns the digest-addressed paper workspace (LLM-Proposed).
package importer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

type Paper struct {
	Filename string `json:",omitempty"`
	Digest   string
	Pages    []poppler.Page
}

func Import(ctx context.Context, root, source string) (Paper, error) {
	return importFile(ctx, root, root, source, filepath.Base(source))
}

// ImportUpload stages validation beside the received upload, outside the served papers.
func ImportUpload(ctx context.Context, root, source, filename string) (Paper, error) {
	return importFile(ctx, root, filepath.Dir(source), source, filename)
}
func importFile(ctx context.Context, root, stageRoot, source, filename string) (Paper, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return Paper{}, err
	}
	p := Paper{Filename: filename, Digest: paperfs.Digest(data)}
	dir := filepath.Join(root, p.Digest)
	pdf := filepath.Join(dir, "source.pdf")
	record := filepath.Join(dir, "paper.json")
	b, err := os.ReadFile(record)
	if err == nil {
		var existing Paper
		if err = json.Unmarshal(b, &existing); err != nil {
			return Paper{}, err
		}
		fp, err := paperfs.FingerprintFile(pdf)
		if err != nil {
			return Paper{}, err
		}
		if existing.Digest != p.Digest || fp.SHA256 != p.Digest || len(existing.Pages) == 0 {
			return Paper{}, fmt.Errorf("imported source identity mismatch")
		}
		return existing, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Paper{}, err
	}
	stage, err := os.MkdirTemp(stageRoot, ".import-*")
	if err != nil {
		return Paper{}, err
	}
	defer os.RemoveAll(stage)
	staged := filepath.Join(stage, "source.pdf")
	if err = paperfs.WriteImmutable(staged, data); err != nil {
		return Paper{}, err
	}
	p.Pages, err = poppler.Info(ctx, staged)
	if err != nil {
		return Paper{}, err
	}
	if len(p.Pages) == 0 {
		return Paper{}, fmt.Errorf("empty PDF")
	}
	if err = paperfs.WriteRecord(filepath.Join(stage, "paper.json"), p); err != nil {
		return Paper{}, err
	}
	if err = os.Rename(stage, dir); err != nil {
		if _, e := os.Stat(record); e == nil {
			return importFile(ctx, root, stageRoot, source, filename)
		}
		return Paper{}, err
	}
	return p, paperfs.SyncDir(root)
}
