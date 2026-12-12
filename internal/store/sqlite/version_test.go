package sqlite

import (
	"context"
	"testing"
)

func TestSQLiteVersion(t *testing.T) {
	db := open(t)
	var v string
	if err := db.Reader().QueryRowContext(context.Background(), "SELECT sqlite_version()").Scan(&v); err != nil {
		t.Fatal(err)
	}
	t.Logf("sqlite_version=%s", v)
}
