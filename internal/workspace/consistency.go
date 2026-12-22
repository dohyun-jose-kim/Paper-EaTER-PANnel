package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// The consistency check (H-02 item 4). It runs in the background at every
// start, because no reliable sign of a restored copy exists. It reads only.
// It reports mismatches and repairs nothing.

// Checked names what the check compares. The UI shows this list.
var Checked = []string{
	"Each library entry has its folder.",
	"Each source has source.pdf (present, not empty, PDF header) and a paper.json with the same digest. The PDF is not hashed.",
	"Each approved run has plan.json and approval.json with the recorded digests, and call records.",
	"Each run folder with an approval has a database record.",
	"Each review log replays, and each payload exists with the digest in the log.",
	"Each current.json points to a result revision whose provenance.json has the recorded digest and whose paper.md exists.",
	"Each item in the trash has its folder and manifest, and each trash folder has a record.",
}

// Mismatch is one disagreement. Profile is empty when no profile owns it.
type Mismatch struct {
	Profile string `json:"profile,omitempty"`
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
}

// Report is the result of one check.
type Report struct {
	State      string         `json:"state"` // "pending", "running", "done" or "failed"
	Checked    []string       `json:"checked"`
	Finished   time.Time      `json:"finished,omitzero"`
	Counts     map[string]int `json:"counts"`
	Mismatches []Mismatch     `json:"mismatches"`
	Error      string         `json:"error,omitempty"`
}

type reportBox struct {
	mu sync.Mutex
	r  Report
}

func (t *Trash) box() *reportBox {
	b := &t.rb
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.r.State == "" {
		b.r = Report{State: "pending", Checked: Checked, Counts: map[string]int{}, Mismatches: []Mismatch{}}
	}
	return b
}

// Report returns the latest result, limited to one profile and to mismatches
// that no profile owns.
func (t *Trash) Report(profile string) Report {
	b := t.box()
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.r
	out.Mismatches = []Mismatch{}
	for _, m := range b.r.Mismatches {
		if m.Profile == "" || m.Profile == profile {
			out.Mismatches = append(out.Mismatches, m)
		}
	}
	return out
}

// StartCheck runs the check in the background. A mismatch counts only if a
// second pass finds it too, so a write in progress does not raise a notice.
func (t *Trash) StartCheck(ctx context.Context) {
	b := t.box()
	b.mu.Lock()
	b.r.State = "running"
	b.mu.Unlock()
	go func() {
		counts, found, err := t.Check(ctx)
		if err == nil && len(found) > 0 {
			time.Sleep(t.pause)
			var again []Mismatch
			_, again, err = t.Check(ctx)
			found = slices.DeleteFunc(found, func(m Mismatch) bool { return !slices.Contains(again, m) })
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		b.r.Finished, b.r.Counts, b.r.Mismatches, b.r.State = time.Now().UTC(), counts, found, "done"
		if found == nil {
			b.r.Mismatches = []Mismatch{}
		}
		if err != nil {
			b.r.State, b.r.Error = "failed", err.Error()
		}
	}()
}

// Check compares the database with the files once. It changes nothing.
func (t *Trash) Check(ctx context.Context) (map[string]int, []Mismatch, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	counts := map[string]int{}
	var out []Mismatch
	add := func(profile, kind, subject, detail string) {
		out = append(out, Mismatch{profile, kind, subject, detail})
	}
	q := t.Store.DB.Reader()
	entries, err := t.Store.Entries(ctx, "", true)
	if err != nil {
		return counts, nil, err
	}
	approved := map[string]bool{}
	sources := map[string][]string{} // digest -> profiles that use it
	owners := map[string]string{}    // entry -> profile
	for _, e := range entries {
		owners[e.ID] = e.Profile
		sources[e.Source] = append(sources[e.Source], e.Profile)
	}
	// Sources.
	for _, digest := range slices.Sorted(mapKeys(sources)) {
		counts["sources"]++
		for _, why := range t.sourceProblems(digest) {
			for _, p := range slices.Compact(slices.Sorted(slices.Values(sources[digest]))) {
				add(p, "source", digest, why)
			}
		}
	}
	// Approved runs.
	if t.hasTable(ctx, q, "approved_plans") {
		rows, err := q.QueryContext(ctx, "SELECT run_id,plan_path,approval_path,plan_digest,approval_digest FROM approved_plans ORDER BY rowid")
		if err != nil {
			return counts, nil, err
		}
		type plan struct{ run, plan, approval, pd, ad string }
		var plans []plan
		for rows.Next() {
			var p plan
			if err := rows.Scan(&p.run, &p.plan, &p.approval, &p.pd, &p.ad); err != nil {
				rows.Close()
				return counts, nil, err
			}
			plans = append(plans, p)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return counts, nil, err
		}
		rows.Close()
		for _, p := range plans {
			counts["runs"]++
			approved[p.run] = true
			owner := runOwner(p.plan, owners)
			root := t.Store.Root
			if !strings.HasPrefix(p.plan, "profiles/") {
				root = t.Papers
			}
			for _, f := range [][2]string{{p.plan, p.pd}, {p.approval, p.ad}} {
				b, err := os.ReadFile(filepath.Join(root, f[0]))
				switch {
				case err != nil:
					add(owner, "run", p.run, "Record file is missing: "+filepath.Base(f[0]))
				case f[1] != "" && paperfs.Digest(b) != f[1]:
					add(owner, "run", p.run, "Record file differs from the recorded digest: "+filepath.Base(f[0]))
				}
			}
			var n int
			if err := q.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE run_id=?", p.run).Scan(&n); err != nil {
				return counts, nil, err
			}
			if n == 0 {
				add(owner, "run", p.run, "The run has no call records.")
			}
		}
	}
	// Entry folders, runs on disk, review logs and result pointers.
	for _, e := range entries {
		counts["entries"]++
		dir := filepath.Join(t.base(e), e.Directory())
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			add(e.Profile, "entry", e.ID, "The entry folder is missing.")
			continue
		}
		runs, _ := os.ReadDir(filepath.Join(dir, "runs"))
		for _, r := range runs {
			if _, err := os.Stat(filepath.Join(dir, "runs", r.Name(), "approval.json")); err == nil && !approved[r.Name()] {
				add(e.Profile, "run", r.Name(), "The run folder has an approval but no database record.")
			}
		}
		if _, err := os.Lstat(filepath.Join(dir, "review", "events.jsonl")); err == nil {
			counts["review logs"]++
			if _, err := reviewRecords(filepath.Join(dir, "review")); err != nil {
				add(e.Profile, "review", e.ID, "The review log cannot be replayed: "+err.Error())
			}
		}
		if why := pointerProblem(dir); why != "" {
			add(e.Profile, "result", e.ID, why)
		}
	}
	// Trash.
	if t.hasTable(ctx, q, "trash_items") {
		all, err := t.load(ctx, "state='trashed'")
		if err != nil {
			return counts, nil, err
		}
		known := map[string]bool{}
		for _, s := range all {
			counts["trash items"]++
			known[s.m.ID] = true
			if _, err := os.Stat(filepath.Join(t.root(), s.m.ID, "manifest.json")); err != nil {
				add(s.m.Profile, "trash", s.m.ID, "The trash folder or its manifest is missing.")
			}
		}
		pending, err := t.load(ctx, "state!='trashed'")
		if err != nil {
			return counts, nil, err
		}
		for _, s := range pending {
			known[s.m.ID] = true
		}
		ds, _ := os.ReadDir(t.root())
		for _, d := range ds {
			if !known[d.Name()] {
				add("", "trash", d.Name(), "A folder in the trash has no database record.")
			}
		}
	}
	slices.SortStableFunc(out, func(a, b Mismatch) int {
		return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
	})
	return counts, slices.Compact(out), nil
}

func mapKeys[K comparable, V any](m map[K]V) func(func(K) bool) {
	return func(yield func(K) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// runOwner reads the profile from a workspace plan path. A legacy path starts
// with the entry ID instead.
func runOwner(plan string, owners map[string]string) string {
	parts := strings.Split(plan, "/")
	if len(parts) > 2 && parts[0] == "profiles" && validKey(parts[1]) {
		return parts[1]
	}
	return owners[parts[0]]
}

func (t *Trash) sourceProblems(digest string) []string {
	dir := filepath.Join(t.Papers, digest)
	f, err := os.Open(filepath.Join(dir, "source.pdf"))
	if err != nil {
		return []string{"The source PDF is missing."}
	}
	defer f.Close()
	var out []string
	var head [5]byte
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
		out = append(out, "The source PDF is not a regular file or is empty.")
	} else if _, err := f.ReadAt(head[:], 0); err != nil || !bytes.Equal(head[:], []byte("%PDF-")) {
		out = append(out, "The source PDF has no PDF header.")
	}
	var rec struct{ Digest string }
	if b, err := os.ReadFile(filepath.Join(dir, "paper.json")); err != nil || json.Unmarshal(b, &rec) != nil || rec.Digest != digest {
		out = append(out, "paper.json is missing or has another digest.")
	}
	return out
}

// pointerProblem checks current.json against the revision it names.
func pointerProblem(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "current.json"))
	if os.IsNotExist(err) {
		return ""
	}
	var c currentPointer
	if err != nil || json.Unmarshal(b, &c) != nil || !localName(c.Revision) {
		return "current.json cannot be read."
	}
	rev := filepath.Join(dir, "result", c.Revision)
	prov, err := os.ReadFile(filepath.Join(rev, "provenance.json"))
	switch {
	case err != nil:
		return "current.json points to revision " + c.Revision + ", which has no provenance.json."
	case paperfs.Digest(prov) != c.Digest:
		return "provenance.json of revision " + c.Revision + " differs from the digest in current.json."
	}
	if _, err := os.Stat(filepath.Join(rev, "paper.md")); err != nil {
		return "Revision " + c.Revision + " has no paper.md."
	}
	return ""
}
