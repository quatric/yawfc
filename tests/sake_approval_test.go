//go:build integration

package tests

// A level is approved at once: tblMapInfo reads carry approval_recordid, or the games call it "under review".
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestApproval -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"wwfc/sake"
)

func TestApproval(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	t.Cleanup(sake.Shutdown)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	const owner = 8401
	c := sakeClient{t, srv.URL, "playgroundds", "o6JWLk"}
	id := c.create(owner, "tblMapInfo", field("map_name", "unicodeStringValue", "approved"))
	t.Cleanup(func() {
		c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>tblMapInfo</tableid><recordid>%d</recordid>", id))
	})
	out := c.call(owner, "GetMyRecords", "<tableid>tblMapInfo</tableid><fields><string>recordid</string><string>approval_recordid</string></fields>")
	if n := strings.Count(out, fmt.Sprintf("<value>%d</value>", id)); n != 2 { // recordid and approval_recordid
		t.Errorf("want the record id as recordid and approval_recordid, got %d in %s", n, out)
	}
	// The game then fetches the approval row by that id and wants approval_flag 1.
	out = c.call(owner, "GetSpecificRecords", fmt.Sprintf("<tableid>tblApproval</tableid><recordids><int>%d</int></recordids><fields><string>map_recordid</string><string>approval_flag</string></fields>", id))
	expect(t, "tblApproval row", out, fmt.Sprintf("<value>%d</value>", id), "<value>1</value>")
}
