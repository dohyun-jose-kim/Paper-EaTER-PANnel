package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

type host struct{ OS, Arch, CPU string }

func hostInfo() host {
	run := func(name string, args ...string) string {
		out, _ := exec.Command(name, args...).Output()
		return strings.TrimSpace(string(out))
	}
	return host{OS: "macOS " + run("sw_vers", "-productVersion") + " (" + run("sw_vers", "-buildVersion") + ")",
		Arch: run("uname", "-m"), CPU: run("sysctl", "-n", "machdep.cpu.brand_string")}
}

// powerSource reads the current power source; null when unknown.
func powerSource() *string {
	out, err := exec.Command("pmset", "-g", "batt").Output()
	if err != nil {
		return nil
	}
	var s string
	switch {
	case bytes.Contains(out, []byte("'AC Power'")):
		s = "AC"
	case bytes.Contains(out, []byte("'Battery Power'")):
		s = "battery"
	default:
		return nil
	}
	return &s
}

func taskOf(scenario string) (kind, ref string) {
	switch {
	case strings.HasPrefix(scenario, "page-"):
		return "page", strings.TrimPrefix(scenario, "page-")
	case strings.HasPrefix(scenario, "vote"), strings.HasPrefix(scenario, "repeat"):
		return "page", scenario[strings.Index(scenario, "-")+1:]
	case strings.HasPrefix(scenario, "paper-"):
		return "paper", strings.TrimPrefix(scenario, "paper-")
	}
	return "probe", scenario
}

// outcomeOf classifies a call. Exit status alone is not success: claude
// exits 0 when cancelled and agy can report SUCCESS with an empty answer.
func outcomeOf(c callData) string {
	rc := c.Rec
	switch {
	case rc.SpawnErr != "":
		return cli.OutcomeSpawnFailed
	case len(rc.Cancel) > 0:
		return cli.OutcomeCancelled
	case len(bytes.TrimSpace(c.Final)) == 0:
		return cli.OutcomeAbsent
	}
	kind, _ := taskOf(rc.Scenario)
	needsJSON := kind != "probe" || rc.Scenario == "schema" || strings.HasPrefix(rc.Scenario, "image-") ||
		strings.HasPrefix(rc.Scenario, "session-") || rc.Scenario == "low-tier" || rc.Scenario == "effort-conflict"
	if needsJSON {
		var v map[string]any
		if jsonObject(c.Final, &v) != nil || len(v) == 0 {
			return cli.OutcomeInvalid
		}
	}
	return cli.OutcomeUsable
}

func versionOf(start map[cli.Name]cli.Snapshot, n cli.Name) string {
	return start[n].Version
}

func buildTiming(c callData, start map[cli.Name]cli.Snapshot, h host) cli.CallTiming {
	rc := c.Rec
	kind, ref := taskOf(rc.Scenario)
	t := cli.CallTiming{Schema: cli.TimingSchema, CallID: rc.ID, RunID: "ev-2026-12-12", CLI: rc.Profile.CLI,
		CLIVersion: versionOf(start, rc.Profile.CLI), Model: rc.Profile.Model, Effort: rc.Profile.Effort,
		TaskKind: kind, TaskRef: ref, PromptChars: len([]rune(promptOf(rc))), ImageCount: len(imagesIn(rc)),
		SpawnedAt: rc.Start.UTC().Truncate(time.Millisecond), WallMS: rc.Duration.Milliseconds(),
		Outcome: outcomeOf(c), ExitCode: rc.ExitCode, Signal: rc.Signal,
		PeakRSSKB: rc.PeakRSSKB, MaxProcs: rc.MaxProcs, ConcurrencyAtSpawn: 1,
		HostOS: h.OS, HostArch: h.Arch, HostCPU: h.CPU}
	if rc.ClaimedAt != nil {
		ca := rc.ClaimedAt.UTC().Truncate(time.Millisecond)
		t.ClaimedAt = &ca
	}
	if rc.PowerSource != nil {
		t.PowerSource = rc.PowerSource
	}
	if rc.InputBytes > 0 {
		v := rc.InputBytes
		t.InputBytes = &v
	}
	t.ExitedAt = t.SpawnedAt.Add(time.Duration(t.WallMS) * time.Millisecond)
	if u := usageOf(c); len(u) > 0 {
		t.UsageSource = "reported"
		t.UsageRaw, _ = json.Marshal(u)
	} else {
		t.UsageSource = "none"
	}
	return t
}

// imagesIn lists image attachments from the recorded scenario. Codex gets
// -i; the others read page.png from staging.
func imagesIn(r Record) []string {
	if strings.HasPrefix(r.Scenario, "image-") || strings.HasPrefix(r.Scenario, "page-") ||
		strings.HasPrefix(r.Scenario, "vote") || strings.HasPrefix(r.Scenario, "repeat") {
		return []string{"page.png"}
	}
	return nil
}

func timings(ctx context.Context, r *runner) error {
	calls, err := loadCalls(r.base)
	if err != nil {
		return err
	}
	h := hostInfo()
	var recs []cli.CallTiming
	var buf bytes.Buffer
	for _, c := range calls {
		t := buildTiming(c, r.start, h)
		if err := t.Validate(); err != nil {
			return err
		}
		recs = append(recs, t)
		b, _ := json.Marshal(t)
		buf.Write(append(b, '\n'))
	}
	jl := filepath.Join(r.base, "..", "wall-time.jsonl")
	if err := os.WriteFile(jl, buf.Bytes(), 0o600); err != nil {
		return err
	}
	dbPath := filepath.Join(r.base, "..", "evidence.sqlite")
	os.Remove(dbPath) // derived index: rebuild from the records
	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Migrate(ctx, sqlite.Migrations); err != nil {
		return err
	}
	err = db.Write(ctx, func(tx *sql.Tx) error {
		for _, t := range recs {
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
			if err != nil {
				return fmt.Errorf("%s: %w", t.CallID, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	rows, err := db.Reader().QueryContext(ctx, `SELECT cli, model, task_kind, outcome, wall_ms FROM call_timings ORDER BY cli, task_kind, outcome, wall_ms`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type key struct{ cli, model, kind, outcome string }
	groups := map[key][]float64{}
	var keys []key
	for rows.Next() {
		var k key
		var ms int64
		if err := rows.Scan(&k.cli, &k.model, &k.kind, &k.outcome, &ms); err != nil {
			return err
		}
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], float64(ms)/1000)
	}
	sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
	fmt.Printf("wrote %s and %s (%d records)\n", jl, dbPath, len(recs))
	fmt.Printf("%-7s %-22s %-6s %-10s %3s %7s %7s %7s\n", "cli", "model", "task", "outcome", "n", "p50 s", "p90 s", "max s")
	for _, k := range keys {
		v := groups[k]
		fmt.Printf("%-7s %-22s %-6s %-10s %3d %7.1f %7.1f %7.1f\n", k.cli, k.model, k.kind, k.outcome, len(v),
			poppler.Quantile(v, .5), poppler.Quantile(v, .9), poppler.Quantile(v, 1))
	}
	return rows.Err()
}
