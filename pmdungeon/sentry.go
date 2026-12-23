package pmdungeon

import (
	"regexp"

	"github.com/getsentry/sentry-go"
)

// initSentry starts error reporting without anything that identifies a player, like the main server's
// logging.SentryConfig: no user or request data, and error text only after scrubSentryText.
func initSentry(opts sentry.ClientOptions) error {
	opts.BeforeSend = func(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
		event.User = sentry.User{}
		event.Request = nil
		event.Message = scrubSentryText(event.Message)
		for i := range event.Exception {
			event.Exception[i].Value = scrubSentryText(event.Exception[i].Value)
		}
		for k, v := range event.Tags {
			event.Tags[k] = scrubSentryText(v)
		}
		return event
	}
	client, err := sentry.NewClient(opts)
	if err != nil {
		return err
	}
	// A hub of its own: the main server reports to another project.
	scope := sentry.NewScope()
	scope.SetTag("process", "pmdungeon")
	sentryHub = sentry.NewHub(client, scope)
	return nil
}

var sentryHub *sentry.Hub

var sentryScrubs = []struct {
	re   *regexp.Regexp
	with string
}{
	// Discord API paths: a sign-up holds a user name or ID
	{regexp.MustCompile(`([?&]query=)[^\s&"]*`), "${1}<name>"},
	{regexp.MustCompile(`(/users/)[^\s/?"@][^\s/?"]*`), "${1}<name>"},
	// mail servers repeat the recipient in their errors
	{regexp.MustCompile(`[^\s<>"'(),:;/]+@[^\s<>"'(),:;/]+`), "<email>"},
	// the database driver repeats a value it cannot store
	{regexp.MustCompile(`(?s)\bcannot convert .+ to `), "cannot convert <value> to "},
	{regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}(?::\d+)?\b`), "<ip>"},
	{regexp.MustCompile(`\[[0-9A-Fa-f]*:[0-9A-Fa-f]*:[0-9A-Fa-f:.]*(?:%\w+)?\](?::\d+)?`), "<ip>"},
	// profile, user and rescue numbers
	{regexp.MustCompile(`\b\d{5,}\b`), "<n>"},
}

// scrubSentryText replaces what identifies a player or a connection, which also makes the text the same for every
// player so it groups into one issue.
func scrubSentryText(s string) string {
	for _, sc := range sentryScrubs {
		s = sc.re.ReplaceAllString(s, sc.with)
	}
	return s
}
