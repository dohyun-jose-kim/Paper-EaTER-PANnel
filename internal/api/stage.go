package api

import (
	"context"
	"errors"
	"os"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
)

// fillStage sets the lifecycle summary of a paper from data that detail has
// already loaded. It calls inspect only when an approval has no recorded Apply.
// The caller holds the paper lock. LLM-Proposed.
func (s *Server) fillStage(ctx context.Context, rec *PaperRecord, snap ReviewSnapshot, h history, entry string) error {
	if ptr, _, err := resultfs.ReadPointer(entry); err == nil {
		rec.Current = &CurrentInfo{Revision: ptr.Revision}
		if prov, _, err := resultfs.ReadProvenance(entry, ptr.Revision); err == nil {
			rec.Current.Run = prov.Run
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		// An unreadable pointer does not hide the stage.
		rec.Current = nil
	}
	rec.Stage, rec.Status = "import", "waiting"
	run := rec.LatestRun
	if run == nil {
		return nil
	}
	switch run.State {
	case "draft":
		rec.Stage, rec.Status = "plan", "waiting"
		return nil
	case "queued", "dispatching", "running":
		rec.Stage, rec.Status = "run", "running"
		return nil
	case "paused", "change_paused", "hard_limit", "provider_quota":
		rec.Stage, rec.Status = "run", "waiting"
		return nil
	case "finished":
	default: // interrupted, failed and any unknown state (LLM-Proposed: an unknown state shows as an error)
		rec.Stage, rec.Status = "run", "error"
		return nil
	}
	var doc *pipeline.Document
	for _, r := range snap.Runs {
		if r.RunID == run.RunID && len(r.Documents) > 0 {
			doc = &r.Documents[0]
		}
	}
	rec.Stage, rec.Status = "review", "waiting"
	if doc == nil {
		// A JSON-format (voted) run has no Markdown result. A Yes decision ends it.
		// LLM-Proposed: decisions carry no run, so any accepted JSON-format decision counts.
		for _, d := range h.accepted {
			if d.PreviewContent != nil && d.Document == nil {
				rec.Confirmed = true
			}
		}
		if rec.Confirmed {
			rec.Stage, rec.Status = "done", "done"
		}
		return nil
	}
	switch doc.Status {
	case vote.StatusUsable:
	case vote.StatusRunning:
		rec.Stage, rec.Status = "run", "running"
		return nil
	default:
		rec.Stage, rec.Status = "run", "error"
		return nil
	}
	if !h.approved(*doc) {
		return nil
	}
	rec.Confirmed = true
	// Like inspect, look only at the newest accepted Markdown approval.
	for i := len(h.accepted) - 1; i >= 0; i-- {
		if d := h.accepted[i]; d.PreviewContent != nil && d.Document != nil {
			if _, ok := h.applications[d.PreviewID]; ok {
				rec.Stage, rec.Status = "done", "done"
				return nil
			}
			break
		}
	}
	pl, err := s.inspect(ctx, rec.Digest, h)
	if err != nil {
		return err
	}
	if pl == nil {
		rec.Stage, rec.Status = "done", "done"
		return nil
	}
	rec.Stage, rec.Status = "finalize", "waiting"
	if pl.blocked != "" || pl.errText != "" {
		rec.Status = "error"
	}
	rec.Finalize = &FinalizeInfo{PreviewID: pl.approval.PreviewID, Remaining: pl.remaining, Blocked: pl.blocked, Error: pl.errText}
	return nil
}
