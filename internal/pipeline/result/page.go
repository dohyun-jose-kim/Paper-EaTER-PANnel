// Package result validates final answers against their output contract before admitting them.
package result

import (
	"encoding/json"
	strict "encoding/json/v2"
	"fmt"
	"strconv"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

// LLM-Proposed: page and reading order are 1-based. EV-02 supplies no bbox.
type Candidate struct {
	ID, CallID, Kind, Text string
	Page, Order            int
	BBox                   *poppler.Box `json:"bbox,omitempty"`
}
type element struct {
	Kind string  `json:"type"`
	Text *string `json:"text"`
}
type page struct {
	Elements []element `json:"elements"`
}

func candidates(id string, n int, p page) ([]Candidate, error) {
	if p.Elements == nil {
		return nil, fmt.Errorf("elements must be an array")
	}
	out := make([]Candidate, 0, len(p.Elements))
	for i, e := range p.Elements {
		switch e.Kind {
		case "heading", "paragraph", "equation", "caption", "table", "figure", "footnote", "header_footer", "reference", "other":
		default:
			return nil, fmt.Errorf("invalid element type %q", e.Kind)
		}
		if e.Text == nil {
			return nil, fmt.Errorf("missing text")
		}
		out = append(out, Candidate{ID: fmt.Sprintf("%s:p%d:e%d", id, n, i+1), CallID: id, Kind: e.Kind, Text: *e.Text, Page: n, Order: i + 1})
	}
	return out, nil
}
func Parse(c scheduler.Call, b []byte) (map[int][]Candidate, error) {
	if c.TaskKind == "whole-paper" {
		return whole(c, b)
	}
	if c.TaskKind != "page" {
		return nil, fmt.Errorf("unsupported call kind")
	}
	var p page
	if err := strict.Unmarshal(b, &p, strict.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(c.TaskRef)
	if err != nil || n < 1 {
		return nil, fmt.Errorf("invalid page reference")
	}
	items, err := candidates(c.ID, n, p)
	if err != nil {
		return nil, err
	}
	return map[int][]Candidate{n: items}, nil
}

// Validate reports whether the final answer b follows the call's output contract.
func Validate(c scheduler.Call, b json.RawMessage) bool {
	if c.Markdown() {
		return Markdown(string(b)) == nil
	}
	_, err := Parse(c, b)
	return err == nil
}
