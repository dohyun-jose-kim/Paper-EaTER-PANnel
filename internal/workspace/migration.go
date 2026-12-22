package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

const generation = "profile-workspace-v1"
const retirement = "profile_migration_retired"

type manifest map[string]string
type migrationRecord struct {
	Owner     Profile
	Source    manifest
	RetiredDB string
	Ready     manifest
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }
func ActiveRoot(data, support string) (string, error) {
	dst := filepath.Join(data, generation)
	if st, e := os.Lstat(dst); e == nil && !st.IsDir() {
		return "", errors.New("invalid workspace generation directory")
	} else if e != nil && !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	if st, e := os.Lstat(filepath.Join(dst, "ready.json")); e == nil {
		if !st.Mode().IsRegular() {
			return "", errors.New("invalid generation checkpoint")
		}
		var r migrationRecord
		b, err := os.ReadFile(filepath.Join(dst, "ready.json"))
		if err != nil {
			return "", err
		}
		if err = json.Unmarshal(b, &r); err != nil {
			return "", err
		}
		return dst, nil
	}
	papers, err := os.ReadDir(filepath.Join(data, "papers"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if exists(filepath.Join(support, "app.sqlite")) || len(papers) > 0 {
		return "", errors.New("legacy workspace detected: quit the previous app, inventory it with -migration-inventory and select its owner with -migrate-owner")
	}
	if err := os.MkdirAll(dst, 0700); err != nil {
		return "", err
	}
	if err := paperfs.WriteRecord(filepath.Join(dst, "ready.json"), migrationRecord{}); err != nil {
		return "", err
	}
	return dst, nil
}
func Inventory(data string) (int, error) {
	dirs, err := os.ReadDir(filepath.Join(data, "papers"))
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	n := 0
	for _, d := range dirs {
		if d.IsDir() && len(d.Name()) == 64 {
			n++
		}
	}
	return n, nil
}
func fileManifest(root string) (manifest, error) {
	out := manifest{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "ready.json" || rel == "app.sqlite.lock" {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported migration artifact %s", rel)
		}
		f, err := paperfs.FingerprintFile(path)
		if err == nil {
			out[rel] = f.SHA256
		}
		return err
	})
	return out, err
}
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported artifact %s", rel)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		a, err := os.Open(path)
		if err != nil {
			return err
		}
		defer a.Close()
		b, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(b, a)
		return errors.Join(err, b.Sync(), b.Close())
	})
}
func legacyLock(support string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(support, "app.sqlite.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("close the app before migrating")
	}
	return f, nil
}
func fence(ctx context.Context, db *sqlite.DB, on bool) error {
	return db.Write(ctx, func(tx *sql.Tx) error {
		if !on {
			_, e := tx.ExecContext(ctx, "DROP TRIGGER IF EXISTS "+retirement)
			return e
		}
		_, e := tx.ExecContext(ctx, "CREATE TRIGGER IF NOT EXISTS "+retirement+" BEFORE INSERT ON app_sessions BEGIN SELECT RAISE(ABORT,'workspace retired; open the profile-enabled app'); END")
		return e
	})
}

// Migrate operates only on explicit request, offline. No legacy approval bytes are rewritten.
func Migrate(ctx context.Context, data, support, name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("select a destination profile")
	}
	lock, err := legacyLock(support)
	if err != nil {
		return err
	}
	defer lock.Close()
	dst := filepath.Join(data, generation)
	if exists(filepath.Join(dst, "ready.json")) {
		var record migrationRecord
		b, err := os.ReadFile(filepath.Join(dst, "ready.json"))
		if err != nil {
			return err
		}
		if err = json.Unmarshal(b, &record); err != nil {
			return err
		}
		if record.Owner.Name != name {
			return errors.New("active generation has a different owner")
		}
		return nil
	}
	legacy := filepath.Join(support, "app.sqlite")
	if !exists(legacy) {
		return errors.New("legacy operational database is missing; reconcile its inventory first")
	}
	db, err := sqlite.Open(ctx, legacy)
	if err != nil {
		return err
	}
	defer db.Close()
	var hasScheduler bool
	if err = db.Reader().QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='app_sessions')").Scan(&hasScheduler); err != nil {
		return err
	}
	if !hasScheduler {
		return errors.New("legacy workspace predates scheduler ownership; reconcile its inventory before migration")
	}
	var leases int
	if err = db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM process_leases WHERE state IN ('dispatching','running')").Scan(&leases); err != nil {
		return err
	}
	if leases > 0 {
		return errors.New("reconcile outstanding execution leases before migration")
	}
	// DELETE journal and the scheduler lock prevent a live writer. Refuse a hot
	// or different journal mode rather than copying a potentially partial DB.
	for _, suffix := range []string{"-wal", "-journal"} {
		if exists(legacy + suffix) {
			return errors.New("legacy database needs journal recovery")
		}
	}
	required, err := legacyBytes(data, legacy)
	if err != nil {
		return err
	}
	if _, err = verifyCapacity(data, required); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(data, ".profile-migration-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for _, name := range legacyArtifacts {
		p := filepath.Join(data, name)
		if exists(p) {
			if err = copyTree(p, filepath.Join(stage, name)); err != nil {
				return err
			}
		}
	}
	if err = copyTree(legacy, filepath.Join(stage, "app.sqlite")); err != nil {
		return err
	}
	source, err := fileManifest(stage)
	if err != nil {
		return err
	}
	for rel, want := range source {
		path := filepath.Join(data, rel)
		if rel == "app.sqlite" {
			path = legacy
		}
		fp, e := paperfs.FingerprintFile(path)
		if e != nil || fp.SHA256 != want {
			return fmt.Errorf("source changed during migration: %s", rel)
		}
	}
	newDB, err := sqlite.Open(ctx, filepath.Join(stage, "app.sqlite"))
	if err != nil {
		return err
	}
	owner, err := indexLegacy(ctx, newDB, stage, name)
	if err = errors.Join(err, newDB.Close()); err != nil {
		return err
	}
	ready, err := fileManifest(stage)
	if err != nil {
		return err
	}
	record := migrationRecord{Owner: owner, Source: source, Ready: ready}
	if err = syncTree(stage); err != nil {
		return err
	}
	if err = fence(ctx, db, true); err != nil {
		return err
	}
	fp, err := paperfs.FingerprintFile(legacy)
	if err == nil {
		record.RetiredDB = fp.SHA256
		err = paperfs.WriteRecord(filepath.Join(stage, "ready.json"), record)
	}
	if err != nil {
		return errors.Join(err, fence(ctx, db, false))
	}
	if err = os.Rename(stage, dst); err != nil {
		return errors.Join(err, fence(ctx, db, false))
	}
	return paperfs.SyncDir(data)
}
func syncTree(root string) error {
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, p)
		}
		return err
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err = paperfs.SyncDir(dirs[i]); err != nil {
			return err
		}
	}
	return nil
}
func indexLegacy(ctx context.Context, db *sqlite.DB, root, name string) (Profile, error) {
	if _, err := db.Migrate(ctx, sqlite.Migrations); err != nil {
		return Profile{}, err
	}
	if err := fence(ctx, db, false); err != nil {
		return Profile{}, err
	}
	store, err := Open(ctx, db, root)
	if err != nil {
		return Profile{}, err
	}
	p, err := store.Create(ctx, name, "")
	if err != nil {
		return p, err
	}
	dirs, err := os.ReadDir(filepath.Join(root, "papers"))
	if errors.Is(err, os.ErrNotExist) {
		dirs = nil
	} else if err != nil {
		return p, err
	}
	err = db.Write(ctx, func(tx *sql.Tx) error {
		for _, d := range dirs {
			if !d.IsDir() || len(d.Name()) != 64 {
				return fmt.Errorf("unassigned paper artifact %s", d.Name())
			}
			base := filepath.Join(root, "papers", d.Name())
			b, e := os.ReadFile(filepath.Join(base, "paper.json"))
			if e != nil {
				return e
			}
			var rec importer.Paper
			if e = json.Unmarshal(b, &rec); e != nil {
				return e
			}
			fp, e := paperfs.FingerprintFile(filepath.Join(base, "source.pdf"))
			if e != nil || rec.Digest != d.Name() || fp.SHA256 != rec.Digest {
				return fmt.Errorf("paper digest mismatch %s", d.Name())
			}
			log, e := paperfs.Replay(filepath.Join(base, "review", "events.jsonl"))
			if e != nil {
				return e
			}
			for _, event := range log.Events {
				var ref struct {
					Schema int
					Digest string
				}
				if json.Unmarshal(event.Payload, &ref) != nil || ref.Schema != 1 || !validKey(ref.Digest) {
					return errors.New("invalid legacy review event")
				}
				fp, e := paperfs.FingerprintFile(filepath.Join(base, "review", "payloads", ref.Digest+".json"))
				if e != nil || fp.SHA256 != ref.Digest {
					return errors.New("legacy review payload missing or changed")
				}
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO profile_filenames VALUES(?,?,?)", p.ID, rec.Digest, rec.Filename); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO sources VALUES(?,?,?)", rec.Digest, rec.Filename, len(rec.Pages)); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO catalog VALUES(?,?)", rec.Digest, rec.Digest); e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO library_entries VALUES(?,?,?,?, 'main',1,1)", rec.Digest, p.ID, rec.Digest, rec.Digest); e != nil {
				return e
			}
		}
		rows, err := tx.QueryContext(ctx, "SELECT plan_path,plan_digest,approval_path,approval_digest FROM approved_plans")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var plan, pd, approval, ad string
			if err := rows.Scan(&plan, &pd, &approval, &ad); err != nil {
				return err
			}
			for path, want := range map[string]string{plan: pd, approval: ad} {
				if !filepath.IsLocal(path) {
					return errors.New("invalid legacy approval path")
				}
				fp, e := paperfs.FingerprintFile(filepath.Join(root, "papers", path))
				if e != nil || fp.SHA256 != want {
					return fmt.Errorf("immutable approval reference changed: %s", path)
				}
			}
			first, _, _ := strings.Cut(plan, "/")
			var owner string
			if err := tx.QueryRowContext(ctx, "SELECT profile FROM library_entries WHERE id=?", first).Scan(&owner); err != nil || owner != p.ID {
				return errors.New("unassigned legacy run")
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		return migrateUsage(ctx, tx, p.ID, root)
	})
	return p, err
}

// Rollback switches away from an untouched migrated generation. Preserve it as
// evidence. Once an app session or any other write occurs, require reconciliation.
func Rollback(ctx context.Context, data, support string) error {
	l, err := legacyLock(support)
	if err != nil {
		return err
	}
	defer l.Close()
	dst := filepath.Join(data, generation)
	if _, e := os.Stat(dst); errors.Is(e, os.ErrNotExist) {
		// A crash can leave the old writer fenced just before cutover, or after a
		// rollback has already archived the new generation. Neither is active.
		old := filepath.Join(support, "app.sqlite")
		if !exists(old) {
			return errors.New("no migration to roll back")
		}
		db, e := sqlite.Open(ctx, old)
		if e != nil {
			return e
		}
		defer db.Close()
		var retired bool
		if e = db.Reader().QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name=? AND type='trigger')", retirement).Scan(&retired); e != nil {
			return e
		}
		if !retired {
			return errors.New("no interrupted migration to roll back")
		}
		return fence(ctx, db, false)
	}
	next, err := legacyLock(dst)
	if err != nil {
		return err
	}
	defer next.Close()
	b, err := os.ReadFile(filepath.Join(dst, "ready.json"))
	if err != nil {
		return err
	}
	var r migrationRecord
	if err = json.Unmarshal(b, &r); err != nil {
		return err
	}
	if r.Owner.ID == "" || len(r.Ready) == 0 {
		return errors.New("no legacy migration checkpoint")
	}
	now, err := fileManifest(dst)
	if err != nil {
		return err
	}
	if !maps.Equal(now, r.Ready) {
		return errors.New("the active generation changed; preserve both generations and reconcile before rollback")
	}
	for path, digest := range r.Source {
		src := filepath.Join(data, path)
		if path == "app.sqlite" {
			src = filepath.Join(support, path)
			digest = r.RetiredDB
		}
		fp, e := paperfs.FingerprintFile(src)
		if e != nil || fp.SHA256 != digest {
			return errors.New("retired workspace changed; reconcile before rollback")
		}
	}
	db, err := sqlite.Open(ctx, filepath.Join(support, "app.sqlite"))
	if err != nil {
		return err
	}
	defer db.Close()
	archived := filepath.Join(data, ".rolled-back-"+ID())
	if err = os.Rename(dst, archived); err != nil {
		return err
	}
	if err = fence(ctx, db, false); err != nil {
		return errors.Join(err, os.Rename(archived, dst))
	}
	return paperfs.SyncDir(data)
}
