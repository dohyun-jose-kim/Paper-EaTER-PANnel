package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Synthetic status outputs shaped like the observed CLI output. They contain
// no real account data.
const claudeJSON = `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","email":"person@example.test","orgId":"00000000-0000-0000-0000-000000000001","subscriptionType":"pro","planTier":"pro"}`

const agyJSON = `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[{"name":"Gemini Models","buckets":[{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.5,"reset_time":"2026-12-15T05:03:02Z"},{"id":"gemini-5h","window":"5h","remaining_fraction":1,"reset_time":"2026-12-12T15:22:29Z"}]}]}}}`

func fake(outputs map[string]string) Runner {
	return func(_ context.Context, name string, args ...string) ([]byte, error) {
		k := strings.Join(append([]string{name}, args...), " ")
		if o, ok := outputs[k]; ok {
			return []byte(o), nil
		}
		return nil, fmt.Errorf("unexpected command %q", k)
	}
}

func base() map[string]string {
	return map[string]string{
		"claude --version": "2.1.327 (Claude Code)\n", "claude auth status --json": claudeJSON,
		"codex --version": "codex-cli 0.177.3\n", "codex login status": "Logged in using ChatGPT\n",
		"agy --version": "1.5.30\n", "agy usage --json": agyJSON,
	}
}

func TestTakeAndNoRawIdentity(t *testing.T) {
	ctx := context.Background()
	for _, c := range []Name{Claude, Codex, Agy} {
		s, err := Take(ctx, fake(base()), "salt", c)
		if err != nil {
			t.Fatal(c, err)
		}
		b, _ := json.Marshal(s)
		if strings.Contains(string(b), "example.test") || strings.Contains(string(b), "0000-000000000001") {
			t.Fatalf("%s snapshot leaks raw identity: %s", c, b)
		}
		if got := s.IdentityVerifiable(); got != (c == Claude) {
			t.Fatalf("%s identity verifiable=%v", c, got)
		}
		if !s.LoggedIn {
			t.Fatalf("%s not logged in", c)
		}
	}
}

func TestCompare(t *testing.T) {
	ctx := context.Background()
	snap := func(o map[string]string, c Name) Snapshot {
		s, err := Take(ctx, fake(o), "salt", c)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	with := func(k, v string) map[string]string { o := base(); o[k] = v; return o }
	cases := []struct {
		name      string
		c         Name
		now       map[string]string
		confirmed bool
		want      Decision
	}{
		{"claude same", Claude, base(), false, Dispatch},
		{"claude other account", Claude, with("claude auth status --json", strings.Replace(claudeJSON, "person@", "other@", 1)), false, Hold},
		{"claude identity gone", Claude, with("claude auth status --json", `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"pro","planTier":"pro"}`), true, Hold},
		{"claude logged out", Claude, with("claude auth status --json", `{"loggedIn":false}`), true, Hold},
		{"claude plan change", Claude, with("claude auth status --json", strings.Replace(claudeJSON, `"planTier":"pro"`, `"planTier":"max"`, 1)), false, Hold},
		{"codex unconfirmed", Codex, base(), false, Hold},
		{"codex confirmed", Codex, base(), true, Dispatch},
		{"codex method change", Codex, with("codex login status", "Logged in using an API key\n"), true, Hold},
		{"agy confirmed", Agy, base(), true, Dispatch},
		{"agy quota used is fine", Agy, with("agy usage --json", strings.Replace(agyJSON, "0.5,", "0.4,", 1)), true, Dispatch},
		{"agy weekly reset moved", Agy, with("agy usage --json", strings.Replace(agyJSON, "2026-12-15T05", "2026-12-19T05", 1)), true, Hold},
		{"agy self-update", Agy, with("agy --version", "1.5.31\n"), true, Hold},
	}
	for _, c := range cases {
		b := snap(base(), c.c)
		now, err := Take(ctx, fake(c.now), "salt", c.c)
		if err != nil {
			// A failed status read is itself a hold.
			if c.want != Hold {
				t.Errorf("%s: %v", c.name, err)
			}
			continue
		}
		got := Compare(b, now, c.confirmed)
		if got.Decision != c.want {
			t.Errorf("%s: got %s %v", c.name, got.Decision, got.Reasons)
		}
	}
}

func TestDigestSalted(t *testing.T) {
	if digest("a", "x") == digest("b", "x") {
		t.Fatal("salt ignored")
	}
}
