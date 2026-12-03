//go:build integration

package tests

// Metal Torrent (gokuidsi) online ranking: scores are stored as score + 0x80000000 (signed), filtered by
// "gametype = %03d" and read best-first.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestMetalTorrent -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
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

// After a top-10 finish the game uploads a replay, creates a record pointing at the file, then finds that
// record again by "playfile.name" with the sort "+ recordid".
func TestMetalTorrentReplay(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(sake.Shutdown)
	t.Cleanup(srv.Close)

	const b = "Qr4G823s23d---<<><><<<>--7d118e0536"
	body := "--" + b + "\r\nContent-Disposition: form-data; name=\"data\"; filename=\"043949672966010\"\r\n\r\nREPLAY\r\n--" + b + "--\r\n"
	req, _ := http.NewRequest("POST", srv.URL+"/SakeFileServer/upload.aspx?gameid=2738&pid=9101", strings.NewReader(body))
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+b)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	fileID := resp.Header.Get("Sake-File-Id")
	if fileID == "" {
		t.Fatalf("upload gave no file id: %v", resp.Header)
	}
	t.Cleanup(func() {
		os.Remove("mvdk-files/" + fileID)
		os.Remove("mvdk-files/" + fileID + ".meta")
	})

	c := sakeClient{t, srv.URL, "gokuidsi", "yQLxLL"}
	id := c.create(9101, "topscore", field("playfile", "intValue", fileID))
	t.Cleanup(func() {
		c.call(9101, "DeleteRecord", fmt.Sprintf("<tableid>topscore</tableid><recordid>%d</recordid>", id))
	})

	out := c.call(9101, "SearchForRecords", "<tableid>topscore</tableid><filter>playfile.name = '043949672966010'</filter><sort>+ recordid</sort><max>2</max>"+
		"<fields><string>recordid</string><string>playfile</string><string>playfile.size</string><string>playfile.name</string></fields>")
	expect(t, "replay lookup", out, ">Success<", "<value>"+fileID+"</value>", "<value>6</value>", "<value>043949672966010</value>")
}
