package pkmngts

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const testPID = 1000000001

// Both were produced by running the encoder in the Platinum ROM.
const (
	romProfile = "SjsnFHH4LbE4N11bULjHyO-GI3MjdveZX97zoDg4XONZFKbAxUBR31I0BsYU8cGo0c9TDrZblEZgaiGDEYL8w5XWjASZ8RG86LHOnB3yZAxDEhMgrz71SdrfIOIaQvz6oYzgY7Te8flUxcPL"
	romEmpty   = "SjstvSEIHUI="
	romBody    = "0c02310100000000000000000000000000000000000000000000000000000000000000007731323334353637383930313233343536407769692e636f6d00000000000000000000000000000000000000000000000000000000000000010000007b00ffff"
)

func TestEncodingMatchesTheGame(t *testing.T) {
	body, _ := hex.DecodeString(romBody)
	if got := encodeData(testPID, body); got != romProfile {
		t.Errorf("profile encodes as %s", got)
	}
	if got := encodeData(testPID, nil); got != romEmpty {
		t.Errorf("empty request encodes as %s", got)
	}
	pid, got, err := decodeData(romProfile)
	if err != nil || pid != testPID || !bytes.Equal(got, body) {
		t.Errorf("decode: %d %x %v", pid, got, err)
	}
	if _, _, err := decodeData("A" + romProfile[1:]); err == nil {
		t.Error("a bad checksum was accepted")
	}
}

type memStore struct {
	mu sync.Mutex
	m  map[uint32]Record
}

func (s *memStore) Get(pid uint32) (Record, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.m[pid]
	r.PID = pid
	return r, ok, nil
}

func (s *memStore) Put(r Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[r.PID] = r
	return nil
}

func (s *memStore) Watching() (out []Record, _ error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.m {
		if r.Watching && r.Enabled && r.Address != "" {
			out = append(out, r)
		}
	}
	return out, nil
}

// fakeUpstream keeps the rules of mm201/GamestatsBase: a token first, then pid, hash and data.
type fakeUpstream struct {
	t        *testing.T
	sessions map[string]bool
	n        int
	result   []byte
	profiles [][]byte
}

func (f *fakeUpstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if r.Host != upstreamHost {
		f.t.Errorf("upstream got host %q", r.Host)
	}
	if q.Get("data") == "" {
		f.n++
		token := strings.Repeat("t", 30) + strconv.Itoa(10+f.n)
		f.sessions[requestHash(token)] = true
		_, _ = io.WriteString(w, token)
		return
	}
	pid, body, err := decodeData(q.Get("data"))
	if !f.sessions[q.Get("hash")] || err != nil || strconv.Itoa(int(pid)) != q.Get("pid") {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	switch r.URL.Path {
	case setProfilePath:
		f.profiles = append(f.profiles, body)
		_, _ = w.Write(make([]byte, 8))
	case resultPath:
		_, _ = w.Write(f.result)
	default:
		_, _ = w.Write([]byte{1, 0})
	}
}

type mail struct {
	to    string
	lines []string
}

type rig struct {
	t        *testing.T
	relay    *relay
	store    *memStore
	upstream *fakeUpstream
	mails    []mail
	url      string
}

func newRig(t *testing.T) *rig {
	up := &fakeUpstream{t: t, sessions: map[string]bool{}, result: []byte{4, 0}}
	upServer := httptest.NewServer(up)
	t.Cleanup(upServer.Close)
	u, _ := url.Parse(upServer.URL)
	g := &rig{t: t, store: &memStore{m: map[uint32]Record{}}, upstream: up}
	g.relay = newRelay(u, g.store, func(to, _ string, lines []string) error {
		g.mails = append(g.mails, mail{to, lines})
		return nil
	})
	front := httptest.NewServer(g.relay)
	t.Cleanup(front.Close)
	g.url = front.URL
	return g
}

// call does what the game does: fetch a token, then send the hashed, scrambled request.
func (g *rig) call(path string, body []byte) []byte {
	g.t.Helper()
	get := func(q url.Values) []byte {
		resp, err := http.Get(g.url + path + "?" + q.Encode())
		if err != nil {
			g.t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			g.t.Fatalf("%s: %s %s", path, resp.Status, b)
		}
		return b
	}
	q := url.Values{"pid": {strconv.Itoa(testPID)}}
	token := get(q)
	if len(token) != 32 {
		g.t.Fatalf("token %q", token)
	}
	q.Set("hash", requestHash(string(token)))
	q.Set("data", encodeData(testPID, body))
	return get(q)
}

// The address the game sends, and the one mail goes to.
const (
	wii       = "w1234567890123456@wii.com"
	delivered = "w1234567890123456@rc24.xyz"
)

func profile(address string, notify byte, client, password int) []byte {
	b := make([]byte, profileLen)
	copy(b[offAddress:], address)
	b[offNotify] = notify
	binary.LittleEndian.PutUint16(b[offClient:], uint16(client))
	binary.LittleEndian.PutUint16(b[offPassword:], uint16(password))
	return b
}

func (g *rig) auth(address string, client, password int) uint32 {
	g.t.Helper()
	answer := g.call(setProfilePath, profile(address, 1, client, password))
	if len(answer) != 8 || binary.LittleEndian.Uint32(answer) != 0 {
		g.t.Fatalf("answer %x", answer)
	}
	return binary.LittleEndian.Uint32(answer[4:])
}

func (g *rig) mailedCode() int {
	g.t.Helper()
	m := regexp.MustCompile(`code is (\d{4})`).FindStringSubmatch(strings.Join(g.mails[len(g.mails)-1].lines, "\n"))
	if m == nil {
		g.t.Fatal("no code in the message")
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func TestRegistrationThenTradeNotice(t *testing.T) {
	g := newRig(t)
	if got := g.auth(wii, 123, -1); got != authSent {
		t.Fatalf("first step: %d", got)
	}
	code := g.mailedCode()
	if g.mails[0].to != delivered {
		t.Errorf("code sent to %s", g.mails[0].to)
	}
	if got := g.auth(wii, 123, code+1); got != authWrongCode {
		t.Errorf("wrong code: %d", got)
	}
	if got := g.auth(wii, 123, code); got != authOK {
		t.Fatalf("right code: %d", got)
	}
	if len(g.upstream.profiles) != 0 {
		t.Error("registration reached the upstream")
	}

	// A visit to the GTS goes upstream without the Wii number or codes.
	g.auth(wii, 123, 4321)
	sent := g.upstream.profiles[0]
	if bytes.Contains(sent, []byte("w123")) || !bytes.Equal(sent[offClient:], make([]byte, 4)) || sent[offNotify] != 0 {
		t.Errorf("upstream saw private fields: %x", sent)
	}

	g.relay.poll(context.Background(), 0) // still deposited
	if len(g.mails) != 1 {
		t.Fatal("told about a trade that has not happened")
	}
	g.upstream.result = make([]byte, recordLen)
	g.relay.poll(context.Background(), 0)
	g.relay.poll(context.Background(), 0)
	g.auth(wii, 123, 4321) // watched again, but it is the same Pokemon
	g.relay.poll(context.Background(), 0)
	if len(g.mails) != 2 || g.mails[1].to != delivered {
		t.Fatalf("want one trade notice, have %d messages", len(g.mails))
	}
}

func TestNoNoticeWhenTurnedOffOrSeen(t *testing.T) {
	g := newRig(t)
	g.auth(wii, 1, -1)
	g.auth(wii, 1, g.mailedCode())
	g.upstream.result = make([]byte, recordLen)

	g.call(setProfilePath, profile(wii, 0, 1, 4321)) // notices off
	g.relay.poll(context.Background(), 0)
	g.auth("", 0, 0) // settings deleted
	g.relay.poll(context.Background(), 0)

	g.auth(wii, 1, 4321)
	g.call(resultPath, nil) // the player collects it at the GTS before the next round
	g.relay.poll(context.Background(), 0)
	if len(g.mails) != 1 {
		t.Fatalf("%d messages, want only the code", len(g.mails))
	}

	g.upstream.result = []byte{5, 0}
	g.auth(wii, 1, 4321)
	g.relay.poll(context.Background(), 0)
	if r, _, _ := g.store.Get(testPID); r.Watching {
		t.Error("still watched with nothing deposited")
	}
	g.call(postFinishPath, nil)
	if r, _, _ := g.store.Get(testPID); !r.Watching {
		t.Error("a new deposit is not watched")
	}
}

func TestRegistrationLimits(t *testing.T) {
	g := newRig(t)
	if got := g.auth("someone@example.com", 1, -1); got != authSendFailed || len(g.mails) != 0 {
		t.Fatalf("mailed a non-Wii address: %d", got)
	}
	g.auth(wii, 1, -1)
	code := g.mailedCode()
	for range maxAttempts {
		g.auth(wii, 1, 1)
	}
	if got := g.auth(wii, 1, code); got != authWrongCode {
		t.Errorf("accepted after too many tries: %d", got)
	}
	g.auth(wii, 1, -1)
	g.relay.now = func() time.Time { return time.Now().Add(codeLifetime + time.Minute) }
	if got := g.auth(wii, 1, g.mailedCode()); got != authWrongCode {
		t.Errorf("accepted an old code: %d", got)
	}
	g.relay.now = time.Now
	g.auth(wii, 1, -1)
	if got := g.auth(wii, 1, -1); got != authSendFailed || len(g.mails) != mailsPerAddress {
		t.Errorf("no daily limit: %d, %d messages", got, len(g.mails))
	}
}

func TestSetProfileNeedsTheHash(t *testing.T) {
	g := newRig(t)
	resp, err := http.Get(g.url + setProfilePath + "?pid=" + strconv.Itoa(testPID) + "&hash=00&data=" + romProfile)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || len(g.mails) != 0 {
		t.Errorf("status %s", resp.Status)
	}
}

// Run with PKMNGTS_TEST_DB=postgres://user@host/db to check the SQL.
func TestSQLStore(t *testing.T) {
	db := os.Getenv("PKMNGTS_TEST_DB")
	if db == "" {
		t.Skip("PKMNGTS_TEST_DB is not set")
	}
	s, err := openStore(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, found, err := s.Get(testPID); found || err != nil {
		t.Fatalf("empty table: %v %v", found, err)
	}
	want := Record{PID: testPID, Address: wii, Enabled: true, Watching: true, PendingCode: 1234, PendingUntil: time.Now()}
	for range 2 {
		if err := s.Put(want); err != nil {
			t.Fatal(err)
		}
	}
	got, found, err := s.Get(testPID)
	if err != nil || !found || got.Address != wii || got.PendingCode != 1234 || !got.Watching {
		t.Fatalf("%+v %v %v", got, found, err)
	}
	list, err := s.Watching()
	if err != nil || len(list) != 1 {
		t.Fatalf("watching: %d %v", len(list), err)
	}
}
