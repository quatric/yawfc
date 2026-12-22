package logging

import (
	"context"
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

func (f *fakeTransport) sent() []*sentry.Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*sentry.Event(nil), f.events...)
}

// startTestSentry starts Sentry with a fake transport and restores the package state afterwards.
func startTestSentry(t *testing.T, c SentryConfig) *fakeTransport {
	t.Helper()
	t.Setenv("WWFC_SENTRY_DSN", "")
	ft := &fakeTransport{}
	c.DSN = "https://public@example.invalid/1"
	c.initWith("backend", sentry.ClientOptions{Transport: ft})
	t.Cleanup(func() {
		sentryOn.Store(false)
		sentryCapture.Store(false)
		sentrySeenMu.Lock()
		clear(sentrySeen)
		sentrySeenMu.Unlock()
	})
	return ft
}

func TestScrubSentryText(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Provided dwc_pid is not logged in: 602386749", "Provided dwc_pid is not logged in: <n>"},
		{"from 47.189.159.98:64363 failed", "from <ip> failed"},
		{"from 47.189.159.98 failed", "from <ip> failed"},
		{"table EUNewShop record 1172297472 owner 1000000044", "table EUNewShop record <n> owner <n>"},
		{"port 80 and 443 and 29900", "port 80 and 443 and <n>"},
		{"nothing to scrub", "nothing to scrub"},
	} {
		if got := scrubSentryText(tc.in); got != tc.want {
			t.Errorf("scrubSentryText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSentryOffWithoutDSN(t *testing.T) {
	t.Setenv("WWFC_SENTRY_DSN", "")
	flush := SentryConfig{}.Init("backend")
	flush()
	if sentryOn.Load() {
		t.Fatal("Sentry started without a DSN")
	}
	Error("TEST", "no panic, no network")
	func() {
		defer func() {
			if recover() == nil {
				t.Error("ReportPanic swallowed a panic while Sentry is off")
			}
		}()
		defer ReportPanic()
		panic("boom")
	}()
}

func TestCaptureErrorScrubbedAndThrottled(t *testing.T) {
	ft := startTestSentry(t, SentryConfig{})

	Error("QR2", "Provided dwc_pid is not logged in:", 602386749, "from 47.189.159.98:22672")
	Error("QR2", "Provided dwc_pid is not logged in:", 123456789, "from 10.0.0.1:1") // same line for another player
	Error("NAS", "Upstream failed")
	sentry.Flush(time.Second)

	got := ft.sent()
	if len(got) != 2 {
		t.Fatalf("%d events, want 2 (the repeated QR2 line is sent once)", len(got))
	}
	if !strings.Contains(got[0].Message, "[QR2] Provided dwc_pid is not logged in: <n> from <ip>") {
		t.Errorf("message %q", got[0].Message)
	}
	if strings.Contains(got[0].Message, "602386749") || strings.Contains(got[0].Message, "47.189.159.98") {
		t.Errorf("message not scrubbed: %q", got[0].Message)
	}
	if got[0].Tags["module"] != "QR2" || got[0].Tags["process"] != "backend" {
		t.Errorf("tags %v", got[0].Tags)
	}
	if got[0].Level != sentry.LevelError || len(got[0].Fingerprint) != 2 {
		t.Errorf("level %v fingerprint %v", got[0].Level, got[0].Fingerprint)
	}
}

func TestCaptureErrorScrubsModule(t *testing.T) {
	ft := startTestSentry(t, SentryConfig{})
	Error("NAS-TLS:203.0.113.9:64363", "TLS handshake failed: EOF")
	Error("NAS-TLS:10.0.0.1:1", "TLS handshake failed: EOF") // the same fault from another player
	sentry.Flush(time.Second)

	got := ft.sent()
	if len(got) != 1 {
		t.Fatalf("%d events, want 1 (the repeated line is sent once)", len(got))
	}
	if got[0].Tags["module"] != "NAS-TLS:<ip>" || got[0].Fingerprint[0] != "NAS-TLS:<ip>" {
		t.Errorf("module not scrubbed: tags %v fingerprint %v", got[0].Tags, got[0].Fingerprint)
	}
}

func TestCaptureErrorsCanBeTurnedOff(t *testing.T) {
	off := false
	ft := startTestSentry(t, SentryConfig{CaptureErrors: &off})
	Error("NAS", "ignored")
	sentry.Flush(time.Second)
	if n := len(ft.sent()); n != 0 {
		t.Errorf("%d events with captureErrors off", n)
	}
}

func TestReportPanicSendsAndRepanics(t *testing.T) {
	ft := startTestSentry(t, SentryConfig{})
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		defer ReportPanic()
		panic("boom for player 602386749")
	}()
	if recovered == nil {
		t.Fatal("ReportPanic swallowed the panic")
	}
	got := ft.sent()
	if len(got) != 1 {
		t.Fatalf("%d events, want 1", len(got))
	}
	// the SDK reports a string panic as the message and an error panic as an exception
	text := got[0].Message
	for _, ex := range got[0].Exception {
		text += " " + ex.Value
	}
	if !strings.Contains(text, "boom for player <n>") || strings.Contains(text, "602386749") {
		t.Errorf("panic text %q not reported scrubbed", text)
	}
}
