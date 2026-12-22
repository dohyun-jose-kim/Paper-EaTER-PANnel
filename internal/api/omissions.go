package api

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/completeness"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

// omissionCache keeps the warnings per source and Markdown digest. Both are
// immutable, so an entry never becomes stale.
type omissionCache struct {
	mu    sync.Mutex
	found map[string][]string
}

// warnOmissions adds the possible omissions to every usable document of runs.
func (s *Server) warnOmissions(source string, runs []pipeline.Run) {
	for i := range runs {
		for j := range runs[i].Documents {
			if d := &runs[i].Documents[j]; d.Text != "" {
				d.Warnings = s.omissions(source, d)
			}
		}
	}
}

func (s *Server) omissions(source string, d *pipeline.Document) []string {
	c := &s.omitted
	c.mu.Lock()
	defer c.mu.Unlock()
	key := source + ":" + d.Digest
	if w, ok := c.found[key]; ok {
		return w
	}
	var pages []poppler.Layout
	for _, ref := range d.Evidence {
		var l poppler.Layout
		b, err := os.ReadFile(filepath.Join(s.cfg.Root, source, ref.EvidenceDir, "layout.json"))
		if err == nil {
			err = json.Unmarshal(b, &l)
		}
		if err != nil {
			log.Printf("check for omitted text: %v", err)
			return []string{"The check for omitted text could not run. Compare the result with the PDF yourself."}
		}
		pages = append(pages, l)
	}
	w := completeness.Check(pages, d.Text).Warnings()
	if c.found == nil {
		c.found = map[string][]string{}
	}
	c.found[key] = w
	return w
}
