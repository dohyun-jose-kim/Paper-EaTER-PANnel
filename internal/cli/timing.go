package cli

import (
	"encoding/json"
	"fmt"
	"time"
)

// TimingSchema identifies the wall-time record format (LLM-Proposed).
const TimingSchema = "call-timing/v1"

// Outcome classes for a call, aligned with the vote package statuses plus
// cancellation and spawn failure.
const (
	OutcomeUsable      = "usable"
	OutcomeInvalid     = "invalid"   // output present but not schema-valid or empty structured result
	OutcomeAbsent      = "absent"    // no output (including rejection before a model call)
	OutcomeCancelled   = "cancelled" // stopped by the cancel escalation
	OutcomeSpawnFailed = "spawn_failed"
)

// CallTiming is one wall-time record. Times are UTC with millisecond
// precision; durations are integer milliseconds from the monotonic clock.
// Optional fields are null when the value was not observed.
type CallTiming struct {
	Schema     string `json:"schema"`
	CallID     string `json:"call_id"`
	RunID      string `json:"run_id"`
	CLI        Name   `json:"cli"`
	CLIVersion string `json:"cli_version"`
	Model      string `json:"model"`
	Effort     string `json:"effort,omitempty"`

	TaskKind    string `json:"task_kind"` // page | paper | probe
	TaskRef     string `json:"task_ref"`  // for example 2612.17307v1-p2
	PromptChars int    `json:"prompt_chars"`
	ImageCount  int    `json:"image_count"`
	InputBytes  *int64 `json:"input_bytes"`

	ClaimedAt *time.Time `json:"claimed_at"`
	SpawnedAt time.Time  `json:"spawned_at"`
	ExitedAt  time.Time  `json:"exited_at"`
	WallMS    int64      `json:"wall_ms"` // spawn to exit

	Outcome  string `json:"outcome"`
	ExitCode int    `json:"exit_code"`
	Signal   string `json:"signal,omitempty"`

	PeakRSSKB          int64 `json:"peak_rss_kb"`
	MaxProcs           int   `json:"max_procs"`
	ConcurrencyAtSpawn int   `json:"concurrency_at_spawn"`

	UsageSource string          `json:"usage_source"` // reported | none
	UsageRaw    json.RawMessage `json:"usage_raw,omitempty"`

	HostOS      string  `json:"host_os"`
	HostArch    string  `json:"host_arch"`
	HostCPU     string  `json:"host_cpu"`
	PowerSource *string `json:"power_source"` // AC | battery; null if not captured
}

// Validate checks the invariants of a record.
func (t CallTiming) Validate() error {
	switch {
	case t.Schema != TimingSchema:
		return fmt.Errorf("timing %s: schema %q", t.CallID, t.Schema)
	case t.CallID == "" || t.CLI == "" || t.Model == "":
		return fmt.Errorf("timing %s: missing identity fields", t.CallID)
	case t.WallMS < 0 || t.ExitedAt.Before(t.SpawnedAt):
		return fmt.Errorf("timing %s: negative wall time", t.CallID)
	case t.ClaimedAt != nil && t.ClaimedAt.After(t.SpawnedAt):
		return fmt.Errorf("timing %s: claimed after spawn", t.CallID)
	}
	switch t.Outcome {
	case OutcomeUsable, OutcomeInvalid, OutcomeAbsent, OutcomeCancelled, OutcomeSpawnFailed:
	default:
		return fmt.Errorf("timing %s: outcome %q", t.CallID, t.Outcome)
	}
	return nil
}
