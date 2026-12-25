package boomblox

import (
	"database/sql"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"

	wiino "github.com/RiiConnect24/wiino/golang"
)

// call sends a request from addr the way the game does (publish is a form POST, the rest are GETs).
func call(t *testing.T, addr, path string, kv ...string) (int, string) {
	t.Helper()
	form := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		form.Set(kv[i], kv[i+1])
	}
	var req *http.Request
	if path == "level/publish" {
		req = httptest.NewRequest("POST", "/game/"+path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest("GET", "/game/"+path+"?"+form.Encode(), nil)
	}
	req.RemoteAddr = addr
	rec := httptest.NewRecorder()
	Handler(rec, req)
	return rec.Code, rec.Body.String()
}

// Two real Wii numbers, checksum and all.
var (
	friendA = strconv.FormatUint(wiino.NWC24MakeUserID(0x1234567, 1, 1, 1), 10)
	friendB = strconv.FormatUint(wiino.NWC24MakeUserID(0x7654321, 1, 1, 1), 10)
)

func TestLevelSharing(t *testing.T) {
	dsn := os.Getenv("BOOMBLOX_TEST_DSN") // a PostgreSQL database whose boomblox_* tables may be dropped
	if dsn == "" {
		t.Skip("BOOMBLOX_TEST_DSN not set")
	}
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`drop table if exists boomblox_ratings, boomblox_levels, boomblox_players`); err != nil {
		t.Fatal(err)
	}
	if err := setDB(d); err != nil {
		t.Fatal(err)
	}
	a, b := "10.0.0.1:40000", "10.0.0.1:50000" // two consoles behind one IP

	if code, _ := call(t, a, "level/quickpick", "gamemode", "sp", "ww", "true"); code != 401 {
		t.Fatalf("no session: %d, want 401", code)
	}
	call(t, a, "usersession/begin", "mac", "aabbccddeeff", "wiiid", friendA, "language", "en")
	call(t, b, "usersession/begin", "mac", "001122334455", "wiiid", friendB, "language", "en")

	if _, s := call(t, a, "user/claim_alias", "alias", "Alice"); s != "status=ok" {
		t.Fatalf("claim: %q", s)
	}
	if _, s := call(t, b, "user/claim_alias", "alias", "Alice"); s != "status=taken" {
		t.Fatalf("claim taken: %q", s)
	}
	if _, s := call(t, a, "user/claim_alias", "alias", "Other"); s != "status=quota" {
		t.Fatalf("claim quota: %q", s)
	}

	data := []byte{0xfb, 0xff, 0xfe, 'x'} // base64 "+//+eA==": has '+', which a form turns into ' '
	enc := base64.StdEncoding.EncodeToString(data)
	form := func(name string, max string) []string {
		return []string{"name", name, "desc", "d", "gamestyle", "1", "creationtype", "0", "min", "1", "max", max, "theme", "2",
			"bcount", "3", "ccount", "4", "ruleson", "true", "remixof", "0", "datahash", "h" + name, "data", enc}
	}
	if _, s := call(t, a, "level/publish", form("Tower", "1")...); s != "status=ok" {
		t.Fatalf("publish: %q", s)
	}
	if _, s := call(t, a, "level/confirm"); s != "status=ok&id=1" {
		t.Fatalf("confirm: %q", s)
	}
	call(t, b, "level/publish", form("Duel", "4")...)
	call(t, a, "level/publish", form("Tower", "1")...) // same datahash; last, since a failed insert still uses up a sequence value
	if _, s := call(t, a, "level/confirm"); s != "status=dupe" {
		t.Fatalf("duplicate confirm: %q", s)
	}
	if code, _ := call(t, a, "level/publish", "data", "!!!"); code != 400 {
		t.Fatalf("bad data: %d, want 400", code)
	}

	if _, s := call(t, b, "level/quickpick", "gamemode", "sp", "metric", "published", "page", "0", "pagesize", "10", "ww", "true"); s != "1 \n\r\t" {
		t.Fatalf("single player list: %q", s)
	}
	if _, s := call(t, b, "level/quickpick", "gamemode", "vs", "page", "0", "pagesize", "10", "ww", "true"); s != "2 \n\r\t" {
		t.Fatalf("vs list: %q", s)
	}
	if _, s := call(t, a, "level/freesearchpick", "text", "ow", "page", "0", "pagesize", "10"); s != "1 \n\r\t" {
		t.Fatalf("search: %q", s)
	}
	if _, s := call(t, a, "level/friendpick", "fcodes", friendB, "page", "0", "pagesize", "10"); s != "2 \n\r\t" {
		t.Fatalf("friend search: %q", s)
	}
	if _, s := call(t, a, "level/creatorpick", "referenceid", "1", "page", "0", "pagesize", "10"); s != "1 \n\r\t" {
		t.Fatalf("creator search: %q", s)
	}

	call(t, b, "level/rate", "id", "1", "rating", "4")
	call(t, a, "level/play", "id", "1")
	_, s := call(t, b, "level/download", "id", "1")
	for _, want := range []string{"id=1&creator=Alice&remixer=Alice&rating=4&my_rating=4&downloads=0&ratings=1&played=1&saved=0&downloaded=0&", "&name=Tower&data=" + enc} {
		if !strings.Contains(s, want) {
			t.Errorf("download %q lacks %q", s, want)
		}
	}
	// A made-up number is neither kept nor searched for.
	call(t, "10.0.0.9:40000", "usersession/begin", "mac", "ffffffffffff", "wiiid", "333", "language", "en")
	var kept int64
	if err := d.QueryRow(`select wiiid from boomblox_players where mac = 'ffffffffffff'`).Scan(&kept); err != nil || kept != 0 {
		t.Fatalf("bad number kept: %d %v", kept, err)
	}
	if _, s := call(t, a, "level/friendpick", "fcodes", "333 0", "page", "0", "pagesize", "10"); s != "" {
		t.Fatalf("friendpick of bad numbers: %q", s)
	}
	if code, _ := call(t, a, "level/download", "id", "99"); code != 404 {
		t.Errorf("missing level: %d, want 404", code)
	}

	// three consoles reporting a level hide it from searches
	for i, addr := range []string{"10.0.0.2:1", "10.0.0.3:1", "10.0.0.4:1"} {
		call(t, addr, "usersession/begin", "mac", "m"+string(rune('a'+i)), "wiiid", "9"+string(rune('0'+i)), "language", "en")
		call(t, addr, "level/ban", "id", "1")
	}
	if _, s := call(t, a, "level/freesearchpick", "text", "Tower", "page", "0", "pagesize", "10"); s != "" {
		t.Errorf("reported level still listed: %q", s)
	}

	call(t, "10.0.0.2:1", "usersession/end")
	if code, _ := call(t, "10.0.0.2:1", "level/play", "id", "2"); code != 401 {
		t.Errorf("request after session end accepted")
	}
}
