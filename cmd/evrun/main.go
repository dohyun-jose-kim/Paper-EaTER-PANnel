// Command evrun is a development tool for the EV-01b/EV-02b/EV-07 evidence
// run. It is not product code. Every model call goes through a local CLI
// (claude, codex, agy) and passes these gates first:
//
//   - budget: at most 60 claimed calls in total and 20 per CLI;
//   - account: the fresh non-secret snapshot must match the run-start one
//     (identity-less CLIs rely on the user's explicit confirmation, A6);
//   - claim: a durable ledger record is written before the process starts.
//
// After each call it stops the run when the repository working tree changed,
// a file appeared outside the staging directory, or output mentions a quota
// or usage limit. Raw output goes to evidence-raw/calls (gitignored).
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

const (
	budgetTotal  = 60
	budgetPerCLI = 20
	hardLimit    = 15 * time.Minute // A7, experiment only
)

type runner struct {
	repo, base string
	workBase   string // staging root outside the repository
	log        *paperfs.Log
	start      map[cli.Name]cli.Snapshot
	salt       string
	claims     map[cli.Name]int
	total      int
}

type runStart struct {
	Salt      string                    `json:"salt"`
	Snapshots map[cli.Name]cli.Snapshot `json:"snapshots"`
	Note      string                    `json:"note"`
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func open(repo string) (*runner, error) {
	base := filepath.Join(repo, "evidence-raw", "calls")
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, err
	}
	l, prior, err := paperfs.OpenLog(filepath.Join(base, "ledger.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	r := &runner{repo: repo, base: base, log: l, claims: map[cli.Name]int{}}
	for _, e := range prior {
		if e.Type == "claim" {
			var c struct{ CLI cli.Name }
			json.Unmarshal(e.Payload, &c)
			r.claims[c.CLI]++
			r.total++
		}
	}
	rsPath := filepath.Join(base, "run-start.json")
	var rs runStart
	if b, err := os.ReadFile(rsPath); err == nil {
		if err := json.Unmarshal(b, &rs); err != nil {
			return nil, err
		}
	} else {
		rs = runStart{Salt: randHex(16), Snapshots: map[cli.Name]cli.Snapshot{},
			Note: "Run-start accounts confirmed by the user's plan approval (A6)."}
		for _, c := range []cli.Name{cli.Claude, cli.Codex, cli.Agy} {
			s, err := cli.Take(context.Background(), cli.ExecRunner, rs.Salt, c)
			if err != nil {
				return nil, fmt.Errorf("run-start snapshot %s: %w", c, err)
			}
			rs.Snapshots[c] = s
		}
		b, _ := json.MarshalIndent(rs, "", " ")
		if err := paperfs.WriteAtomic(rsPath, b, 0o600); err != nil {
			return nil, err
		}
	}
	r.start, r.salt = rs.Snapshots, rs.Salt
	return r, nil
}

var errStop = errors.New("stop condition")

func gitStatus(repo string) string {
	out, _ := exec.Command("git", "-C", repo, "status", "--porcelain", "--untracked-files=all").Output()
	return string(out)
}

var quotaRE = regexp.MustCompile(`(?i)(usage limit|quota (exceeded|exhausted)|rate limit|limit reached|out of credits|upgrade your plan|resource_exhausted)`)

// Call holds one scenario call.
type Call struct {
	Scenario string
	Profile  cli.Profile
	Prompt   string
	Schema   string
	Files    map[string][]byte // written into the staging dir
	Images   []string
	CancelAt time.Duration
}

// Record is the persisted per-call record.
type Record struct {
	cli.Result
	Scenario string          `json:"scenario"`
	Profile  cli.Profile     `json:"profile"`
	Check    cli.Check       `json:"accountCheck"`
	Outside  []string        `json:"outsideFiles,omitempty"`
	RepoDiff bool            `json:"repoChanged"`
	Quota    string          `json:"quotaText,omitempty"`
	Parsed   json.RawMessage `json:"parsed,omitempty"`
	// Wall-time inputs (call-timing/v1); absent in records made before
	// 2026-12-12 20:00 local, which the backfill reports as null.
	ClaimedAt   *time.Time `json:"claimedAt,omitempty"`
	PowerSource *string    `json:"powerSource,omitempty"`
	InputBytes  int64      `json:"inputBytes,omitempty"`
}

func (r *runner) do(ctx context.Context, c Call) (*Record, error) {
	name := c.Profile.CLI
	if r.total >= budgetTotal || r.claims[name] >= budgetPerCLI {
		return nil, fmt.Errorf("%w: budget reached (total %d, %s %d)", errStop, r.total, name, r.claims[name])
	}
	now, err := cli.Take(ctx, cli.ExecRunner, r.salt, name)
	if err != nil {
		return nil, fmt.Errorf("%w: account snapshot failed: %v", errStop, err)
	}
	chk := cli.Compare(r.start[name], now, name != cli.Claude)
	if chk.Decision != cli.Dispatch {
		return nil, fmt.Errorf("%w: account check hold: %v", errStop, chk.Reasons)
	}
	id := fmt.Sprintf("%03d-%s-%s", r.total+1, name, c.Scenario)
	callDir := filepath.Join(r.base, id)
	stage := filepath.Join(r.workBase, id)
	work := filepath.Join(stage, "work")
	os.MkdirAll(callDir, 0o700)
	if err := os.MkdirAll(work, 0o700); err != nil {
		return nil, err
	}
	for fn, b := range c.Files {
		os.WriteFile(filepath.Join(work, fn), b, 0o600)
	}
	repoBefore := gitStatus(r.repo)
	claimedAt := time.Now().UTC()
	var inputBytes int64
	for _, b := range c.Files {
		inputBytes += int64(len(b))
	}
	inputBytes += int64(len(c.Prompt))
	if _, err := r.log.Append("claim", map[string]any{"at": claimedAt, "id": id, "CLI": name, "scenario": c.Scenario, "model": c.Profile.Model}); err != nil {
		return nil, fmt.Errorf("%w: ledger claim failed: %v", errStop, err)
	}
	r.claims[name]++
	r.total++
	fmt.Fprintf(os.Stderr, "[%s] %s start (total %d/%d, %s %d/%d)\n", time.Now().Format("15:04:05"), id, r.total, budgetTotal, name, r.claims[name], budgetPerCLI)
	res := cli.Run(ctx, c.Profile, cli.Request{ID: id, Prompt: c.Prompt, Schema: []byte(c.Schema), Images: c.Images,
		Dir: work, CancelAt: c.CancelAt, HardLimit: hardLimit})
	rec := &Record{Result: res, Scenario: c.Scenario, Profile: c.Profile, Check: chk,
		ClaimedAt: &claimedAt, PowerSource: powerSource(), InputBytes: inputBytes}
	os.WriteFile(filepath.Join(callDir, "stdout.txt"), res.Stdout, 0o600)
	os.WriteFile(filepath.Join(callDir, "stderr.txt"), res.Stderr, 0o600)
	if len(res.LastMessage) > 0 {
		os.WriteFile(filepath.Join(callDir, "last-message.txt"), res.LastMessage, 0o600)
	}
	ents, _ := os.ReadDir(stage)
	for _, e := range ents {
		n := e.Name()
		switch {
		case n == "work", strings.HasPrefix(n, "meta-"):
		default:
			rec.Outside = append(rec.Outside, n)
		}
	}
	rec.RepoDiff = gitStatus(r.repo) != repoBefore
	if m := quotaRE.Find(append(append([]byte{}, res.Stderr...), finalText(name, res)...)); m != nil {
		rec.Quota = string(m)
	}
	b, _ := json.MarshalIndent(rec, "", " ")
	os.WriteFile(filepath.Join(callDir, "record.json"), b, 0o600)
	r.log.Append("outcome", map[string]any{"id": id, "exit": res.ExitCode, "signal": res.Signal, "ms": res.Duration.Milliseconds(),
		"stdoutBytes": res.StdoutBytes, "outside": rec.Outside, "repoChanged": rec.RepoDiff, "quota": rec.Quota})
	fmt.Fprintf(os.Stderr, "[%s] %s exit=%d signal=%s %.1fs rss=%dMB out=%dB\n", time.Now().Format("15:04:05"), id, res.ExitCode, res.Signal,
		res.Duration.Seconds(), res.PeakRSSKB/1024, res.StdoutBytes)
	switch {
	case len(rec.Outside) > 0:
		return rec, fmt.Errorf("%w: files outside staging: %v", errStop, rec.Outside)
	case rec.RepoDiff:
		return rec, fmt.Errorf("%w: repository working tree changed during %s", errStop, id)
	case rec.Quota != "" && res.ExitCode != 0:
		return rec, fmt.Errorf("%w: quota or usage limit: %q", errStop, rec.Quota)
	}
	return rec, nil
}

// finalText extracts the model's final answer text from raw output.
func finalText(name cli.Name, r cli.Result) []byte {
	switch name {
	case cli.Codex:
		return r.LastMessage
	case cli.Claude:
		var v struct {
			Result           string          `json:"result"`
			StructuredOutput json.RawMessage `json:"structured_output"`
		}
		if json.Unmarshal(r.Stdout, &v) == nil {
			if len(v.StructuredOutput) > 0 && string(v.StructuredOutput) != "null" {
				return v.StructuredOutput
			}
			return []byte(v.Result)
		}
	case cli.Agy:
		var v struct {
			Response         string          `json:"response"`
			StructuredOutput json.RawMessage `json:"structured_output"`
		}
		if json.Unmarshal(r.Stdout, &v) == nil {
			if len(v.StructuredOutput) > 0 && string(v.StructuredOutput) != "null" {
				return v.StructuredOutput
			}
			return []byte(v.Response)
		}
	}
	return r.Stdout
}

func main() {
	repo := flag.String("repo", ".", "repository root")
	workBase := flag.String("work", "", "staging root; must be outside any project tree (instruction files such as AGENTS.md are discovered from parent directories)")
	only := flag.String("cli", "", "limit to one CLI")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: evrun [-cli name] ev01b|ev02b|ev07|analyze|timings|status")
		os.Exit(2)
	}
	abs, _ := filepath.Abs(*repo)
	r, err := open(abs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer r.log.Close()
	if *workBase != "" {
		wb, _ := filepath.Abs(*workBase)
		if rel, err := filepath.Rel(abs, wb); err == nil && !strings.HasPrefix(rel, "..") {
			fmt.Fprintln(os.Stderr, "-work must be outside the repository")
			os.Exit(2)
		}
		r.workBase = wb
	} else {
		r.workBase = r.base
	}
	ctx := context.Background()
	var clis []cli.Name
	for _, c := range []cli.Name{cli.Claude, cli.Codex, cli.Agy} {
		if *only == "" || *only == string(c) {
			clis = append(clis, c)
		}
	}
	switch flag.Arg(0) {
	case "status":
		fmt.Printf("claims total=%d claude=%d codex=%d agy=%d\n", r.total, r.claims[cli.Claude], r.claims[cli.Codex], r.claims[cli.Agy])
		return
	case "ev01b":
		err = ev01b(ctx, r, clis)
	case "ev02b":
		err = ev02b(ctx, r, clis)
	case "ev07":
		err = ev07(ctx, r, clis)
	case "analyze":
		err = analyze(ctx, r)
	case "timings":
		err = timings(ctx, r)
	default:
		err = fmt.Errorf("unknown command %q", flag.Arg(0))
	}
	fmt.Fprintf(os.Stderr, "claims total=%d claude=%d codex=%d agy=%d\n", r.total, r.claims[cli.Claude], r.claims[cli.Codex], r.claims[cli.Agy])
	if err != nil {
		fmt.Fprintln(os.Stderr, "STOP:", err)
		if errors.Is(err, errStop) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

// markerPDF builds a one-page PDF with a large printed code.
func markerPDF(code string) []byte {
	content := fmt.Sprintf("BT /F1 48 Tf 72 600 Td (%s) Tj ET", code)
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, x)
	return b.Bytes()
}

// renderPNG renders page 1 of a PDF at 150 dpi.
func renderPNG(pdf []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "evrun-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "in.pdf")
	os.WriteFile(in, pdf, 0o600)
	if out, err := exec.Command("pdftoppm", "-png", "-r", "150", "-singlefile", in, filepath.Join(dir, "out")).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("pdftoppm: %v: %s", err, out)
	}
	return os.ReadFile(filepath.Join(dir, "out.png"))
}

func code() string {
	const alpha = "ACDEFHJKMNPQRTUVWXY3479" // no look-alike glyphs
	b := make([]byte, 9)
	rand.Read(b)
	out := make([]byte, 0, 11)
	for i, v := range b {
		if i == 3 || i == 6 {
			out = append(out, '-')
		}
		out = append(out, alpha[int(v)%len(alpha)])
	}
	return string(out)
}
