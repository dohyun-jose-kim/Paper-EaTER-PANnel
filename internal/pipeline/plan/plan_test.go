package plan

import "testing"

func TestExplicitMethodAndCounts(t *testing.T) {
	for _, tc := range []struct {
		method      string
		page, whole int
		ok          bool
	}{
		{"", 1, 0, false}, {"page", 0, 0, false}, {"page", 3, 0, true}, {"whole-paper", 0, 5, true}, {"whole-paper", 1, 1, false}, {"both", 1, 1, true}, {"both", 5, 3, true}, {"both", 2, 1, false}, {"both", 3, 0, false},
	} {
		c := Config{Method: tc.method, PageRepeats: tc.page, WholeRepeats: tc.whole}
		if tc.page > 0 {
			c.PageRoutes = []Route{{}}
		}
		if tc.whole > 0 {
			c.WholeRoutes = []Route{{}}
		}
		if err := c.validateMethod(); (err == nil) != tc.ok {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
