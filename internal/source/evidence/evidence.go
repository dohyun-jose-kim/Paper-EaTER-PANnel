// Package evidence retains immutable layout, text and rendered page artifacts.
package evidence

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

type Page struct {
	Number                                      int
	Directory, Version, ImageDigest, TextDigest string
	DPI                                         int
}

// LLM-Proposed: distinguish DPI in the cache key; publish the index after all assets.
func Prepare(ctx context.Context, dir string, page poppler.Page, version string, dpi int) (Page, error) {
	if dpi == 0 {
		dpi = 150
	}
	if dpi < 1 {
		return Page{}, fmt.Errorf("invalid DPI")
	}
	rel := filepath.Join("evidence", paperfs.Digest([]byte(version)), fmt.Sprintf("%d-%d", page.Number, dpi))
	dst := filepath.Join(dir, rel)
	index := filepath.Join(dst, "page.json")
	var p Page
	if b, err := os.ReadFile(index); err == nil {
		if err := json.Unmarshal(b, &p); err != nil {
			return p, err
		}
		if p.Directory != rel || p.Version != version || p.Number != page.Number || p.DPI != dpi {
			return p, fmt.Errorf("cached page identity mismatch")
		}
		return p, nil
	} else if !os.IsNotExist(err) {
		return p, err
	}
	pdf := filepath.Join(dir, "source.pdf")
	l, err := poppler.Extract(ctx, pdf, page)
	if err != nil {
		return p, err
	}
	tmp, err := os.MkdirTemp(dir, ".render-*")
	if err != nil {
		return p, err
	}
	defer os.RemoveAll(tmp)
	png, err := poppler.Render(ctx, pdf, page.Number, dpi, tmp)
	if err != nil {
		return p, err
	}
	img, err := os.ReadFile(png)
	if err != nil {
		return p, err
	}
	txt := []byte(l.Text())
	p = Page{page.Number, rel, version, paperfs.Digest(img), paperfs.Digest(txt), dpi}
	if err := paperfs.WriteRecord(filepath.Join(dst, "layout.json"), l); err != nil {
		return p, err
	}
	for name, b := range map[string][]byte{"page.png": img, "page.txt": txt} {
		if err := paperfs.WriteImmutable(filepath.Join(dst, name), b); err != nil {
			return p, err
		}
	}
	return p, paperfs.WriteRecord(index, p)
}
