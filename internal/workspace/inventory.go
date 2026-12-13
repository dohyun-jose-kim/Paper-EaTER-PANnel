package workspace

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
)

var legacyArtifacts = []string{"papers", "exports", "settings.json", "names.json", "trash"}

func legacyBytes(data, db string) (uint64, error) {
	var total uint64
	for _, name := range append(append([]string{}, legacyArtifacts...), db) {
		p := name
		if !filepath.IsAbs(p) {
			p = filepath.Join(data, name)
		}
		e := filepath.WalkDir(p, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			if !d.Type().IsRegular() {
				return errors.New("unsupported legacy artifact")
			}
			f, e := d.Info()
			if e == nil {
				total += uint64(f.Size())
			}
			return e
		})
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return 0, e
		}
	}
	return total, nil
}
func verifyCapacity(dir string, needed uint64) (uint64, error) {
	var st syscall.Statfs_t
	if e := syscall.Statfs(dir, &st); e != nil {
		return 0, e
	}
	available := uint64(st.Bavail) * uint64(st.Bsize)
	if available < needed {
		return available, fmt.Errorf("migration requires at least %d free bytes; found %d", needed, available)
	}
	return available, nil
}

type InventoryReport struct {
	Papers   int            `json:"papers"`
	Bytes    uint64         `json:"bytesToStage"`
	Files    map[string]int `json:"files"`
	Database map[string]int `json:"databaseRows"`
}

func InspectLegacy(ctx context.Context, data, support string) (InventoryReport, error) {
	r := InventoryReport{Files: map[string]int{}, Database: map[string]int{}}
	var e error
	r.Papers, e = Inventory(data)
	if e != nil {
		return r, e
	}
	p := filepath.Join(support, "app.sqlite")
	r.Bytes, e = legacyBytes(data, p)
	if e != nil {
		return r, e
	}
	for _, n := range legacyArtifacts {
		e = filepath.WalkDir(filepath.Join(data, n), func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				r.Files[n]++
			}
			return nil
		})
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return r, e
		}
	}
	if _, e = os.Stat(p); errors.Is(e, os.ErrNotExist) {
		return r, nil
	} else if e != nil {
		return r, e
	}
	u := url.URL{Scheme: "file", Path: p, RawQuery: "mode=ro"}
	db, e := sql.Open("sqlite", u.String())
	if e != nil {
		return r, e
	}
	defer db.Close()
	for _, table := range []string{"approved_plans", "jobs", "process_leases", "change_pauses", "call_timings", "equivalence_judgments"} {
		var exists bool
		if e = db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name=? AND type='table')", table).Scan(&exists); e != nil {
			return r, e
		}
		if !exists {
			continue
		}
		var count int
		where := ""
		if table == "change_pauses" {
			where = " WHERE state='open'"
		}
		if e = db.QueryRowContext(ctx, "SELECT count(*) FROM "+table+where).Scan(&count); e != nil {
			return r, e
		}
		r.Database[table] = count
	}
	return r, nil
}
