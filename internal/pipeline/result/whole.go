package result

import (
	strict "encoding/json/v2"
	"fmt"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

// LLM-Proposed: validate the complete outline and all supplied page numbers
// before admitting any elements. Unreported pages have no candidate.
func whole(c scheduler.Call, b []byte) (map[int][]Candidate, error) {
	var v struct {
		Pages *[]struct {
			Number   int       `json:"page"`
			Elements []element `json:"elements"`
		} `json:"pages"`
		Title       *string    `json:"title"`
		Sections    *[]*string `json:"sections"`
		FigureCount *int       `json:"figure_count"`
		TableCount  *int       `json:"table_count"`
		Equations   *int       `json:"numbered_equation_count"`
		PageCount   *int       `json:"page_count"`
	}
	if err := strict.Unmarshal(b, &v, strict.RejectUnknownMembers(true)); err != nil {
		return nil, err
	}
	if v.Pages == nil || v.Title == nil || v.Sections == nil || v.FigureCount == nil || v.TableCount == nil || v.Equations == nil || v.PageCount == nil {
		return nil, fmt.Errorf("incomplete outline")
	}
	for _, s := range *v.Sections {
		if s == nil {
			return nil, fmt.Errorf("invalid section")
		}
	}
	allowed := map[int]bool{}
	for _, ref := range c.Evidence {
		allowed[ref.Page] = true
	}
	out := map[int][]Candidate{}
	for _, pg := range *v.Pages {
		if !allowed[pg.Number] {
			return nil, fmt.Errorf("page outside approved scope")
		}
		if _, ok := out[pg.Number]; ok {
			return nil, fmt.Errorf("duplicate page")
		}
		candidates, err := candidates(c.ID, pg.Number, page{pg.Elements})
		if err != nil {
			return nil, err
		}
		out[pg.Number] = candidates
	}
	return out, nil
}
