//go:build integration

package main

// Metal Torrent (gokuidsi) online ranking: scores are stored as score + 0x80000000 (signed), filtered by
// "gametype = %03d" and read best-first.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestMetalTorrent -v .

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"wwfc/sake"
)

func TestMetalTorrentRanking(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	// Cleanups run last-in first-out: the record deletes below run before these.
	t.Cleanup(sake.Shutdown)
	t.Cleanup(srv.Close)

	c := sakeClient{t, srv.URL, "gokuidsi", "yQLxLL"}
	stored := func(score uint32) string { return strconv.Itoa(int(int32(score + 0x80000000))) }
	post := func(owner uint32, gametype int, score uint32) int {
		id := c.create(owner, "topscore", field("gametype", "intValue", strconv.Itoa(gametype)), field("score", "intValue", stored(score)))
		t.Cleanup(func() {
			c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>topscore</tableid><recordid>%d</recordid>", id))
		})
		return id
	}
	low := post(8101, 1, 1000)        // stored as a large negative number
	high := post(8202, 1, 3000000000) // above 2^31: stored positive
	other := post(8303, 2, 5000)

	out := c.call(8404, "SearchForRecords", "<tableid>topscore</tableid><filter>gametype = 001</filter><sort>score desc</sort><max>10</max>"+
		"<fields><string>recordid</string><string>ownerid</string><string>score</string></fields>")
	ids := firstIDs(out)
	if !before(ids, high, low) || len(ids) != 2 {
		t.Errorf("gametype 1 ranking should be [%d %d] (not %d), got %v: %s", high, low, other, ids, out)
	}

	out = c.call(8101, "GetMyRecords", "<tableid>topscore</tableid><fields><string>recordid</string><string>gametype</string><string>score</string></fields>")
	expect(t, "own scores", out, ">Success<", fmt.Sprintf("<value>%d</value>", low), "<value>"+stored(1000)+"</value>")
}
