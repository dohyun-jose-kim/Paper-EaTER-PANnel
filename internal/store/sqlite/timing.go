package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

// InsertTiming indexes one observed call in the caller's terminal transaction.
func InsertTiming(ctx context.Context, tx *sql.Tx, t cli.CallTiming) error {
	if err := t.Validate(); err != nil {
		return err
	}
	var claimed, power, effort, signal, usage any
	if t.ClaimedAt != nil {
		claimed = t.ClaimedAt.Format(time.RFC3339Nano)
	}
	if t.PowerSource != nil {
		power = *t.PowerSource
	}
	if t.Effort != "" {
		effort = t.Effort
	}
	if t.Signal != "" {
		signal = t.Signal
	}
	if len(t.UsageRaw) > 0 {
		usage = string(t.UsageRaw)
	}
	var inBytes any
	if t.InputBytes != nil {
		inBytes = *t.InputBytes
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO call_timings VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		t.CallID, t.Schema, t.RunID, string(t.CLI), t.CLIVersion, t.Model, effort, t.TaskKind, t.TaskRef,
		t.PromptChars, t.ImageCount, inBytes, claimed, t.SpawnedAt.Format(time.RFC3339Nano), t.ExitedAt.Format(time.RFC3339Nano),
		t.WallMS, t.Outcome, t.ExitCode, signal, t.PeakRSSKB, t.MaxProcs, t.ConcurrencyAtSpawn, t.UsageSource, usage,
		t.HostOS, t.HostArch, t.HostCPU, power)
	return err
}
