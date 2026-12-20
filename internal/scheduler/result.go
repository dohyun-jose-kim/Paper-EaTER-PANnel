package scheduler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unicode/utf8"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Only the route's final answer is a candidate. Events and usage envelopes
// can exist even when the provider returned no final answer. A Markdown call
// has no schema, so its answer is always the text field of the envelope.
func payload(c Call, r cli.Result) []byte {
	name := c.Profile.CLI
	if name == cli.Codex {
		return bytes.TrimSpace(r.LastMessage)
	}
	var envelope struct {
		Structured json.RawMessage `json:"structured_output"`
		Result     string          `json:"result"`
		Response   string          `json:"response"`
	}
	if err := json.Unmarshal(r.Stdout, &envelope); err != nil {
		return bytes.TrimSpace(r.Stdout)
	}
	if !c.Markdown() && len(envelope.Structured) > 0 && string(envelope.Structured) != "null" {
		return envelope.Structured
	}
	if name == cli.Claude {
		return bytes.TrimSpace([]byte(envelope.Result))
	}
	return bytes.TrimSpace([]byte(envelope.Response))
}

func usage(name cli.Name, b []byte) json.RawMessage {
	var reported json.RawMessage
	lines := [][]byte{b}
	if name == cli.Codex {
		lines = bytes.Split(b, []byte{'\n'})
	}
	for _, line := range lines {
		var v struct {
			Usage json.RawMessage `json:"usage"`
		}
		if json.Unmarshal(line, &v) == nil && len(v.Usage) > 0 && string(v.Usage) != "null" {
			reported = v.Usage
		}
	}
	return reported
}

func (s *Scheduler) outcome(a *attempt, r cli.Result) string {
	switch {
	case a.rejected:
		return cli.OutcomeAbsent
	case len(r.Cancel) > 0 || (r.SpawnErr != "" && a.ctx.Err() != nil):
		return cli.OutcomeCancelled
	case r.SpawnErr != "":
		return cli.OutcomeSpawnFailed
	}
	p := payload(a.call, r)
	if len(p) == 0 {
		return cli.OutcomeAbsent
	}
	if (!a.call.Markdown() && !json.Valid(p)) || !s.cfg.Routes[a.call.Profile.CLI].Validate(a.call, p) {
		return cli.OutcomeInvalid
	}
	return cli.OutcomeUsable
}

func (s *Scheduler) finish(a *attempt, r cli.Result, outcome, state string) error {
	c := a.call
	claimed := a.claimed.Truncate(time.Millisecond)
	t := cli.CallTiming{
		Schema: cli.TimingSchema, RunID: a.run, CallID: c.ID,
		CLI: c.Profile.CLI, CLIVersion: c.Account.Version, Model: c.Profile.Model, Effort: c.Profile.Effort,
		TaskKind: c.TaskKind, TaskRef: c.TaskRef,
		PromptChars: utf8.RuneCountInString(c.Prompt), ImageCount: len(c.Images),
		ClaimedAt: &claimed, SpawnedAt: r.Start.Truncate(time.Millisecond),
		ExitedAt: r.Start.Add(r.Duration).Truncate(time.Millisecond), WallMS: r.Duration.Milliseconds(),
		Outcome: outcome, ExitCode: r.ExitCode, Signal: r.Signal,
		PeakRSSKB: r.PeakRSSKB, MaxProcs: r.MaxProcs, ConcurrencyAtSpawn: a.concurrency,
		UsageSource: "none", HostOS: runtime.GOOS, HostArch: runtime.GOARCH, HostCPU: "unknown",
	}
	if u := usage(c.Profile.CLI, r.Stdout); len(u) > 0 {
		t.UsageRaw = u
		t.UsageSource = "reported"
	}
	if !a.started.IsZero() {
		t.InputBytes = &a.inputBytes
	}
	// Migration 2 requires spawned_at even for an unsuccessful attempt.
	// LLM-Proposed: record the attempted start time; leases distinguish actual spawns.
	obs, err := json.Marshal(struct {
		Timing     cli.CallTiming
		Cancel     []string
		SpawnError string
	}{t, r.Cancel, r.SpawnErr})
	if err != nil {
		return err
	}
	// LLM-Proposed: keep one immutable observation beside work/ before indexing it.
	// Gate rejections have no authority to write into a changed paper directory.
	var saveErr error
	if !a.started.IsZero() {
		saveErr = s.saveObservation(a, r, obs)
	}
	if saveErr != nil {
		state = "interrupted"
	}
	ctx := context.Background()
	indexErr := s.db.Write(ctx, func(tx *sql.Tx) error {
		if s.cfg.Workspace != nil {
			if e := workspace.RecordQuota(tx, string(c.Profile.CLI), c.ID, quotaExhausted(r), outcome == cli.OutcomeUsable); e != nil {
				return e
			}
		}
		if err := sqlite.InsertTiming(ctx, tx, t); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE jobs SET state=?,observation=?,review_waiting=? WHERE call_id=?", state, string(obs), state == cli.OutcomeUsable, c.ID)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE process_leases SET state=? WHERE call_id=?", state, c.ID)
		return err
	})
	return errors.Join(saveErr, indexErr)
}

// Link the synced temporary file into its final name without replacing prior evidence.
func (s *Scheduler) saveObservation(a *attempt, r cli.Result, observation json.RawMessage) error {
	parent, err := resolve(s.storageRoot(a.call.Dir), filepath.Dir(a.call.Dir))
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(parent, ".observation-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	rec := struct {
		Observation json.RawMessage `json:"observation"`
		Payload     string          `json:"payload"`
	}{observation, string(payload(a.call, r))}
	err = json.NewEncoder(f).Encode(rec)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = os.Link(f.Name(), filepath.Join(parent, "observation.json")); err != nil {
		return fmt.Errorf("retain call observation: %w", err)
	}
	return paperfs.SyncDir(parent)
}
