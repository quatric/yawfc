package database

import (
	"strings"
	"testing"
	"wwfc/filter"
)

// Style Savvy shop searches use "(recordid - 1) % 500000 / 10 = N", so *, / and % must translate to SQL.
func TestSakeFilterModDiv(t *testing.T) {
	for expr, want := range map[string][]string{
		"(recordid - 1) % 500000 / 10 = 2700 AND EUlast_modified > 13649727 AND EUopne_flag = 1": {" % NULLIF(", " / NULLIF(", "record_id"},
		"score * 2 > 10": {" * "},
	} {
		tree, err := filter.Parse(expr)
		if err != nil {
			t.Fatalf("%q: %v", expr, err)
		}
		q, err := createSqlFilter(nil, tree)
		if err != nil {
			t.Errorf("%q: %v", expr, err)
			continue
		}
		for _, w := range want {
			if !strings.Contains(q, w) {
				t.Errorf("%q -> %q, want %q", expr, q, w)
			}
		}
	}
}
