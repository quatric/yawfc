package pmdungeon

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
)

type outbox struct {
	sync.Mutex
	sent []string
}

func (o *outbox) add(s string) { o.Lock(); defer o.Unlock(); o.sent = append(o.sent, s) }

// take returns what was sent since the last call, sorted.
func (o *outbox) take() string {
	o.Lock()
	defer o.Unlock()
	sort.Strings(o.sent)
	s := strings.Join(o.sent, " | ")
	o.sent = nil
	return s
}

// fakeSMTP accepts mail on localhost and records "mail <recipient> <subject>".
func fakeSMTP(t *testing.T, o *outbox) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				say := func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
				say("220 fake")
				to, data, subject := "", false, ""
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimRight(line, "\r\n")
					switch {
					case data && line == ".":
						data = false
						o.add("mail " + to + " " + subject)
						say("250 ok")
					case data:
						if s, ok := strings.CutPrefix(line, "Subject: "); ok {
							subject = s
						}
					case strings.HasPrefix(line, "EHLO"):
						say("250-fake\r\n250 AUTH PLAIN")
					case strings.HasPrefix(line, "AUTH"):
						say("235 ok")
					case strings.HasPrefix(line, "RCPT TO:"):
						to = strings.Trim(line[8:], "<> ")
						say("250 ok")
					case line == "DATA":
						data = true
						say("354 go")
					case line == "QUIT":
						say("221 bye")
						return
					default:
						say("250 ok")
					}
				}
			}()
		}
	}()
	return l.Addr().String()
}

// fakeDiscord knows one user, "friend" (ID 42), and records each message as "discord <channel> <title or text>".
func fakeDiscord(t *testing.T, o *outbox) string {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bot token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.URL.Path == "/users/@me/guilds":
			_, _ = io.WriteString(w, `[{"id":"1"}]`)
		case r.URL.Path == "/guilds/1/members/search":
			_, _ = io.WriteString(w, `[{"user":{"id":"42","username":"friend"}}]`)
		case r.URL.Path == "/users/@me/channels":
			_, _ = io.WriteString(w, `{"id":"dm42"}`)
		case strings.HasSuffix(r.URL.Path, "/messages"):
			var m struct {
				Content string
				Embeds  []discordEmbedT
			}
			_ = json.NewDecoder(r.Body).Decode(&m)
			what, _, _ := strings.Cut(m.Content, "!")
			if len(m.Embeds) > 0 {
				what = m.Embeds[0].Title
			}
			o.add("discord " + strings.Split(r.URL.Path, "/")[2] + " " + what)
			_, _ = io.WriteString(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(s.Close)
	return s.URL
}

// Needs a PostgreSQL database whose "pmdungeon" schema may be dropped.
func TestNotifications(t *testing.T) {
	dsn := os.Getenv("PMD_TEST_DSN")
	if dsn == "" {
		t.Skip("PMD_TEST_DSN not set")
	}
	if err := openDB(dsn); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP SCHEMA IF EXISTS pmdungeon CASCADE"); err != nil {
		t.Fatal(err)
	}
	if err := initDB(); err != nil {
		t.Fatal(err)
	}

	o := &outbox{}
	old := []string{discordBase, discordToken, discordChannel, smtpServer, smtpUser, smtpPass}
	t.Cleanup(func() {
		discordBase, discordToken, discordChannel, smtpServer, smtpUser, smtpPass = old[0], old[1], old[2], old[3], old[4], old[5]
	})
	discordBase, discordToken, discordChannel = fakeDiscord(t, o), "token", "feed"
	smtpServer, smtpUser, smtpPass = fakeSMTP(t, o), "sender@example.invalid", "secret"

	want := func(what, expected string) {
		t.Helper()
		if got := o.take(); got != expected {
			t.Errorf("%s: sent %q, want %q", what, got, expected)
		}
	}

	if !sendSignupCode("&discord&friend", "123") || !sendSignupCode("a@example.invalid", "456") {
		t.Fatal("sign-up code reported as not sent")
	}
	want("sign-up", "discord dm42 Welcome to the Pelipper notification service | mail a@example.invalid Welcome to Pelippe")

	c := Conn{}
	profile := func(pid int64, email string) Rec {
		p := Profile.New()
		p["pid"], p["email"], p["flags"] = pid, email, int64(0x20000|0x40000|0x80000)
		c.Insert(Ins{Profile, p})
		return p
	}
	sender := profile(1, "a@example.invalid")
	rescuer := profile(2, "&discord&friend")
	profile(3, "b@example.invalid")

	rq := RescueRequest.New()
	rq["pid"], rq["rid"], rq["team"] = int64(1), int64(7), "Team"
	sendRescueNotifications(c, sender, rq)
	want("SOS", "discord dm42 New SOS Mail | discord feed New SOS Mail | mail b@example.invalid New SOS Mail")

	aok := RescueAOK.New()
	aok["rid"], aok["rescuerpid"], aok["team"] = int64(7), int64(2), "Helpers"
	sendAOKNotifications(c, rescuer, rq, aok)
	want("A-OK", "discord feed New A-OK Mail | mail a@example.invalid New A-OK Mail")

	thanks := RescueThanks.New()
	thanks["rid"] = int64(7)
	sendThankYouNotifications(c, sender, aok, thanks)
	want("thank-you", "discord dm42 New Thank-You Mail")
}
