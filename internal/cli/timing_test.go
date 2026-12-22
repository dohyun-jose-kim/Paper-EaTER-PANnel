package cli

import (
	"testing"
	"time"
)

func TestCallTimingValidate(t *testing.T) {
	at := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	ok := CallTiming{Schema: TimingSchema, CallID: "001", CLI: Codex, Model: "gpt-6.1-terra",
		SpawnedAt: at, ExitedAt: at.Add(2 * time.Second), WallMS: 2000, Outcome: OutcomeUsable}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	late := at.Add(time.Second)
	cases := map[string]func(*CallTiming){
		"schema":        func(c *CallTiming) { c.Schema = "call-timing/v0" },
		"model":         func(c *CallTiming) { c.Model = "" },
		"negative wall": func(c *CallTiming) { c.WallMS = -1 },
		"exit<spawn":    func(c *CallTiming) { c.ExitedAt = at.Add(-time.Second) },
		"claim>spawn":   func(c *CallTiming) { c.ClaimedAt = &late; c.SpawnedAt = at },
		"outcome":       func(c *CallTiming) { c.Outcome = "failed" },
	}
	for name, mut := range cases {
		c := ok
		mut(&c)
		if c.Validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
