package workspace

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// Dependent is one line of the list the user confirms.
type Dependent struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
	Count  int    `json:"count,omitempty"`
	Bytes  int64  `json:"bytes,omitempty"`
}

// Plan is the dependency list of one deletion. Digest covers every other
// field. A confirmation must carry it.
type Plan struct {
	Kind    string      `json:"kind"` // "paper" or "run"
	Entry   string      `json:"entry"`
	Run     string      `json:"run,omitempty"`
	Title   string      `json:"title"`
	Items   []Dependent `json:"items"`
	Kept    []string    `json:"kept"`
	Blocked string      `json:"blocked,omitempty"`
	Digest  string      `json:"digest"`
}

type revision struct {
	Name, RunID string
	Files       int
	Bytes       int64
}

// Plan lists what a deletion moves and what stays. It changes nothing.
func (t *Trash) Plan(ctx context.Context, profile, kind, entry, run string) (Plan, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	p, _, err := t.plan(ctx, profile, kind, entry, run)
	return p, err
}

func localName(v string) bool { return filepath.IsLocal(v) && filepath.Base(v) == v && v != "." }

func (t *Trash) plan(ctx context.Context, profile, kind, entry, run string) (Plan, Entry, error) {
	var p Plan
	if (kind != "paper" && kind != "run") || !validKey(entry) || (kind == "run") != (run != "") || (run != "" && !localName(run)) {
		return p, Entry{}, os.ErrNotExist
	}
	e, err := t.Store.Entry(ctx, entry)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && e.Profile != profile) {
		return p, e, os.ErrNotExist
	}
	if err != nil {
		return p, e, err
	}
	meta, err := t.Store.Metadata(ctx, e.Paper, profile)
	if err != nil {
		return p, e, err
	}
	p = Plan{Kind: kind, Entry: e.ID, Run: run, Title: meta.Title.Value, Items: []Dependent{}}
	dir := filepath.Join(t.base(e), e.Directory())
	runIDs, err := t.runIDs(ctx, t.Store.DB.Reader(), e, kind, run)
	if err != nil {
		return p, e, err
	}
	active := 0
	for _, r := range runIDs {
		n, err := t.activeCalls(ctx, t.Store.DB.Reader(), r)
		if err != nil {
			return p, e, err
		}
		active += n
	}
	if active > 0 {
		p.Blocked = activeText
	}
	revs, err := t.revisions(dir)
	if err != nil {
		return p, e, err
	}
	log, logErr := reviewRecords(filepath.Join(dir, "review"))
	if logErr != nil {
		p.Items = append(p.Items, Dependent{Kind: "review-log", Label: "Review log", Detail: "Cannot be read: " + logErr.Error()})
	}
	switch kind {
	case "run":
		fi, err := os.Lstat(filepath.Join(dir, "runs", run))
		if err != nil || !fi.IsDir() {
			return p, e, os.ErrNotExist
		}
		p.Items = append(p.Items, t.runItem(dir, run, runIDs)...)
		for _, r := range revs {
			if r.RunID != run {
				continue
			}
			p.Items = append(p.Items, Dependent{Kind: "revision", Label: "Result revision " + r.Name, Count: r.Files, Bytes: r.Bytes})
		}
		if cur := currentRevision(dir); cur != "" && slices.ContainsFunc(revs, func(r revision) bool { return r.RunID == run && r.Name == cur }) {
			p.Blocked = "Result revision " + cur + " is the current result and belongs to this run. Choose another revision as current, or delete the paper."
		}
		p.Items = append(p.Items, logItems(log, run, true)...)
		p.Kept = []string{"The review log keeps its entries for this run. It is append-only, so a purge cannot remove them. The app hides them.", "The shared source PDF and the catalog record."}
	default:
		p.Items = append(p.Items, Dependent{Kind: "entry", Label: "Library entry", Detail: strings.TrimSpace(e.Role + " paper of this profile")})
		moves, unclear := t.paperMoves(e)
		files, size := 0, int64(0)
		for _, mv := range moves {
			f, b := dirStats(filepath.Join(t.rootPath(mv.Root), mv.From))
			files, size = files+f, size+b
		}
		for _, n := range unclear {
			p.Items = append(p.Items, Dependent{Kind: "unclear", Label: "Left in place: " + n, Detail: "The owner of this item is unclear, so it does not move."})
		}
		p.Items = append(p.Items, Dependent{Kind: "files", Label: "Entry folder", Count: files, Bytes: size})
		runDirs, _ := os.ReadDir(filepath.Join(dir, "runs"))
		for _, d := range runDirs {
			if d.IsDir() {
				p.Items = append(p.Items, t.runItem(dir, d.Name(), runIDs)...)
			}
		}
		for _, r := range revs {
			p.Items = append(p.Items, Dependent{Kind: "revision", Label: "Result revision " + r.Name, Count: r.Files, Bytes: r.Bytes})
		}
		p.Items = append(p.Items, logItems(log, "", false)...)
		var inTrash int
		if err := t.Store.DB.Reader().QueryRowContext(ctx, "SELECT count(*) FROM trash_items WHERE kind='run' AND entry=? AND state IN('moving','trashed')", e.ID).Scan(&inTrash); err != nil {
			return p, e, err
		}
		if inTrash > 0 {
			p.Items = append(p.Items, Dependent{Kind: "trashed-runs", Label: "Runs already in the trash", Count: inTrash, Detail: "They stay in the trash. Put the paper back to restore them."})
		}
		p.Kept = []string{"The shared source PDF, the catalog record and the bibliographic corrections. Other entries can use them.", "Usage counts for daily limits."}
		if e.Legacy {
			p.Kept = append(p.Kept, "source.pdf, paper.json and the page evidence stay in the folder they share with the source.")
		}
	}
	if kind == "run" {
		p.Kept = append(p.Kept, "Usage counts for daily limits.")
	}
	slices.SortStableFunc(p.Items, func(a, b Dependent) int { return strings.Compare(a.Kind+a.Label, b.Kind+b.Label) })
	b, err := json.Marshal(p)
	if err != nil {
		return p, e, err
	}
	p.Digest = fmt.Sprintf("%x", sha256.Sum256(b))
	return p, e, nil
}

func (t *Trash) runItem(dir, run string, approved []string) []Dependent {
	files, size := dirStats(filepath.Join(dir, "runs", run))
	detail := "Draft, not approved"
	if slices.Contains(approved, run) {
		detail = "Approved"
	}
	return []Dependent{
		{Kind: "run", Label: "Run " + run, Detail: detail},
		{Kind: "run-files", Label: "Files of run " + run, Count: files, Bytes: size},
	}
}

func dirStats(dir string) (int, int64) {
	n, size := 0, int64(0)
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
			if fi, err := d.Info(); err == nil {
				size += fi.Size()
			}
		}
		return nil
	})
	return n, size
}

// currentPointer is the layout of current.json written by the result writer.
type currentPointer struct {
	Schema   int    `json:"schema"`
	Revision string `json:"revision"`
	Digest   string `json:"digest"`
}

func currentRevision(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "current.json"))
	var c currentPointer
	if err != nil || json.Unmarshal(b, &c) != nil {
		return ""
	}
	return c.Revision
}

// revisions lists result/<revision>/ folders with the run in their provenance.
func (t *Trash) revisions(dir string) ([]revision, error) {
	ds, err := os.ReadDir(filepath.Join(dir, "result"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []revision
	for _, d := range ds {
		if !d.IsDir() || !localName(d.Name()) {
			continue
		}
		r := revision{Name: d.Name()}
		var prov struct {
			RunID string `json:"runId"`
		}
		if b, err := os.ReadFile(filepath.Join(dir, "result", d.Name(), "provenance.json")); err == nil {
			json.Unmarshal(b, &prov)
		}
		r.RunID = prov.RunID
		r.Files, r.Bytes = dirStats(filepath.Join(dir, "result", d.Name()))
		out = append(out, r)
	}
	return out, nil
}

// reviewCounts counts review-log events by run and kind.
type reviewCounts struct {
	responses map[string]int
	records   map[string]int
}

type logRef struct {
	Digest string `json:"Digest"`
}

// reviewRecords reads events.jsonl and its payloads. It never writes.
func reviewRecords(dir string) (reviewCounts, error) {
	c := reviewCounts{map[string]int{}, map[string]int{}}
	res, err := paperfs.Replay(filepath.Join(dir, "events.jsonl"))
	if err != nil {
		return c, err
	}
	for _, ev := range res.Events {
		var ref logRef
		if json.Unmarshal(ev.Payload, &ref) != nil || !validKey(ref.Digest) {
			return c, errors.New("invalid review reference")
		}
		data, err := os.ReadFile(filepath.Join(dir, "payloads", ref.Digest+".json"))
		if err != nil {
			return c, err
		}
		if paperfs.Digest(data) != ref.Digest {
			return c, errors.New("review payload changed")
		}
		var run string
		switch ev.Type {
		case "response":
			var v struct{ Command struct{ Run string } }
			json.Unmarshal(data, &v)
			c.responses[v.Command.Run]++
			continue
		case "execution-approval":
			var v struct {
				RunID string `json:"runId"`
			}
			json.Unmarshal(data, &v)
			run = v.RunID
		case "cli-change-decision":
			var v struct {
				Run string `json:"run"`
			}
			json.Unmarshal(data, &v)
			run = v.Run
		case "changeset", "application":
			var v struct {
				PreviewID string `json:"previewId"`
			}
			json.Unmarshal(data, &v)
			if localName(v.PreviewID) {
				if b, err := os.ReadFile(filepath.Join(dir, "previews", v.PreviewID+".json")); err == nil {
					var pv struct{ Run string }
					json.Unmarshal(b, &pv)
					run = pv.Run
				}
			}
		}
		c.records[run]++
	}
	return c, nil
}

// logItems lists the log entries of one run, or of all runs.
func logItems(c reviewCounts, run string, one bool) []Dependent {
	var resp, rec int
	for r, n := range c.responses {
		if !one || r == run {
			resp += n
		}
	}
	for r, n := range c.records {
		if !one || r == run {
			rec += n
		}
	}
	var out []Dependent
	if resp > 0 {
		out = append(out, Dependent{Kind: "review-responses", Label: "Review responses", Count: resp})
	}
	if rec > 0 {
		out = append(out, Dependent{Kind: "review-records", Label: "Approvals and change-set decisions", Count: rec})
	}
	return out
}
