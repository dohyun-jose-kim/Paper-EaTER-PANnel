package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLiveSnapshots reads real non-secret CLI status twice when EV01_OUT is
// set and writes the snapshots (digests only) and the comparison there. It
// makes no model call.
func TestLiveSnapshots(t *testing.T) {
	out := os.Getenv("EV01_OUT")
	if out == "" {
		t.Skip("set EV01_OUT for live status snapshots")
	}
	b := make([]byte, 16)
	rand.Read(b)
	salt := hex.EncodeToString(b)
	ctx := context.Background()
	res := map[string]any{}
	for _, c := range []Name{Claude, Codex, Agy} {
		t0 := time.Now()
		s1, err := Take(ctx, ExecRunner, salt, c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		d1 := time.Since(t0)
		s2, err := Take(ctx, ExecRunner, salt, c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		chk := Compare(s1, s2, c != Claude)
		res[string(c)] = map[string]any{"first": s1, "second": s2, "check": chk, "snapshotLatencyMS": d1.Milliseconds()}
		t.Logf("%s version=%s method=%q identityVerifiable=%v decision=%s latency=%v", c, s1.Version, s1.AuthMethod, s1.IdentityVerifiable(), chk.Decision, d1.Round(time.Millisecond))
	}
	j, _ := json.MarshalIndent(res, "", " ")
	os.WriteFile(filepath.Join(out, "snapshots.json"), j, 0o600)
}
