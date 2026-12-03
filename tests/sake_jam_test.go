//go:build integration

package tests

// Jam with the Band (EU): song upload, region-bitmap and LIKE searches on bbdx_search, rating through the view.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestJam -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"wwfc/sake"
)

func TestJam(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	t.Cleanup(sake.Shutdown)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	const alice, bob = 8101, 8202
	c := sakeClient{t, srv.URL, "bandbrosEUds", "WrU6Ov"}
	song := func(owner uint32, name, creator string) int {
		id := c.create(owner, "bbdx_scores", field("filestore", "intValue", "1"), field("song_code", "asciiStringValue", "X"),
			field("song_name", "asciiStringValue", name), field("artist_name", "asciiStringValue", "Artist"),
			field("creator_name", "asciiStringValue", creator), field("country_code", "intValue", "1"), field("language", "intValue", "1"))
		t.Cleanup(func() {
			c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>bbdx_scores</tableid><recordid>%d</recordid>", id))
		})
		return id
	}
	a := song(alice, "Zebra Tune", "alice")
	b := song(bob, "Apple Song", "bob")

	const fields = "<fields><string>serialid</string><string>song_name</string><string>average_rating</string></fields>"
	// Any region index must match: byte idx/8+1, bit 128>>(idx%8).
	for _, idx := range []int{0, 7, 21, 100, 255} {
		filter := fmt.Sprintf("SUBSTRING(country, %d, 1) &amp; %d &gt; 0", idx/8+1, 128>>(idx%8))
		ids := firstIDs(c.call(alice, "SearchForRecords", "<tableid>bbdx_search</tableid><filter>"+filter+"</filter>"+fields))
		if !slices.Contains(ids, a) || !slices.Contains(ids, b) {
			t.Errorf("region %d: want %d,%d in %v", idx, a, b, ids)
		}
	}

	out := c.call(alice, "SearchForRecords", "<tableid>bbdx_search</tableid><filter>song_name like '%apple%' AND SUBSTRING(country, 1, 1) &amp; 1 &gt; 0</filter>"+fields)
	if ids := firstIDs(out); !slices.Equal(ids, []int{b}) {
		t.Errorf("like filter: want [%d], got %v", b, ids)
	}
	ids := firstIDs(c.call(alice, "SearchForRecords", fmt.Sprintf("<tableid>bbdx_search</tableid><filter>serialid = %d</filter>%s", a, fields)))
	if !slices.Equal(ids, []int{a}) {
		t.Errorf("serialid filter: want [%d], got %v", a, ids)
	}

	expect(t, "rate via view", c.call(bob, "RateRecord", fmt.Sprintf("<tableid>bbdx_search</tableid><recordid>%d</recordid><rating>5</rating>", a)), ">Success<", "<numRatings>1</numRatings>")
	ids = firstIDs(c.call(alice, "SearchForRecords", "<tableid>bbdx_search</tableid><filter>SUBSTRING(country, 1, 1) &amp; 1 &gt; 0</filter><sort>average_rating DESC, filestore.create_time DESC</sort>"+fields))
	if !before(ids, a, b) {
		t.Errorf("rated song %d should lead %d: %v", a, b, ids)
	}
}
