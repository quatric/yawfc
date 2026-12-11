package moto

import (
	"bytes"
	"compress/zlib"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// post sends a request the way the game builds it and returns the decoded "JSO" reply or the "BIN" payload.
func post(t *testing.T, url string, ghost []byte) (map[string]json.RawMessage, []byte) {
	t.Helper()
	var body bytes.Buffer
	ct := ""
	if ghost != nil {
		mw := multipart.NewWriter(&body)
		fw, _ := mw.CreateFormField("bindata")
		fw.Write(ghost)
		mw.Close()
		ct = mw.FormDataContentType()
	}
	req := httptest.NewRequest(http.MethodPost, url, &body)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	rec := httptest.NewRecorder()
	Handler(rec, req)
	out := rec.Body.Bytes()
	switch {
	case bytes.HasPrefix(out, []byte("BIN")):
		return nil, out[3:]
	case bytes.HasPrefix(out, []byte("JSO")):
		var m map[string]json.RawMessage
		if err := json.Unmarshal(out[3:], &m); err != nil {
			t.Fatalf("%s: bad JSON %q", url, out)
		}
		return m, nil
	}
	t.Fatalf("%s: unexpected reply %q", url, out)
	return nil, nil
}

func msg(t *testing.T, m map[string]json.RawMessage, key string, v any) {
	t.Helper()
	raw, ok := m[key]
	if !ok {
		t.Fatalf("no %s in %v", key, m)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", key, err)
	}
}

func TestBrServer(t *testing.T) {
	freshDB(t)
	base := "https://gs1.motoheroz.com:7003/BrServer/"
	tokA, tokB := ServiceToken(1001), ServiceToken(2002)
	if len(tokA) != 32 || tokA == tokB {
		t.Fatalf("tokens %q %q", tokA, tokB)
	}

	// First contact (no session yet).
	m, _ := post(t, base+"BrService?id2=0&cs=Alice&new=1&token="+tokA+"&cmd=3", nil)
	var sid string
	msg(t, m, "sid", &sid)
	if sid != tokA {
		t.Fatalf("sid %q, want the session for the token", sid)
	}
	var list []json.RawMessage
	msg(t, m, "msg05", &list)
	if len(list) != 2+eventsPerDay {
		t.Fatalf("event list %s", m["msg05"])
	}
	var ev struct{ Dbid, Trid, Type, Wrld, Styp, Expr int }
	if err := json.Unmarshal(list[2], &ev); err != nil || ev.Type > 1 || ev.Wrld > 7 || ev.Styp > 1 || ev.Expr <= 0 || ev.Trid >= 5000 {
		t.Fatalf("event %s fails the game's checks", list[2])
	}

	ghost := func(n int) []byte {
		g := binary.BigEndian.AppendUint32(nil, 1)
		g = binary.BigEndian.AppendUint32(g, 2)
		g = binary.BigEndian.AppendUint16(g, uint16(n))
		g = append(g, 0, 3)
		return append(g, bytes.Repeat([]byte{0, 1, 2}, n)...)
	}
	sess := func(sid string) string { return base + "BrService;jsessionid=" + sid + "?id2=0&token=" + sid + "&" }
	submit := func(sid string, score string, g []byte) []json.RawMessage {
		m, _ := post(t, sess(sid)+"cmd=11&eid="+itoa(ev.Dbid)+"&icol=0&sco="+score+"&iuse=0&time=5000", g)
		var out []json.RawMessage
		msg(t, m, "msg12", &out)
		return out
	}
	if r := submit(tokA, "900", ghost(4)); string(r[0]) != "1" || string(r[1]) != "1" {
		t.Fatalf("first score: %s", r)
	}
	post(t, base+"BrService?id2=0&cs=Bob&new=1&token="+tokB+"&cmd=3", nil)
	if r := submit(tokB, "1200", ghost(5)); string(r[0]) != "1" || string(r[1]) != "2" {
		t.Fatalf("second player: %s", r)
	}
	if r := submit(tokA, "800", ghost(4)); string(r[0]) != "0" {
		t.Fatalf("a worse score must not replace the best: %s", r)
	}

	m, _ = post(t, sess(tokA)+"cmd=0&offset=0&eid="+itoa(ev.Dbid), nil)
	var board []json.RawMessage
	msg(t, m, "msg06", &board)
	var top struct {
		Rank, Dbid, Scor int
		Call             string
	}
	json.Unmarshal(board[1], &top)
	if len(board) != 3 || top.Call != "Bob" || top.Rank != 1 || top.Scor != 1200 {
		t.Fatalf("board %s", m["msg06"])
	}

	_, bin := post(t, base+"BrBinaryService;jsessionid="+tokA+"?id2=0&token="+tokA+"&cmd=1&sid="+itoa(top.Dbid), nil)
	if !bytes.Equal(bin, ghost(5)) {
		t.Fatalf("ghost %x", bin)
	}
	_, bin = post(t, base+"BrBinaryService;jsessionid="+tokA+"?id2=0&token="+tokA+"&cmd=0&eid="+itoa(ev.Dbid), nil)
	zr, err := zlib.NewReader(bytes.NewReader(bin[8:]))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(zr)
	if len(raw) != int(binary.BigEndian.Uint32(bin)) {
		t.Fatalf("level data %x", bin)
	}

	m, _ = post(t, sess(tokA)+"cmd=13&name=alice&passwd=pw", nil)
	var acct struct {
		Errr int
		Name string
	}
	msg(t, m, "msg15", &acct)
	if acct.Errr != 0 || acct.Name != "alice" {
		t.Fatalf("register %s", m["msg15"])
	}
	m, _ = post(t, sess(tokB)+"cmd=13&name=alice&passwd=x", nil)
	if msg(t, m, "msg15", &acct); acct.Errr == 0 {
		t.Fatal("a league was taken over with another password")
	}
	m, _ = post(t, sess(tokB)+"cmd=14&name=alice&passwd=pw", nil)
	var joined struct{ Errr, Coun int }
	if msg(t, m, "msg16", &joined); joined.Errr != 0 || joined.Coun != 2 {
		t.Fatalf("join %s", m["msg16"])
	}
	m, _ = post(t, sess(tokB)+"cmd=14&name=alice&passwd=wrong", nil)
	if msg(t, m, "msg16", &acct); acct.Errr == 0 {
		t.Fatal("login with a wrong password")
	}

	m, _ = post(t, sess(tokA)+"cmd=5&offset=0", nil)
	var global []json.RawMessage
	msg(t, m, "msg10", &global)
	if len(global) != 3 {
		t.Fatalf("overall board %s", m["msg10"])
	}
	m, _ = post(t, sess(tokA)+"cmd=8&pid=1", nil)
	var card []map[string]any
	msg(t, m, "msg04", &card)
	if len(card) != 1 || card[0]["call"] != "Alice" {
		t.Fatalf("card %s", m["msg04"])
	}

	// A forged session falls back to the profile name instead of someone else's account.
	m, _ = post(t, base+"BrService;jsessionid="+strings.Repeat("0", 32)+"?id2=0&cs=Eve&token=x&cmd=3", nil)
	msg(t, m, "sid", &sid)
	if sid == tokA || sid == tokB {
		t.Fatal("forged session accepted")
	}
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// With maps extracted by tools/moto_maps.py the events use those tracks and the level request returns the map.
func TestExtractedMaps(t *testing.T) {
	freshDB(t)
	MapDir = t.TempDir()
	defer func(d string) { MapDir = d }("motoheroz/maps")
	level := func(world byte) []byte {
		return append([]byte{1, 3, 5, 0, 0, 0xf2, 0, 0, 0, 0, 0, 1, world}, make([]byte, 90)...)
	}
	want := map[int][]byte{33: level(0), 38: level(0)}
	// A map from an older extraction (no level header) is not sent, nor a level with story triggers.
	if err := os.WriteFile(filepath.Join(MapDir, "0060.bin"), bytes.Repeat([]byte{9}, 80), 0o644); err != nil {
		t.Fatal(err)
	}
	story := append([]byte{1, 3, 6, 0, 0, 62, 0, 0, 0, 0, 0, 0, 0, 1, 0x05, 0x31}, make([]byte, 56)...)
	if err := os.WriteFile(filepath.Join(MapDir, "0017.bin"), story, 0o644); err != nil {
		t.Fatal(err)
	}
	for id, b := range want {
		if err := os.WriteFile(filepath.Join(MapDir, fmt.Sprintf("%04d.bin", id)), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tok := ServiceToken(5)
	for _, ev := range eventsAt(time.Now()) {
		if _, ok := want[ev.Track]; !ok {
			t.Fatalf("%s uses a track without a map", ev)
		}
		_, bin := post(t, "https://gs1.motoheroz.com:7003/BrServer/BrBinaryService;jsessionid="+tok+"?id2=0&token="+tok+"&cmd=0&eid="+itoa(ev.ID), nil)
		zr, err := zlib.NewReader(bytes.NewReader(bin[8:]))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(zr)
		if !bytes.Equal(raw, want[ev.Track]) || int(binary.BigEndian.Uint32(bin)) != len(raw) || int(bin[4]) != ev.World {
			t.Fatalf("%s: level %x", ev, bin)
		}
	}
}

// freshDB points the package at an empty set of moto_* tables in the PostgreSQL database named by MOTO_TEST_DSN.
func freshDB(t *testing.T) {
	t.Helper()
	dsn := os.Getenv("MOTO_TEST_DSN")
	if dsn == "" {
		t.Skip("MOTO_TEST_DSN not set")
	}
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`drop table if exists moto_meta, moto_scores, moto_players, moto_leagues`); err != nil {
		t.Fatal(err)
	}
	store, err0 = Open(d)
	if err0 != nil {
		t.Fatal(err0)
	}
}
