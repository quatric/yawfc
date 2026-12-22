package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

type fakeTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
}

func (f *fakeTransport) Configure(sentry.ClientOptions)        {}
func (f *fakeTransport) Flush(time.Duration) bool              { return true }
func (f *fakeTransport) FlushWithContext(context.Context) bool { return true }
func (f *fakeTransport) Close()                                {}
func (f *fakeTransport) SendEvent(e *sentry.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
}

func startTestSentry(t *testing.T) *fakeTransport {
	t.Helper()
	ft := &fakeTransport{}
	if err := initSentry(sentry.ClientOptions{Dsn: "https://public@example.invalid/1", Transport: ft}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sentry.CurrentHub().BindClient(nil) })
	return ft
}

func TestScrubSentryText(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"KeyError: pid", "KeyError: pid"},
		{"Python int too large to convert to bigint", "Python int too large to convert to bigint"},
		{"userid '8123456789012' already exists!", "userid '<n>' already exists!"},
		{"signup code: 550 5.1.1 <some.player+pmd@example.com>: Recipient address rejected", "signup code: 550 5.1.1 <<email>>: Recipient address rejected"},
		{`discord: Get "https://discord.com/api/v10/guilds/123456789012345678/members/search?limit=1000&query=some.player": context deadline exceeded`,
			`discord: Get "https://discord.com/api/v10/guilds/<n>/members/search?limit=1000&query=<name>": context deadline exceeded`},
		{`discord GET /guilds/123456789012345678/members/search?limit=1000&query=some%20player: 403 Forbidden {"message": "Missing Access", "code": 50001}`,
			`discord GET /guilds/<n>/members/search?limit=1000&query=<name> 403 Forbidden {"message": "Missing Access", "code": <n>}`},
		{"discord GET /users/some.player: 404 Not Found", "discord GET /users/<name> 404 Not Found"},
		{"discord POST /users/@me/channels: 403 Forbidden", "discord POST /users/@me/channels: 403 Forbidden"},
		{"cannot convert Team Rescue to Int8", "cannot convert <value> to Int8"},
		{"dial tcp 203.0.113.7:5432: connect: connection refused", "dial tcp <ip>: connect: connection refused"},
		{"read tcp [2001:db8::7]:80->[2001:db8::9]:4021: i/o timeout", "read tcp <ip>-><ip>: i/o timeout"},
		{"runtime error: slice bounds out of range [:12] with capacity 4", "runtime error: slice bounds out of range [:12] with capacity 4"},
	} {
		if got := scrubSentryText(tc.in); got != tc.want {
			t.Errorf("scrubSentryText(%q)\n got %q\nwant %q", tc.in, got, tc.want)
		}
	}
}

// serve runs one request through the handler, which aborts the connection after an error.
func serve(r *http.Request) {
	defer func() { _ = recover() }()
	serveHTTP(httptest.NewRecorder(), r)
}

func TestReportsCarryNoPlayerData(t *testing.T) {
	ft := startTestSentry(t)

	get := httptest.NewRequest("GET", "/pokedngnwii/web/common/setProfile.asp?hash=secrethash&data=c29tZS5wbGF5ZXJAZXhhbXBsZS5jb20", nil)
	get.RemoteAddr = "203.0.113.7:4021"
	get.Header.Set("Cookie", "session=secretcookie")
	get.Header.Set("X-Forwarded-For", "203.0.113.8")
	get.Header.Set("User-Agent", "secretagent")
	serve(get) // no pid: "KeyError: pid"

	post := httptest.NewRequest("POST", "/ac", strings.NewReader("userid=secretuser&devname=secretname"))
	post.RemoteAddr = "203.0.113.7:4022"
	post.Header.Set("Content-Type", formType)
	serve(post) // no Content-Length header: "invalid literal for int()"

	notify(func() { abort("550 <some.player@example.com> rejected") })
	logErr("sos", errors.New("discord GET /users/some.player: 404 Not Found"))
	sentry.Flush(time.Second)

	ft.mu.Lock()
	defer ft.mu.Unlock()
	if len(ft.events) != 4 {
		t.Fatalf("%d events, want 4", len(ft.events))
	}
	for _, e := range ft.events {
		raw, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"203.0.113", "secret", "some.player", "c29tZS5w", "example.com"} {
			if strings.Contains(string(raw), bad) {
				t.Errorf("event holds %q: %s", bad, raw)
			}
		}
		if e.Request != nil || e.Tags["process"] != "pmdungeon" {
			t.Errorf("request %v tags %v", e.Request, e.Tags)
		}
	}
	// what is needed to find the fault is still there
	if e := ft.events[0]; e.Message != "KeyError: pid" || e.Tags["method"] != "GET" || e.Tags["path"] != "/pokedngnwii/web/common/setProfile.asp" {
		t.Errorf("message %q tags %v", e.Message, e.Tags)
	}
	if e := ft.events[1]; e.Message != "invalid literal for int()" || e.Tags["method"] != "POST" || e.Tags["path"] != "/ac" {
		t.Errorf("message %q tags %v", e.Message, e.Tags)
	}
}
