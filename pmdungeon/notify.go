package pmdungeon

// A port of handlers/notifhandler.py, mail/discord_bot.py, mail/plain.py and mail/type.py.
// Discord is used over its REST API (no gateway session): user names are resolved through the
// guild member search of every guild the bot is in.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/smtp"
	"net/textproto"
	"net/url"
	"os"
	"strings"
	"time"
	"wwfc/common"
)

var (
	discordToken   = os.Getenv("PMD_DISCORD_TOKEN")
	discordChannel = os.Getenv("PMD_DISCORD_CHANNEL_ID")
	smtpServer     = os.Getenv("PMD_SMTP_SERVER") // host:port, STARTTLS
	smtpUser       = os.Getenv("PMD_SMTP_USER")
	smtpPass       = os.Getenv("PMD_SMTP_PASSWORD")
	discordBase    = "https://discord.com/api/v10"
	emailTransco   = strings.NewReplacer("@wii.com", "@rc24.xyz")
)

const (
	profileUnknown = iota
	profileEmail
	profileDiscord
)

func intoParts(name string) (int, string) {
	switch {
	case name == "":
		return profileUnknown, name
	case strings.HasPrefix(name, "&discord&"):
		return profileDiscord, name[9:]
	case strings.Contains(name, "@"):
		return profileEmail, emailTransco.Replace(name)
	}
	return profileUnknown, name
}

func notify(fn func()) {
	defer func() {
		if e := recover(); e != nil {
			msg := fmt.Sprint(e)
			if a, ok := e.(abortError); ok {
				msg = a.msg
			}
			reportError(nil, "notification: "+msg)
		}
	}()
	fn()
}

func logErr(what string, err error) {
	if err != nil {
		reportError(nil, what+": "+err.Error())
	}
}

// --- Discord ---

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type discordEmbedT struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Color       int          `json:"color"`
	Fields      []embedField `json:"fields,omitempty"`
}

func (e *discordEmbedT) field(name, value string, inline bool) {
	e.Fields = append(e.Fields, embedField{name, value, inline})
}

func (e *discordEmbedT) mail(title, message string, lang int64) {
	if title != "" {
		e.field("Title", makePretty(title, lang), false)
	}
	if message != "" {
		e.field("Message", makePretty(message, lang), false)
	}
}

func discordAPI(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, discordBase+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+discordToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("discord %s %s: %s %s", method, path, resp.Status, data)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// discordUser resolves a user ID or user name to a user ID ("" when not found).
func discordUser(ctx context.Context, nameOrID string) string {
	if nameOrID == "" {
		return ""
	}
	var u struct{ ID string }
	if discordAPI(ctx, "GET", "/users/"+url.PathEscape(nameOrID), nil, &u) == nil && u.ID != "" {
		return u.ID
	}
	var guilds []struct{ ID string }
	if logErr2(discordAPI(ctx, "GET", "/users/@me/guilds", nil, &guilds)) {
		return ""
	}
	for _, g := range guilds {
		var members []struct {
			User struct{ ID, Username string }
		}
		if logErr2(discordAPI(ctx, "GET", "/guilds/"+g.ID+"/members/search?limit=1000&query="+url.QueryEscape(nameOrID), nil, &members)) {
			continue
		}
		for _, m := range members {
			if m.User.Username == nameOrID {
				return m.User.ID
			}
		}
	}
	return ""
}

func logErr2(err error) bool {
	logErr("discord", err)
	return err != nil
}

func discordDM(ctx context.Context, userID string, msg map[string]any) error {
	var ch struct{ ID string }
	if err := discordAPI(ctx, "POST", "/users/@me/channels", map[string]string{"recipient_id": userID}, &ch); err != nil {
		return err
	}
	return discordAPI(ctx, "POST", "/channels/"+ch.ID+"/messages", msg, nil)
}

func discordEmbed(e discordEmbedT) map[string]any {
	return map[string]any{"embeds": []discordEmbedT{e}}
}

func discordCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

// --- e-mail ---

func sendSMTP(to, subject string, body [][2]string) error {
	var lines []string
	for _, c := range body {
		if c[0] == "" {
			lines = append(lines, c[1])
		} else {
			lines = append(lines, c[0]+": "+c[1])
		}
	}
	var part bytes.Buffer
	mw := multipart.NewWriter(&part)
	pw, _ := mw.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {`text/plain; charset="utf-8"`},
		"Content-Transfer-Encoding": {"8bit"},
	})
	_, _ = io.WriteString(pw, strings.Join(lines, "\n"))
	_ = mw.Close()
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid email header")
	}
	msg := "Content-Type: multipart/alternative; boundary=\"" + mw.Boundary() + "\"\r\nMIME-Version: 1.0\r\n" +
		"Subject: " + subject + "\r\nFrom: pelipper@pokewii.net\r\nTo: " + to + "\r\n\r\n" + part.String()
	host, _, _ := strings.Cut(smtpServer, ":")
	return smtp.SendMail(smtpServer, smtp.PlainAuth("", smtpUser, smtpPass, host), smtpUser, []string{to}, []byte(msg))
}

func mailBody(head string, fields [][2]string, title, message string, lang int64) [][2]string {
	body := append([][2]string{{"", head}}, fields...)
	if title != "" {
		body = append(body, [2]string{"Title", makePretty(title, lang)})
	}
	if message != "" {
		body = append(body, [2]string{"Message", makePretty(message, lang)})
	}
	return body
}

// SendMail sends a plain text message from this server's notification address, for the other packages that write
// to players. A Wii address is delivered through rc24.xyz.
func SendMail(to, subject string, lines []string) error {
	if smtpUser == "" {
		return errors.New("e-mail is not set up (PMD_SMTP_SERVER, PMD_SMTP_USER, PMD_SMTP_PASSWORD)")
	}
	body := make([][2]string, len(lines))
	for i, line := range lines {
		body[i] = [2]string{"", line}
	}
	return sendSMTP(emailTransco.Replace(to), subject, body)
}

// --- notification flows ---

// sendSignupCode reports whether the code went out. A Discord failure is reported as not sent;
// an e-mail failure aborts the request, as in the original.
func sendSignupCode(email, code string) bool {
	if common.BadWiiAddress(email) {
		return false
	}
	ty, id := intoParts(email)
	switch {
	case ty == profileDiscord && discordToken != "":
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		uid := discordUser(ctx, id)
		if uid == "" {
			log.Print("Failed to find user: " + id)
			return false
		}
		err := discordDM(ctx, uid, map[string]any{"content": "Welcome to the Pelipper notification service!\n\nYour sign-up code is: " + code})
		logErr("signup code", err)
		return err == nil
	case ty == profileEmail && smtpUser != "":
		if err := sendSMTP(id, "Welcome to Pelippe", [][2]string{{"", "Welcome to the Pelipper notification servic"}, {"", "Your sign-up code is " + code}}); err != nil {
			abort(err.Error())
		}
		return true
	}
	return false
}

func mention(ctx context.Context, nameOrID, fallback string) string {
	if uid := discordUser(ctx, nameOrID); uid != "" {
		return "<@" + uid + ">"
	}
	return fallback
}

func discordName(email string) string {
	if ty, id := intoParts(email); ty == profileDiscord {
		return id
	}
	return ""
}

func sendRescueNotifications(c Conn, prf, rq Rec) {
	ctx, cancel := discordCtx()
	defer cancel()
	lang := prf.I("lang")
	team, title, message := rq.S("team"), rq.S("title"), rq.S("message")
	rescued := discordName(pyStr(prf["email"]))
	floor, code := formatFloor(c, rq.I("dungeon"), rq.I("floor")), formatRescueCode(rq.I("rid"))
	if discordToken != "" && !truthy(rq["private"]) && discordChannel != "" {
		e := discordEmbedT{Title: "New SOS Mail", Description: mention(ctx, rescued, "Team "+team) + " requested a rescue!", Color: 0xFF0000}
		e.field("Team Name", team, false)
		e.field("Dungeon", floor, false)
		e.field("Rescue Number", code, false)
		e.mail(title, message, lang)
		logErr("sos global", discordAPI(ctx, "POST", "/channels/"+discordChannel+"/messages", discordEmbed(e), nil))
	}
	include := []KV{{"flags", []int64{0x20000, 0x20000 | 0x40000, 0x20000 | 0x80000, 0x20000 | 0x40000 | 0x80000}}}
	if truthy(rq["private"]) {
		include = append(include, KV{"pid", friendIDs(c, prf.I("pid"))})
	}
	for _, rescuer := range c.Get(Profile, Query{Include: include}) {
		if rescuer["pid"] == prf["pid"] {
			continue
		}
		switch ty, id := intoParts(pyStr(rescuer["email"])); {
		case ty == profileDiscord && discordToken != "":
			uid := discordUser(ctx, id)
			if uid == "" {
				log.Print("Failed to find user: " + id)
				continue
			}
			desc := "You've received an SOS Mail from " + mention(ctx, rescued, "Team "+team) + "!"
			e := discordEmbedT{Title: "New SOS Mail", Description: desc, Color: 0x00FF00}
			e.field("Team Name", team, false)
			e.field("Dungeon", floor, false)
			e.field("Rescue Number", code, false)
			e.mail(title, message, lang)
			logErr("sos", discordDM(ctx, uid, discordEmbed(e)))
		case ty == profileEmail && smtpUser != "":
			body := mailBody("You've received an SOS Mail from Team "+team+"!", [][2]string{{"Team Name", team}, {"Dungeon", floor}, {"Rescue Number", code}}, title, message, lang)
			logErr("Failed delivering SOS notification", sendSMTP(id, "New SOS Mail", body))
		}
	}
}

func sendAOKNotifications(c Conn, prf, rq, aok Rec) {
	rescuedPrf := c.First(Profile, KV{"pid", rq["pid"]})
	if rescuedPrf == nil {
		return
	}
	ctx, cancel := discordCtx()
	defer cancel()
	lang := prf.I("lang")
	rescuerName := discordName(pyStr(prf["email"]))
	rescuedTy, rescuedID := intoParts(pyStr(rescuedPrf["email"]))
	rescuedName := discordName(pyStr(rescuedPrf["email"]))
	rqTeam, aokTeam, title, message := rq.S("team"), aok.S("team"), aok.S("title"), aok.S("message")
	floor, code := formatFloor(c, rq.I("dungeon"), rq.I("floor")), formatRescueCode(rq.I("rid"))
	fields := func(e *discordEmbedT) {
		e.field("Rescued Team", rqTeam, true)
		e.field("Rescuer", aokTeam, true)
		e.field("Dungeon", floor, true)
		e.field("Rescue Number", code, true)
		e.mail(title, message, lang)
	}
	if discordToken != "" && !truthy(rq["private"]) && discordChannel != "" {
		desc := mention(ctx, rescuerName, "Team "+aokTeam) + " has rescued " + mention(ctx, rescuedName, "Team "+rqTeam) + "!"
		e := discordEmbedT{Title: "New A-OK Mail", Description: desc, Color: 0x00FF00}
		fields(&e)
		logErr("aok global", discordAPI(ctx, "POST", "/channels/"+discordChannel+"/messages", discordEmbed(e), nil))
	}
	if rescuedPrf.I("flags")&0x40000 == 0 {
		return
	}
	switch {
	case rescuedTy == profileDiscord && discordToken != "":
		uid := discordUser(ctx, rescuedID)
		if uid == "" {
			log.Print("Failed to find user: " + rescuedID)
			return
		}
		e := discordEmbedT{Title: "New A-OK Mail", Description: "You've received an A-OK Mail from " + mention(ctx, rescuerName, "Team "+aokTeam) + "!", Color: 0x00FF00}
		fields(&e)
		logErr("aok", discordDM(ctx, uid, discordEmbed(e)))
	case rescuedTy == profileEmail && smtpUser != "":
		body := mailBody("You've received an A-OK Mail from Team "+aokTeam+"!", [][2]string{{"Rescued Team", rqTeam}, {"Rescuer", aokTeam}, {"Dungeon", floor}, {"Rescue Number", code}}, title, message, lang)
		logErr("aok mail", sendSMTP(rescuedID, "New A-OK Mail", body))
	}
}

func sendThankYouNotifications(c Conn, prf, aok, thk Rec) {
	rescuer := c.First(Profile, KV{"pid", aok["rescuerpid"]})
	if rescuer == nil || rescuer.I("flags")&0x80000 == 0 {
		return
	}
	lang, title, message := prf.I("lang"), thk.S("title"), thk.S("message")
	switch ty, id := intoParts(pyStr(rescuer["email"])); {
	case ty == profileDiscord && discordToken != "":
		ctx, cancel := discordCtx()
		defer cancel()
		uid := discordUser(ctx, id)
		if uid == "" {
			log.Print("Failed to find user: " + id) // the name stays in the local log
			logErr("thank-you", errors.New("failed to find user"))
			return
		}
		e := discordEmbedT{Title: "New Thank-You Mail", Description: "You've received a Thank-You Mail!", Color: 0x0000FF}
		e.mail(title, message, lang)
		logErr("thank-you", discordDM(ctx, uid, discordEmbed(e)))
	case ty == profileEmail && smtpUser != "":
		logErr("thank-you mail", sendSMTP(id, "New Thank-You Mail", mailBody("You've received a Thank-You Mail!", nil, title, message, lang)))
	}
}
