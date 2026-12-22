package logging

import (
	"os"
	"regexp"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/getsentry/sentry-go"
)

// SentryConfig turns on error reporting to Sentry. It does nothing unless a DSN is set, here or in the
// WWFC_SENTRY_DSN environment variable (which wins, so a secret need not sit in config.xml).
type SentryConfig struct {
	DSN         string `xml:"dsn"`
	Environment string `xml:"environment"` // default "production"
	// Report every error-level log line (a repeat of the same line is sent at most once every five minutes).
	// Panics are always reported once a DSN is set. Default true.
	CaptureErrors *bool `xml:"captureErrors"`
}

const sentryRepeatWindow = 5 * time.Minute

var (
	sentryOn      atomic.Bool
	sentryCapture atomic.Bool

	sentrySeenMu sync.Mutex
	sentrySeen   = map[string]time.Time{}
)

// Init starts Sentry for this process ("frontend" or "backend") and returns the function that sends what is still
// queued, to defer. With no DSN it does nothing and the returned function does nothing.
func (c SentryConfig) Init(process string) (flush func()) {
	return c.initWith(process, sentry.ClientOptions{})
}

func (c SentryConfig) initWith(process string, opts sentry.ClientOptions) func() {
	dsn := os.Getenv("WWFC_SENTRY_DSN")
	if dsn == "" {
		dsn = c.DSN
	}
	if dsn == "" {
		return func() {}
	}

	opts.Dsn = dsn
	opts.Environment = c.Environment
	if opts.Environment == "" {
		opts.Environment = "production"
	}
	opts.Release = sentryRelease()
	opts.AttachStacktrace = true
	// Client addresses, headers and cookies are left out: the SDK only sends them when asked to.
	opts.BeforeSend = func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
		// Console addresses and profile IDs end up in log lines: send the scrubbed text only.
		event.User = sentry.User{}
		event.Request = nil
		event.Message = scrubSentryText(event.Message)
		for i := range event.Exception {
			event.Exception[i].Value = scrubSentryText(event.Exception[i].Value)
		}
		return event
	}
	if err := sentry.Init(opts); err != nil {
		Error("SENTRY", "Failed to start:", err)
		return func() {}
	}
	sentry.ConfigureScope(func(scope *sentry.Scope) { scope.SetTag("process", process) })

	sentryOn.Store(true)
	sentryCapture.Store(c.CaptureErrors == nil || *c.CaptureErrors)
	Notice("SENTRY", "Reporting errors from the", process, "to Sentry")

	return func() {
		sentry.Flush(2 * time.Second)
	}
}

func sentryRelease() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && s.Value != "" {
				return s.Value
			}
		}
	}
	return ""
}

var (
	sentryIPRegexp  = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?\b`)
	sentryNumRegexp = regexp.MustCompile(`\b\d{5,}\b`)
)

// scrubSentryText replaces what identifies a player or a connection (IP addresses with ports, profile and session
// numbers) so the text is the same for every player and groups into one issue.
func scrubSentryText(s string) string {
	return sentryNumRegexp.ReplaceAllString(sentryIPRegexp.ReplaceAllString(s, "<ip>"), "<n>")
}

// captureError reports an error-level log line, unless the same one was reported in the last few minutes.
func captureError(module, message string) {
	if !sentryOn.Load() || !sentryCapture.Load() {
		return
	}
	module = scrubSentryText(module) // most modules end in the client's address or profile ID
	text := scrubSentryText(message)
	key := module + "\x00" + text

	sentrySeenMu.Lock()
	now := time.Now()
	if last, ok := sentrySeen[key]; ok && now.Sub(last) < sentryRepeatWindow {
		sentrySeenMu.Unlock()
		return
	}
	if len(sentrySeen) > 1000 {
		clear(sentrySeen)
	}
	sentrySeen[key] = now
	sentrySeenMu.Unlock()

	sentry.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("module", module)
		scope.SetLevel(sentry.LevelError)
		scope.SetFingerprint([]string{module, text})
		sentry.CaptureMessage("[" + module + "] " + text)
	})
}

// ReportPanic sends a panic to Sentry and lets it carry on, so the process still crashes as before. Defer it
// directly at the top of a goroutine or of main: `defer logging.ReportPanic()`.
func ReportPanic() {
	if !sentryOn.Load() {
		return
	}
	if r := recover(); r != nil {
		sentry.CurrentHub().Recover(r)
		sentry.Flush(2 * time.Second)
		panic(r)
	}
}

// FlushSentry sends what is queued; call it before os.Exit.
func FlushSentry() {
	if sentryOn.Load() {
		sentry.Flush(2 * time.Second)
	}
}
