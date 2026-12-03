//go:build integration

package tests

// Guinness World Records (DS): the game stores "Country" and searches on "country"; field names are case-insensitive.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestGuinness -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"wwfc/sake"
)

func TestGuinness(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	t.Cleanup(sake.Shutdown)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	const alice, bob = 8301, 8302
	c := sakeClient{t, srv.URL, "guinnesswrds", "iwTBGk"}
	rec := func(owner uint32, score, country string) int {
		id := c.create(owner, "RecordTable", field("GameID", "byteValue", "27"), field("Score", "intValue", score),
			field("Country", "byteValue", country), field("Region", "byteValue", "4"))
		t.Cleanup(func() {
			c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>RecordTable</tableid><recordid>%d</recordid>", id))
		})
		return id
	}
	a := rec(alice, "100", "104")
	b := rec(bob, "200", "104")
	other := rec(bob, "300", "5")

	const fields = "<fields><string>recordid</string><string>Score</string></fields>"
	ids := firstIDs(c.call(alice, "SearchForRecords", "<tableid>RecordTable</tableid><filter>GameID = 27 AND country = 104</filter><sort>score desc</sort>"+fields))
	if !slices.Equal(ids, []int{b, a}) || slices.Contains(ids, other) {
		t.Errorf("country filter and score sort: want [%d %d], got %v", b, a, ids)
	}
}
