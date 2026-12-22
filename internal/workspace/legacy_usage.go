package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Historical process evidence distinguishes observed starts from ambiguous
// interrupted claims. A legacy timing alone can also represent a failed spawn.
func migrateUsage(ctx context.Context, tx *sql.Tx, owner, root string) error {
	rows, e := tx.QueryContext(ctx, `SELECT j.call_id,p.plan_path,l.spawned_at,l.claimed_at,l.state FROM jobs j JOIN approved_plans p ON p.run_id=j.run_id JOIN process_leases l ON l.call_id=j.call_id ORDER BY p.rowid,j.rowid`)
	if e != nil {
		return e
	}
	defer rows.Close()
	previous := ""
	routes := map[string]string{}
	for rows.Next() {
		var id, path, claimed, state string
		var observed sql.NullString
		if e := rows.Scan(&id, &path, &observed, &claimed, &state); e != nil {
			return e
		}
		if path != previous {
			if !filepath.IsLocal(path) {
				return errors.New("invalid legacy plan locator")
			}
			b, e := os.ReadFile(filepath.Join(root, "papers", path))
			if e != nil {
				return e
			}
			var plan struct {
				Calls []struct {
					ID      string
					Profile struct{ CLI string }
				}
			}
			if e = json.Unmarshal(b, &plan); e != nil {
				return e
			}
			routes = map[string]string{}
			for _, c := range plan.Calls {
				routes[c.ID] = c.Profile.CLI
			}
			previous = path
		}
		cli := routes[id]
		if !validCLI(cli) {
			return errors.New("legacy job has no approved CLI")
		}
		at := claimed
		kind := "possible"
		if observed.Valid {
			at = observed.String
			kind = "started"
		} else if state != "interrupted" {
			continue
		}
		when, e := time.Parse(time.RFC3339Nano, at)
		if e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO dispatch_grants(call,profile,cli,day,state,generation) VALUES(?,?,?,?,?,'')", id, owner, cli, when.Local().Format(time.DateOnly), kind); e != nil {
			return e
		}
	}
	return rows.Err()
}
