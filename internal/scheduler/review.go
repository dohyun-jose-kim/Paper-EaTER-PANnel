package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

// RunResults reads the approved plan and observed results at one operational
// watermark. LLM-Proposed: derive review records on read from immutable evidence.
type RunResults struct {
	Plan       Plan
	PlanDigest string
	Calls      []CallResult
}
type CallResult struct {
	State, Outcome, Payload string
	Timing                  *cli.CallTiming
}

// BenchmarkResults reads approved PDF runs across the workspace.
func (s *Scheduler) BenchmarkResults(ctx context.Context) ([]RunResults, error) {
	return s.readResults(ctx, "")
}

func (s *Scheduler) Results(ctx context.Context, paper string) ([]RunResults, error) {
	return s.readResults(ctx, paper)
}

func (s *Scheduler) readResults(ctx context.Context, paper string) ([]RunResults, error) {
	// One query gives every job state the same SQLite snapshot. Release the
	// reader before loading potentially large immutable plans and payloads.
	dir, source := paper, paper
	if paper != "" && s.cfg.Workspace != nil {
		entry, e := s.cfg.Workspace.Entry(ctx, paper)
		if e != nil {
			return nil, e
		}
		dir, source = entry.Directory(), entry.Source
	}
	where, args := "", []any(nil)
	if paper != "" {
		where, args = "WHERE p.plan_path>=? AND p.plan_path<?", []any{dir + "/", dir + "0"} // "0" follows "/"
	}
	rows, err := s.db.Reader().QueryContext(ctx, `SELECT p.plan_path,p.approval_path,p.plan_digest,p.approval_digest,
 j.call_id,j.state,j.observation,t.wall_ms,coalesce(t.usage_source,'none'),coalesce(t.usage_raw,'') FROM approved_plans p JOIN jobs j ON j.run_id=p.run_id
 LEFT JOIN call_timings t ON t.call_id=j.call_id AND t.run_id=p.run_id
 `+where+` ORDER BY p.rowid,j.rowid`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var recs []records
	type jobState struct {
		state, indexed, usage, source string
		wall                          *int64
	}
	jobs := map[string]jobState{}
	for rows.Next() {
		var r records
		var id string
		var j jobState
		if err := rows.Scan(&r.planPath, &r.approvalPath, &r.planDigest, &r.approvalDigest, &id, &j.state, &j.indexed, &j.wall, &j.source, &j.usage); err != nil {
			return nil, err
		}
		if len(recs) == 0 || r != recs[len(recs)-1] {
			recs = append(recs, r)
		}
		jobs[id] = j
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(recs) == 0 && paper != "" {
		var imported struct{ Digest string }
		if _, err := readRecord(s.cfg.Root, filepath.Join(source, "paper.json"), &imported); err != nil {
			return nil, err
		}
		if imported.Digest != source {
			return nil, os.ErrNotExist
		}
	}
	var runs []RunResults
	for _, r := range recs {
		p, r, err := s.read(r)
		if err != nil {
			return nil, err
		}
		if paper == "" && p.PaperDigest == "" {
			continue
		}
		if (paper != "" && p.PaperDigest != source) || p.PageCount <= 0 {
			return nil, fmt.Errorf("invalid approved paper identity")
		}
		run := RunResults{Plan: p, PlanDigest: r.planDigest}
		for _, c := range p.Calls {
			j, ok := jobs[c.ID]
			if !ok {
				return nil, fmt.Errorf("missing planned job %s", c.ID)
			}
			cr := CallResult{State: j.state}
			indexed := j.indexed
			if strings.HasPrefix(indexed, "{") {
				var obs struct{ Timing cli.CallTiming }
				if err := json.Unmarshal([]byte(indexed), &obs); err != nil {
					return nil, err
				}
				cr.Outcome = obs.Timing.Outcome
			}
			if j.wall != nil {
				cr.Timing = &cli.CallTiming{CallID: c.ID, RunID: p.RunID, CLI: c.Profile.CLI, Model: c.Profile.Model, TaskKind: c.TaskKind, Outcome: cr.Outcome, WallMS: *j.wall, UsageRaw: json.RawMessage(j.usage), UsageSource: j.source}
			}
			// An invalid Markdown answer is read too, to name its first problem.
			if (cr.Outcome == cli.OutcomeUsable || cr.Outcome == cli.OutcomeInvalid && c.Markdown()) && cr.State != "interrupted" {
				var saved struct {
					Observation struct{ Timing cli.CallTiming }
					Payload     string
				}
				_, err := readRecord(s.storageRoot(c.Dir), filepath.Join(filepath.Dir(c.Dir), "observation.json"), &saved)
				if err != nil {
					return nil, err
				}
				if saved.Observation.Timing.CallID != c.ID || saved.Observation.Timing.RunID != p.RunID || saved.Observation.Timing.Outcome != cr.Outcome {
					return nil, fmt.Errorf("observation identity mismatch")
				}
				cr.Payload = saved.Payload
			}
			run.Calls = append(run.Calls, cr)
		}
		runs = append(runs, run)
	}
	return runs, nil
}
