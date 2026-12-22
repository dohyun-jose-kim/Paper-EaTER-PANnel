package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// Before publication record only new directories this batch is about to own.
// Committed catalog references take precedence over abandoned staging markers.
func MarkPublication(staging, sourceRoot, digest string) error {
	if !validKey(digest) {
		return ErrStale
	}
	_, e := os.Lstat(filepath.Join(sourceRoot, digest))
	if e == nil {
		return nil
	}
	if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	return paperfs.WriteImmutable(filepath.Join(staging, "publishing", digest), []byte(digest))
}
func (s *Store) DiscardStaging(ctx context.Context, dir, sourceRoot string) error {
	marks, e := os.ReadDir(filepath.Join(dir, "publishing"))
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	for _, mark := range marks {
		id := mark.Name()
		if !validKey(id) || !mark.Type().IsRegular() {
			return errors.New("invalid batch publication marker")
		}
		e = s.DB.Write(ctx, func(tx *sql.Tx) error {
			var committed bool
			if e := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sources WHERE digest=?)", id).Scan(&committed); e != nil || committed {
				return e
			}
			dst := filepath.Join(sourceRoot, id)
			entries, e := os.ReadDir(dst)
			if errors.Is(e, os.ErrNotExist) {
				return nil
			}
			if e != nil {
				return e
			}
			for _, file := range entries {
				if !file.Type().IsRegular() {
					return errors.New("unexpected object in unpublished source")
				}
				path := filepath.Join(dst, file.Name())
				switch file.Name() {
				case "source.pdf":
					f, e := paperfs.FingerprintFile(path)
					if e != nil || f.SHA256 != id {
						return errors.New("unpublished source changed")
					}
				case "paper.json":
					b, e := os.ReadFile(path)
					var rec struct{ Digest string }
					if e != nil || json.Unmarshal(b, &rec) != nil || rec.Digest != id {
						return errors.New("unpublished record changed")
					}
				default:
					return errors.New("unpublished source directory changed")
				}
			}
			for _, file := range entries {
				if e := os.Remove(filepath.Join(dst, file.Name())); e != nil {
					return e
				}
			}
			if e = os.Remove(dst); e != nil {
				return e
			}
			return paperfs.SyncDir(sourceRoot)
		})
		if e != nil {
			return e
		}
	}
	return os.RemoveAll(dir)
}
