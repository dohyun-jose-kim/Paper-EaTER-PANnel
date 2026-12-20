package workspace

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// The app trash (H-02 item 3). A delete moves one library entry, or one run of
// an entry, to <workspace root>/trash/<item id>/ after the user confirmed a
// dependency list. Sequence of each operation:
//
//	1. One transaction records the intent (state "moving"), the manifest and
//	   the database rows, and removes those rows.
//	2. The files move. Each move is repeatable.
//	3. The state becomes "trashed".
//
// Put back and purge follow the same pattern with the states "restoring" and
// "purging". Recover finishes an interrupted operation at the next start.
// The user confirmed every operation before step 1, so Recover only goes
// forward.

const trashSchema = `
CREATE TABLE IF NOT EXISTS trash_items(id TEXT PRIMARY KEY,profile TEXT NOT NULL,kind TEXT NOT NULL,entry TEXT NOT NULL,run TEXT NOT NULL DEFAULT '',state TEXT NOT NULL,created TEXT NOT NULL,manifest TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS trash_owner ON trash_items(profile,state);
CREATE INDEX IF NOT EXISTS trash_entry ON trash_items(kind,entry);
`

const DefaultRetention = 30 * 24 * time.Hour

// Refused reports a deletion or put-back that the app will not do. The text
// tells the user why.
type Refused string

func (e Refused) Error() string { return string(e) }

// Changed reports that the dependency list differs from the one the user saw.
type Changed struct{ Plan Plan }

func (e Changed) Error() string { return "The list of dependent records changed. Review the new list." }

// Trash owns deletion, the trash directory, retention and the consistency check.
type Trash struct {
	Store *Store
	// Papers is the shared source root. Legacy entries live there too.
	Papers string
	// Retention gives the time an item stays in the trash. A settings file
	// can replace it later.
	Retention func() time.Duration
	Now       func() time.Time

	mu        sync.RWMutex // Check holds the read side; every change holds the write side.
	afterStep func(string) error
	rb        reportBox
	pause     time.Duration
}

type move struct {
	Root string `json:"root"` // "workspace" or "papers"
	From string `json:"from"` // relative to Root
	To   string `json:"to"`   // relative to the item directory
}
type tableRows struct {
	Table string           `json:"table"`
	Rows  []map[string]any `json:"rows"`
}
type trashManifest struct {
	Schema  int         `json:"schema"`
	ID      string      `json:"id"`
	Kind    string      `json:"kind"`
	Profile string      `json:"profile"`
	Entry   string      `json:"entry"`
	Run     string      `json:"run,omitempty"`
	Created time.Time   `json:"created"`
	Moves   []move      `json:"moves"`
	Tables  []tableRows `json:"tables"`
	Plan    Plan        `json:"plan"`
}

// NewTrash creates the trash table and directory.
func NewTrash(ctx context.Context, s *Store, papers string, retention func() time.Duration) (*Trash, error) {
	if retention == nil {
		retention = func() time.Duration { return DefaultRetention }
	}
	t := &Trash{Store: s, Papers: papers, Retention: retention, Now: time.Now, pause: 2 * time.Second}
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, trashSchema)
		return err
	})
	if err != nil {
		return nil, err
	}
	return t, os.MkdirAll(t.root(), 0700)
}

func (t *Trash) root() string { return filepath.Join(t.Store.Root, "trash") }
func (t *Trash) step(name string) error {
	if t.afterStep != nil {
		return t.afterStep(name)
	}
	return nil
}
func (t *Trash) base(e Entry) string {
	if e.Legacy {
		return t.Papers
	}
	return t.Store.Root
}
func (t *Trash) rootPath(name string) string {
	if name == "papers" {
		return t.Papers
	}
	return t.Store.Root
}

// dir returns the directory of one trash item. It refuses anything that is not
// a real directory directly inside the trash directory.
func (t *Trash) dir(id string) (string, error) {
	if !validKey(id) {
		return "", errors.New("invalid trash item")
	}
	root, err := filepath.EvalSymlinks(t.root())
	if err != nil {
		return "", err
	}
	p := filepath.Join(root, id)
	st, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return "", err
	}
	if !st.IsDir() {
		return "", errors.New("trash item is not a directory")
	}
	return p, nil
}

func (t *Trash) hasTable(ctx context.Context, q Query, name string) bool {
	var n int
	return q.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&n) == nil && n > 0
}

var runTables = []struct{ table, where string }{
	{"approved_plans", "run_id=?"},
	{"jobs", "run_id=?"},
	{"process_leases", "call_id IN(SELECT call_id FROM jobs WHERE run_id=?)"},
	{"change_pauses", "run_id=?"},
	{"call_timings", "run_id=?"},
	{"equivalence_judgments", "run_id=?"},
}

type rowQuerier interface {
	Query
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func dump(ctx context.Context, q rowQuerier, table, where string, args ...any) ([]map[string]any, error) {
	rows, err := q.QueryContext(ctx, "SELECT * FROM "+table+" WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := map[string]any{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				vals[i] = string(b)
			}
			row[c] = vals[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// orderKeys are integer keys that only order the rows of a table. SQLite can
// give the number of a deleted row to a new one, so a restored row gets a new
// number.
var orderKeys = map[string]string{"paper_names": "seq", "change_pauses": "id"}

// insertRows restores dumped rows in their original order.
func insertRows(ctx context.Context, tx *sql.Tx, set tableRows) error {
	key := orderKeys[set.Table]
	if key != "" {
		number := func(row map[string]any) int64 {
			n, _ := row[key].(json.Number)
			v, _ := n.Int64()
			return v
		}
		slices.SortStableFunc(set.Rows, func(a, b map[string]any) int { return cmp.Compare(number(a), number(b)) })
	}
	for _, row := range set.Rows {
		cols := make([]string, 0, len(row))
		for c := range row {
			if c != key {
				cols = append(cols, c)
			}
		}
		slices.Sort(cols)
		args := make([]any, len(cols))
		for i, c := range cols {
			args[i] = row[c]
			if n, ok := row[c].(json.Number); ok {
				if v, err := n.Int64(); err == nil {
					args[i] = v
				} else if f, err := n.Float64(); err == nil {
					args[i] = f
				}
			}
		}
		q := "INSERT INTO " + set.Table + "(" + strings.Join(cols, ",") + ") VALUES(?" + strings.Repeat(",?", len(cols)-1) + ")"
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return err
		}
	}
	return nil
}

func readManifest(raw string) (trashManifest, error) {
	var m trashManifest
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	return m, dec.Decode(&m)
}

// Move records the intent and moves the item to the trash. The caller holds
// the paper lock. The digest comes from the Plan the user confirmed.
func (t *Trash) Move(ctx context.Context, profile, kind, entry, run, digest string) (TrashItem, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p, e, err := t.plan(ctx, profile, kind, entry, run)
	if err != nil {
		return TrashItem{}, err
	}
	if p.Blocked != "" {
		return TrashItem{}, Refused(p.Blocked)
	}
	if p.Digest != digest {
		return TrashItem{}, Changed{p}
	}
	m := trashManifest{Schema: 1, ID: ID(), Kind: kind, Profile: profile, Entry: e.ID, Run: run, Created: t.Now().UTC(), Plan: p}
	root := "workspace"
	if e.Legacy {
		root = "papers"
	}
	entryDir := e.Directory()
	if kind == "paper" {
		m.Moves, _ = t.paperMoves(e)
	} else {
		m.Moves = []move{{root, filepath.Join(entryDir, "runs", run), "data/run"}}
		revs, _ := t.revisions(filepath.Join(t.base(e), entryDir))
		for _, r := range revs {
			if r.RunID == run {
				m.Moves = append(m.Moves, move{root, filepath.Join(entryDir, "result", r.Name), "data/result-" + r.Name})
			}
		}
	}
	err = t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		runs, err := t.runIDs(ctx, tx, e, kind, run)
		if err != nil {
			return err
		}
		for _, r := range runs {
			if n, err := t.activeCalls(ctx, tx, r); err != nil || n > 0 {
				return errors.Join(err, activeRefusal(n))
			}
			for _, rt := range runTables {
				if !t.hasTable(ctx, tx, rt.table) {
					continue
				}
				rows, err := dump(ctx, tx, rt.table, rt.where, r)
				if err != nil {
					return err
				}
				if len(rows) > 0 {
					m.Tables = append(m.Tables, tableRows{rt.table, rows})
				}
			}
		}
		if kind == "paper" {
			// library_entries first: other tables refer to it.
			for _, rt := range []struct{ table, where string }{{"library_entries", "id=?"}, {"paper_names", "entry=?"}} {
				if !t.hasTable(ctx, tx, rt.table) {
					continue
				}
				rows, err := dump(ctx, tx, rt.table, rt.where, e.ID)
				if err != nil {
					return err
				}
				m.Tables = append(m.Tables, tableRows{rt.table, rows})
			}
		}
		b, err := json.Marshal(m)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO trash_items VALUES(?,?,?,?,?,'moving',?,?)", m.ID, profile, kind, e.ID, run, m.Created.Format(time.RFC3339Nano), string(b)); err != nil {
			return err
		}
		for _, r := range runs {
			for i := len(runTables) - 1; i >= 0; i-- {
				if t.hasTable(ctx, tx, runTables[i].table) {
					if _, err := tx.ExecContext(ctx, "DELETE FROM "+runTables[i].table+" WHERE "+runTables[i].where, r); err != nil {
						return err
					}
				}
			}
		}
		if kind == "paper" {
			if t.hasTable(ctx, tx, "paper_names") {
				if _, err = tx.ExecContext(ctx, "DELETE FROM paper_names WHERE entry=?", e.ID); err != nil {
					return err
				}
			}
			_, err = tx.ExecContext(ctx, "DELETE FROM library_entries WHERE id=?", e.ID)
		}
		return err
	})
	if err != nil {
		return TrashItem{}, err
	}
	if err := t.step("intent"); err != nil {
		return TrashItem{}, err
	}
	if err := t.finishMove(ctx, m); err != nil {
		return TrashItem{}, err
	}
	return t.item(m, "trashed"), nil
}

func activeRefusal(n int) error {
	if n == 0 {
		return nil
	}
	return Refused(activeText)
}

const activeText = "A call of this run is queued, running, paused, or has an unknown execution state. Stop or finish it first."

func (t *Trash) activeCalls(ctx context.Context, q Query, run string) (int, error) {
	if !t.hasTable(ctx, q, "jobs") {
		return 0, nil
	}
	var n int
	err := q.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE run_id=? AND state NOT IN('usable','invalid','absent','cancelled','spawn_failed')", run).Scan(&n)
	return n, err
}

// runIDs lists the approved runs that a deletion removes from the database.
func (t *Trash) runIDs(ctx context.Context, q rowQuerier, e Entry, kind, run string) ([]string, error) {
	if kind == "run" {
		return []string{run}, nil
	}
	if !t.hasTable(ctx, q, "approved_plans") {
		return nil, nil
	}
	dir := e.Directory()
	rows, err := q.QueryContext(ctx, "SELECT run_id FROM approved_plans WHERE plan_path>=? AND plan_path<? ORDER BY rowid", dir+"/runs/", dir+"/runs0") // "0" follows "/"
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// paperMoves lists the moves of a paper deletion. A workspace entry owns its
// whole folder. A legacy entry shares its folder with the source PDF, so only
// the children the app writes for the entry move. Children of unclear owner
// stay and are returned by name.
func (t *Trash) paperMoves(e Entry) ([]move, []string) {
	if !e.Legacy {
		return []move{{"workspace", e.Directory(), "data"}}, nil
	}
	var moves []move
	var unclear []string
	ds, _ := os.ReadDir(filepath.Join(t.Papers, e.Directory()))
	for _, d := range ds {
		switch n := d.Name(); n {
		case "runs", "review", "result", "current.json":
			moves = append(moves, move{"papers", filepath.Join(e.Directory(), n), "data/" + n})
		case "source.pdf", "paper.json", "evidence": // shared with the source
		default:
			unclear = append(unclear, n)
		}
	}
	return moves, unclear
}

// moveOne renames from to to. Repeating it after a crash is safe.
func moveOne(from, to string) error {
	_, errFrom := os.Lstat(from)
	_, errTo := os.Lstat(to)
	switch {
	case errors.Is(errFrom, os.ErrNotExist):
		return nil // done before, or never present
	case errFrom != nil:
		return errFrom
	case errTo == nil:
		return fmt.Errorf("both %s and %s exist", from, to)
	case !errors.Is(errTo, os.ErrNotExist):
		return errTo
	}
	if err := os.MkdirAll(filepath.Dir(to), 0700); err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}
	return errors.Join(paperfs.SyncDir(filepath.Dir(from)), paperfs.SyncDir(filepath.Dir(to)))
}

func (t *Trash) finishMove(ctx context.Context, m trashManifest) error {
	dir, err := t.dir(m.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	if err := paperfs.WriteAtomic(filepath.Join(dir, "manifest.json"), b, 0600); err != nil {
		return err
	}
	for i, mv := range m.Moves {
		if err := moveOne(filepath.Join(t.rootPath(mv.Root), mv.From), filepath.Join(dir, mv.To)); err != nil {
			return err
		}
		if err := t.step(fmt.Sprintf("moved-%d", i)); err != nil {
			return err
		}
	}
	return t.setState(ctx, m.ID, "moving", "trashed")
}

func (t *Trash) setState(ctx context.Context, id, from, to string) error {
	return t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE trash_items SET state=? WHERE id=? AND state=?", to, id, from)
		return err
	})
}

// TrashItem is one entry in the trash list.
type TrashItem struct {
	ID      string      `json:"id"`
	Kind    string      `json:"kind"`
	Entry   string      `json:"entry"`
	Run     string      `json:"run,omitempty"`
	Title   string      `json:"title"`
	State   string      `json:"state"`
	Created time.Time   `json:"created"`
	Expires time.Time   `json:"expires"`
	Items   []Dependent `json:"items"`
}

func (t *Trash) item(m trashManifest, state string) TrashItem {
	return TrashItem{ID: m.ID, Kind: m.Kind, Entry: m.Entry, Run: m.Run, Title: m.Plan.Title, State: state, Created: m.Created, Expires: m.Created.Add(t.Retention()), Items: m.Plan.Items}
}

type stored struct {
	state string
	m     trashManifest
}

func (t *Trash) load(ctx context.Context, where string, args ...any) ([]stored, error) {
	rows, err := t.Store.DB.Reader().QueryContext(ctx, "SELECT state,manifest FROM trash_items WHERE "+where+" ORDER BY created,id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []stored
	for rows.Next() {
		var s stored
		var raw string
		if err := rows.Scan(&s.state, &raw); err != nil {
			return nil, err
		}
		if s.m, err = readManifest(raw); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// List returns the trashed items of one profile.
func (t *Trash) List(ctx context.Context, profile string) ([]TrashItem, error) {
	all, err := t.load(ctx, "profile=? AND state='trashed'", profile)
	if err != nil {
		return nil, err
	}
	out := []TrashItem{}
	for _, s := range all {
		out = append(out, t.item(s.m, s.state))
	}
	return out, nil
}

// ListDigest identifies the list the user saw before emptying the trash.
func ListDigest(items []TrashItem) string {
	h := sha256.New()
	for _, i := range items {
		h.Write([]byte(i.ID + "\n"))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// HiddenRuns lists runs of an entry that are in the trash or were purged. The
// review log keeps their records; readers skip them. Only a run that is being
// put back is visible.
func (t *Trash) HiddenRuns(ctx context.Context, entry string) (map[string]bool, error) {
	rows, err := t.Store.DB.Reader().QueryContext(ctx, "SELECT run FROM trash_items WHERE kind='run' AND entry=? AND state!='restoring'", entry)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		out[r] = true
	}
	return out, rows.Err()
}

// PutBack restores a trashed item. A conflict refuses it and changes nothing.
func (t *Trash) PutBack(ctx context.Context, profile, id string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	all, err := t.load(ctx, "id=? AND profile=? AND state='trashed'", id, profile)
	if err != nil {
		return err
	}
	if len(all) != 1 {
		return os.ErrNotExist
	}
	m := all[0].m
	if m.Kind == "run" {
		e, err := t.Store.Entry(ctx, m.Entry)
		if err != nil || e.Profile != profile {
			return Refused("The paper of this run is not in the library. Put the paper back first.")
		}
	}
	dir, err := t.dir(id)
	if err != nil {
		return err
	}
	for _, mv := range m.Moves {
		if _, err := os.Lstat(filepath.Join(dir, mv.To)); err != nil {
			continue // absent in the trash: nothing to restore
		}
		if _, err := os.Lstat(filepath.Join(t.rootPath(mv.Root), mv.From)); err == nil {
			return Refused("The original place is occupied. Nothing was changed.")
		}
	}
	err = t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		for _, set := range m.Tables {
			if err := insertRows(ctx, tx, set); err != nil {
				return Refused("A record with the same identity exists now. Nothing was changed.")
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE trash_items SET state='restoring' WHERE id=? AND state='trashed'", id)
		return err
	})
	if err != nil {
		return err
	}
	if err := t.step("restore-intent"); err != nil {
		return err
	}
	return t.finishRestore(ctx, m)
}

func (t *Trash) finishRestore(ctx context.Context, m trashManifest) error {
	dir, err := t.dir(m.ID)
	if err != nil {
		return err
	}
	for i, mv := range m.Moves {
		if err := moveOne(filepath.Join(dir, mv.To), filepath.Join(t.rootPath(mv.Root), mv.From)); err != nil {
			return err
		}
		if err := t.step(fmt.Sprintf("restored-%d", i)); err != nil {
			return err
		}
	}
	if err := t.removeDir(m.ID); err != nil {
		return err
	}
	return t.dropItem(ctx, m.ID)
}

func (t *Trash) dropItem(ctx context.Context, id string) error {
	return t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM trash_items WHERE id=?", id)
		return err
	})
}

// removeDir deletes one item directory. It removes nothing outside the trash.
func (t *Trash) removeDir(id string) error {
	dir, err := t.dir(id)
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(t.root())
	if err != nil {
		return err
	}
	if filepath.Dir(dir) != root || filepath.Base(dir) != id {
		return errors.New("refusing to remove a path outside the trash")
	}
	return os.RemoveAll(dir)
}

func (t *Trash) purge(ctx context.Context, id string) error {
	if err := t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE trash_items SET state='purging' WHERE id=? AND state IN('trashed','purging')", id)
		return err
	}); err != nil {
		return err
	}
	if err := t.step("purge-intent"); err != nil {
		return err
	}
	all, err := t.load(ctx, "id=?", id)
	if err != nil || len(all) != 1 {
		return errors.Join(err, os.ErrNotExist)
	}
	return t.finishPurge(ctx, all[0].m)
}

// finishPurge removes the item folder. A purged run leaves a tombstone, so the
// append-only review log keeps hiding its records. A purged paper takes the
// tombstones of its runs with it, because its log goes too.
func (t *Trash) finishPurge(ctx context.Context, m trashManifest) error {
	if err := t.removeDir(m.ID); err != nil {
		return err
	}
	return t.Store.DB.Write(ctx, func(tx *sql.Tx) error {
		if m.Kind == "run" {
			b, err := json.Marshal(trashManifest{Schema: 1, ID: m.ID, Kind: m.Kind, Profile: m.Profile, Entry: m.Entry, Run: m.Run, Created: m.Created})
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "UPDATE trash_items SET state='purged',manifest=? WHERE id=?", string(b), m.ID)
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM trash_items WHERE kind='run' AND entry=? AND state='purged'", m.Entry); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM trash_items WHERE id=?", m.ID)
		return err
	})
}

// Empty permanently deletes the listed items of one profile. The digest
// comes from the list the user saw.
func (t *Trash) Empty(ctx context.Context, profile, digest string) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	items, err := t.List(ctx, profile)
	if err != nil {
		return 0, err
	}
	if ListDigest(items) != digest {
		return 0, Refused("The trash changed. Review the list and confirm again.")
	}
	for _, i := range items {
		if err := t.purge(ctx, i.ID); err != nil {
			return 0, err
		}
	}
	return len(items), nil
}

// PurgeExpired removes the items older than the retention period.
func (t *Trash) PurgeExpired(ctx context.Context) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	all, err := t.load(ctx, "state='trashed'")
	if err != nil {
		return 0, err
	}
	n := 0
	for _, s := range all {
		if !t.Now().Before(s.m.Created.Add(t.Retention())) {
			if err := t.purge(ctx, s.m.ID); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// Recover finishes operations that a crash interrupted.
func (t *Trash) Recover(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	all, err := t.load(ctx, "state IN('moving','restoring','purging')")
	if err != nil {
		return err
	}
	var errs []error
	for _, s := range all {
		switch s.state {
		case "moving":
			err = t.finishMove(ctx, s.m)
		case "restoring":
			err = t.finishRestore(ctx, s.m)
		default:
			err = t.finishPurge(ctx, s.m)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("trash item %s: %w", s.m.ID, err))
		}
	}
	return errors.Join(errs...)
}
