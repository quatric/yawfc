//go:build integration

package tests

// Integration test for the public level list and the report moderation queries.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestMvDKAdmin -v ./tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"wwfc/api"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
	"wwfc/sake"
)

func TestMvDKAdmin(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}

	sake.StartServer(false)
	defer sake.Shutdown()
	sakeMux := http.NewServeMux()
	sake.RegisterHandlers(sakeMux)
	sakeSrv := httptest.NewServer(sakeMux)
	defer sakeSrv.Close()

	api.StartServer(false)
	defer api.Shutdown()
	apiMux := http.NewServeMux()
	api.RegisterHandlers(apiMux)
	apiSrv := httptest.NewServer(apiMux)
	defer apiSrv.Close()

	conn := database.Start(common.GetConfig())
	defer conn.Close()

	const author, bob, carol = 6161, 6262, 6363
	c := sakeClient{t, sakeSrv.URL, "playgroundds", "o6JWLk"}
	gameID := common.GetGameIDOrPanic("playgroundds")

	events := make(chan string, 8)
	logging.RegisterEventCallback([]string{sake.EventMvDKLevelPosted, sake.EventMvDKLevelReported}, func(typ string, data map[string]any) {
		events <- fmt.Sprint(typ, " ", data["level"], " ", data["author"])
	})

	pid := c.create(author, "tblPlayerInfo", field("player_name", "unicodeStringValue", "testauthor"))
	defer func() {
		c.call(author, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", pid))
	}()
	level := c.create(author, "tblMapInfo", field("map_name", "unicodeStringValue", "reportme"), field("region", "byteValue", "1"),
		field("shape", "intValue", "0"), field("kit", "intValue", "0"))
	private := c.create(author, "tblMapInfo", field("map_name", "unicodeStringValue", "hidden"), field("private", "byteValue", "1"),
		field("region", "byteValue", "1"), field("shape", "intValue", "0"), field("kit", "intValue", "0"))
	defer func() { conn.RemoveSakeLevel(gameID, int32(level)); conn.RemoveSakeLevel(gameID, int32(private)) }()

	expectEvent := func(want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Errorf("event = %q, want %q", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Errorf("no event, want %q", want)
		}
	}
	expectEvent("mvdk_level_posted reportme <nil>")
	select { // the private level is not announced
	case got := <-events:
		t.Errorf("unexpected event %q", got)
	case <-time.After(300 * time.Millisecond):
	}

	// Two different players report the same level, the way the game does.
	for _, p := range []uint32{bob, carol} {
		c.create(p, "tblOffensiveMap", field("offensiveid", "intValue", fmt.Sprint(level)), field("tableid", "byteValue", "1"))
		expectEvent("mvdk_level_reported reportme testauthor")
	}

	list := func() string {
		resp, err := http.Get(apiSrv.URL + "/api/levels?game=mini-land-mayhem&limit=100")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body map[string]json.RawMessage
		json.NewDecoder(resp.Body).Decode(&body)
		return string(body["levels"])
	}
	out := list()
	if !strings.Contains(out, `"reportme"`) || !strings.Contains(out, `"testauthor"`) {
		t.Errorf("public list should show the level and its author: %s", out)
	}
	if strings.Contains(out, `"hidden"`) || strings.Contains(out, "owner") || strings.Contains(out, "pid") {
		t.Errorf("public list leaked a private level or an owner id: %s", out)
	}

	for _, path := range []string{"/api/reports", "/api/level/remove"} {
		resp, err := http.Post(apiSrv.URL+path, "application/json", strings.NewReader(`{"secret":"wrong","game":"mini-land-mayhem","level":1}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without the secret should be 401, got %d", path, resp.StatusCode)
		}
	}

	reports, err := conn.ListSakeReports([]int{gameID})
	if err != nil {
		t.Fatal(err)
	}
	var found *database.SakeReport
	for i := range reports {
		if reports[i].LevelID == int64(level) {
			found = &reports[i]
		}
	}
	if found == nil || found.Reports != 2 || found.Reporters != 2 || !found.Exists || found.Name != "reportme" {
		t.Fatalf("report row wrong: %+v", found)
	}

	if ok, err := conn.RemoveSakeLevel(gameID, int32(level)); !ok || err != nil {
		t.Fatalf("remove: %v %v", ok, err)
	}
	if out := list(); strings.Contains(out, `"reportme"`) {
		t.Errorf("removed level still listed: %s", out)
	}
	reports, _ = conn.ListSakeReports([]int{gameID})
	for _, r := range reports {
		if r.LevelID == int64(level) {
			t.Errorf("reports of a removed level should be gone: %+v", r)
		}
	}
	if ok, _ := conn.RemoveSakeLevel(gameID, int32(level)); ok {
		t.Error("removing twice should report not found")
	}
	// Reports left behind by a level that no longer exists can still be cleared.
	c.create(bob, "tblOffensiveMap", field("offensiveid", "intValue", "777000111"), field("tableid", "byteValue", "1"))
	if ok, err := conn.RemoveSakeLevel(gameID, 777000111); !ok || err != nil {
		t.Errorf("stale reports should be cleared: %v %v", ok, err)
	}
	// The author's profile record is untouched.
	if out := c.call(author, "GetMyRecords", "<tableid>tblPlayerInfo</tableid><fields><string>player_name</string></fields>"); !strings.Contains(out, "testauthor") {
		t.Errorf("author's other records should survive: %s", out)
	}
}
