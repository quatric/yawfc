package database

import (
	"fmt"
	"strings"
	"testing"
	"wwfc/filter"
)

func testGenerateFilter(t *testing.T, expression string) {
	tree, err := filter.Parse(expression)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Printf("tree: %s\n", tree.String())

	query, err := createSqlFilter(nil, tree)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Printf("query: %s\n", query)
}

func TestSakeFilter(t *testing.T) {
	testGenerateFilter(t, "ownerid = 1")
	testGenerateFilter(t, "course = 12 and gameid = 1687 and time < 195")
	testGenerateFilter(t, "wiiid = 8880667695734424 and num_ratings = 0")

	// From bandbrosEUds
	testGenerateFilter(t, "SUBSTRING(country, 5, 1) & 32 > 0")
	testGenerateFilter(t, "uniqueid = '7ACeoVFlNDUwNTAxGRkCCv///////////////////////////////w=='")

	// From gokuidsi: a file attribute
	testGenerateFilter(t, "playfile.name = '043949672966010'")

	// Random complex filter I made up
	testGenerateFilter(t, "gameid = 1687 and (test = 'aaa' or (DROP = 100000) and ((((UPDATE != 4))))) or (1 = 2 + 7  &   SELECT - 9)")
}

func TestSakeFilterJam(t *testing.T) {
	for expr, want := range map[string]string{
		"song_name like '%%abc%%' AND SUBSTRING(country, 5, 1) & 32 > 0": "ILIKE",
		"SUBSTRING(country, 5, 1) & 32 > 0":                              "ascii(SUBSTRING(",
	} {
		tree, err := filter.Parse(expr)
		if err != nil {
			t.Fatal(err)
		}
		q, err := createSqlFilter(nil, tree)
		if err != nil || !strings.Contains(q, want) {
			t.Errorf("%q -> %q, %v; want %q", expr, q, err, want)
		}
	}
}
