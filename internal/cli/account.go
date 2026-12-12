// Package cli holds the local CLI execution boundary: account snapshots for
// the pre-dispatch check, and (in run.go) process launch, staging and
// cancellation. Model calls go only through the local claude, codex and agy
// commands; no provider API is called directly.
//
// Account snapshots use non-secret status output only. Credential files are
// never read. Identity fields are kept as a salted SHA-256 digest, never as
// raw values. EV-01 evidence is recorded in docs/evidence/ev-01.md.
package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Name identifies a supported CLI.
type Name string

const (
	Claude Name = "claude"
	Codex  Name = "codex"
	Agy    Name = "agy"
)

// Snapshot is the non-secret account state of one CLI at one time.
type Snapshot struct {
	CLI            Name              `json:"cli"`
	TakenAt        time.Time         `json:"takenAt"`
	Version        string            `json:"version"`
	LoggedIn       bool              `json:"loggedIn"`
	AuthMethod     string            `json:"authMethod,omitempty"`
	IdentityDigest string            `json:"identityDigest,omitempty"` // empty: identity not exposed
	Signals        map[string]string `json:"signals,omitempty"`        // plan, quota windows; no secrets
}

// IdentityVerifiable reports whether the CLI exposed an account identity.
func (s Snapshot) IdentityVerifiable() bool { return s.IdentityDigest != "" }

// digest hashes identity fields with a per-run salt so that the stored value
// cannot be matched across runs or reversed by dictionary lookup.
func digest(salt string, fields ...string) string {
	h := sha256.New()
	h.Write([]byte(salt))
	for _, f := range fields {
		h.Write([]byte{0})
		h.Write([]byte(f))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// ParseClaudeStatus parses `claude auth status --json`.
func ParseClaudeStatus(salt string, out []byte) (Snapshot, error) {
	var v struct {
		LoggedIn         bool   `json:"loggedIn"`
		AuthMethod       string `json:"authMethod"`
		APIProvider      string `json:"apiProvider"`
		Email            string `json:"email"`
		OrgID            string `json:"orgId"`
		SubscriptionType string `json:"subscriptionType"`
		PlanTier         string `json:"planTier"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return Snapshot{}, fmt.Errorf("claude auth status: %w", err)
	}
	s := Snapshot{CLI: Claude, LoggedIn: v.LoggedIn, AuthMethod: v.AuthMethod,
		Signals: map[string]string{"apiProvider": v.APIProvider, "plan": v.PlanTier, "subscription": v.SubscriptionType}}
	if v.OrgID != "" || v.Email != "" {
		s.IdentityDigest = digest(salt, v.OrgID, strings.ToLower(v.Email))
	}
	return s, nil
}

// ParseCodexStatus parses `codex login status`. Codex 0.177.3 reports only
// the auth method ("Logged in using ChatGPT"); it exposes no identity.
func ParseCodexStatus(out []byte) (Snapshot, error) {
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	s := Snapshot{CLI: Codex}
	if m, ok := strings.CutPrefix(line, "Logged in using "); ok {
		s.LoggedIn, s.AuthMethod = true, strings.ToLower(strings.TrimSpace(m))
		return s, nil
	}
	if strings.Contains(strings.ToLower(line), "not logged in") {
		return s, nil
	}
	return Snapshot{}, fmt.Errorf("codex login status: unrecognized output %q", line)
}

// ParseAgyUsage parses `agy usage --json`. agy 1.5.x reports quota groups
// but no identity. Weekly reset times are kept as a weak account signal.
func ParseAgyUsage(out []byte) (Snapshot, error) {
	var v struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						ID        string  `json:"id"`
						Window    string  `json:"window"`
						Remaining float64 `json:"remaining_fraction"`
						Reset     string  `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		return Snapshot{}, fmt.Errorf("agy usage: %w", err)
	}
	s := Snapshot{CLI: Agy, LoggedIn: v.Status == "SUCCESS", Signals: map[string]string{}}
	for _, g := range v.Command.Data.Groups {
		for _, b := range g.Buckets {
			s.Signals["quota."+b.ID] = fmt.Sprintf("%.4f", b.Remaining)
			if b.Window == "weekly" && b.Reset != "" {
				s.Signals["weeklyReset."+b.ID] = b.Reset
			}
		}
	}
	if !s.LoggedIn {
		return s, fmt.Errorf("agy usage: status %q", v.Status)
	}
	return s, nil
}

// Runner runs a command and returns stdout. Tests replace it.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// ExecRunner runs real commands and returns stdout, or stderr when stdout
// is empty: codex 0.177.3 prints `login status` to stderr.
func ExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if stdout.Len() == 0 {
		return stderr.Bytes(), err
	}
	return stdout.Bytes(), err
}

// Take collects a snapshot for one CLI.
func Take(ctx context.Context, run Runner, salt string, c Name) (Snapshot, error) {
	ver, err := run(ctx, string(c), "--version")
	if err != nil {
		return Snapshot{}, fmt.Errorf("%s --version: %w", c, err)
	}
	var s Snapshot
	switch c {
	case Claude:
		out, err := run(ctx, "claude", "auth", "status", "--json")
		if err != nil {
			return Snapshot{}, fmt.Errorf("claude auth status: %w", err)
		}
		s, err = ParseClaudeStatus(salt, out)
		if err != nil {
			return Snapshot{}, err
		}
	case Codex:
		out, err := run(ctx, "codex", "login", "status")
		if err != nil {
			return Snapshot{}, fmt.Errorf("codex login status: %w", err)
		}
		if s, err = ParseCodexStatus(out); err != nil {
			return Snapshot{}, err
		}
	case Agy:
		out, err := run(ctx, "agy", "usage", "--json")
		if err != nil {
			return Snapshot{}, fmt.Errorf("agy usage: %w", err)
		}
		if s, err = ParseAgyUsage(out); err != nil {
			return Snapshot{}, err
		}
	default:
		return Snapshot{}, fmt.Errorf("unknown CLI %q", c)
	}
	s.Version = strings.TrimSpace(string(ver))
	s.TakenAt = time.Now().UTC()
	return s, nil
}

// Decision is the pre-dispatch account check outcome.
type Decision string

const (
	Dispatch Decision = "dispatch"
	Hold     Decision = "hold"
)

// Check compares a fresh snapshot with the run-start snapshot.
type Check struct {
	Decision Decision `json:"decision"`
	Reasons  []string `json:"reasons,omitempty"`
	// IdentityUnverified is true when the CLI exposes no identity. Dispatch
	// then relies on the user's explicit confirmation of the run-start
	// account (Confirmed rule: hold when the account changed or cannot be
	// verified, unless the user confirmed it).
	IdentityUnverified bool `json:"identityUnverified"`
}

// ErrNotConfirmed means an unverifiable identity lacks user confirmation.
var ErrNotConfirmed = errors.New("cli: account identity cannot be verified and was not confirmed")

// Compare decides whether dispatch may proceed. userConfirmed records the
// user's explicit confirmation of the run-start account for CLIs that do
// not expose identity. A version change also holds: the execution profile
// is version-specific (EV-01), and agy updated itself between sessions.
func Compare(base, now Snapshot, userConfirmed bool) Check {
	var r []string
	if base.CLI != now.CLI {
		r = append(r, "cli differs")
	}
	if !now.LoggedIn {
		r = append(r, "not logged in")
	}
	if base.Version != now.Version {
		r = append(r, fmt.Sprintf("version changed %s -> %s", base.Version, now.Version))
	}
	if base.AuthMethod != now.AuthMethod {
		r = append(r, "auth method changed")
	}
	if base.IdentityDigest != now.IdentityDigest {
		r = append(r, "identity changed or became unavailable")
	}
	for _, k := range stableSignals(base) {
		if now.Signals[k] != base.Signals[k] {
			r = append(r, "signal changed: "+k)
		}
	}
	c := Check{IdentityUnverified: !now.IdentityVerifiable()}
	if c.IdentityUnverified && !userConfirmed {
		r = append(r, ErrNotConfirmed.Error())
	}
	if len(r) > 0 {
		c.Decision, c.Reasons = Hold, r
	} else {
		c.Decision = Dispatch
	}
	return c
}

// stableSignals lists signals that must not change within a run: plan and
// subscription fields and weekly reset times. Remaining quota fractions are
// expected to change and are not compared.
func stableSignals(s Snapshot) []string {
	var ks []string
	for k := range s.Signals {
		if k == "plan" || k == "subscription" || k == "apiProvider" || strings.HasPrefix(k, "weeklyReset.") {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	return ks
}
