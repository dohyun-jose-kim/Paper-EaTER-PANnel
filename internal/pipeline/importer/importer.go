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
	Digest string
	Pages  []poppler.Page
}

func Import(ctx context.Context, root, source string) (Paper, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return Paper{}, err
	}
	p := Paper{Digest: paperfs.Digest(data)}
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
	if err = paperfs.WriteImmutable(pdf, data); err != nil {
		return Paper{}, err
	}
	p.Pages, err = poppler.Info(ctx, pdf)
	if err != nil {
		return Paper{}, err
	}
	return p, paperfs.WriteRecord(record, p)
}
