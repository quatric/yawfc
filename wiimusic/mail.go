package wiimusic

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"wwfc/logging"
)

const module = "WIIMUSIC"

// mailer talks to WiiLink's mail server as a Wii.
type mailer struct {
	number, password string
	server           string // base URL of the mail server's scripts
	domain           string
	store            *Store
	announce         func(*Entry) (post string, err error)
	added            map[string][]string // the songs each Wii added in this round
	lock             sync.Mutex
}

var (
	wiiAddress = regexp.MustCompile(`(?i)\bw(\d{16})@`)
	wiiNumber  = regexp.MustCompile(`^\d{16}$`)
	resultCode = regexp.MustCompile(`(?m)^cd\d*=(\d+)`)
	gameID     = regexp.MustCompile(`^\d-([0-9A-Fa-f]{8})-([0-9A-Fa-f]{4})`)
)

func (m *mailer) address(number string) string { return "w" + number + "@" + m.domain }

func (m *mailer) post(script string, fields [][2]string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for _, f := range fields {
		p, err := w.CreatePart(map[string][]string{"Content-Disposition": {`form-data; name="` + f[0] + `"`}, "Content-Type": {"text/plain; charset=utf-8"}})
		if err != nil {
			return "", err
		}
		_, _ = io.WriteString(p, f[1])
	}
	_ = w.Close()
	c := http.Client{Timeout: 90 * time.Second}
	r, err := c.Post(m.server+"/"+script+".cgi", w.FormDataContentType(), &body)
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	if err == nil && r.StatusCode != http.StatusOK {
		err = fmt.Errorf("%s: %s", script, r.Status)
	}
	return string(b), err
}

// send hands mails to the server. It fails unless the server takes every one.
func (m *mailer) send(mails ...string) error {
	fields := [][2]string{{"mlid", "mlid=w" + m.number + "\r\npasswd=" + m.password}}
	for i, t := range mails {
		fields = append(fields, [2]string{fmt.Sprintf("m%d", i+1), strings.ReplaceAll(strings.ReplaceAll(t, "\r\n", "\n"), "\n", "\r\n")})
	}
	reply, err := m.post("send", fields)
	if err != nil {
		return err
	}
	codes := resultCode.FindAllStringSubmatch(reply, -1)
	if len(codes) <= len(mails) {
		return errors.New("the mail server gave no result")
	}
	for _, c := range codes {
		if c[1] != "100" {
			return errors.New("the mail server refused the message with code " + c[1])
		}
	}
	return nil
}

func wrap64(b []byte) string {
	s := base64.StdEncoding.EncodeToString(b)
	var out strings.Builder
	for len(s) > 76 {
		out.WriteString(s[:76] + "\n")
		s = s[76:]
	}
	return out.String() + s
}

func (m *mailer) head(to string) string {
	from := m.address(m.number)
	to = m.address(to)
	return "MAIL FROM: " + from + "\nRCPT TO: " + to + "\nDATA\nFrom: " + from + "\nTo: " + to + "\n"
}

func (m *mailer) withFile(to, headers, boundary, text, kind, name string, file []byte) string {
	return m.head(to) + headers + "MIME-Version: 1.0\nContent-Type: multipart/mixed;\n boundary=\"" + boundary + "\"\n\n--" + boundary +
		"\n" + text + "\n--" + boundary + "\nContent-Type: " + kind + ";\n name=" + name +
		"\nContent-Transfer-Encoding: base64\nContent-Disposition: attachment;\n filename=" + name + "\n\n" + wrap64(file) + "\n\n--" + boundary + "--"
}

const plainText = "Content-Type: text/plain; charset=us-ascii\nContent-Transfer-Encoding: 7bit\n\n"

func (m *mailer) friendRequest(to string) string {
	return m.withFile(to, "Subject: WC24 Cmd Message\nX-Wii-AppId: 0-00000001-0001\nX-Wii-Cmd: 80010001\n",
		"Boundary-NWC24-03BEF87900066", plainText+"WC24 Cmd Message\n", "application/octet-stream", "a0000102.dat", make([]byte, 128))
}

func appID(region byte) string { return fmt.Sprintf("1-523634%02X-3031", region) }

// hello is what Wii Music sends a friend to say it has the game too.
func (m *mailer) hello(to string, region byte) string {
	return m.head(to) + "Subject: X\nX-Wii-AppId: " + appID(region) + "\nX-Wii-Cmd: 00080100\nMIME-Version: 1.0\n" + plainText
}

// clipMail is a clip as the game mails it.
func (m *mailer) clipMail(to string, region byte, file []byte) string {
	return m.withFile(to, "Subject: C\nX-Wii-AppId: "+appID(region)+"\n", "Boundary-NWC24-03FB3E110001A", plainText, "application/octet-stream", "a0000026.dat", file)
}

func utf16Text(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s)) {
		b = binary.BigEndian.AppendUint16(b, u)
	}
	return b
}

// letter is a gift letter for the Message Board. The layout is DoujinSoft's.
func (m *mailer) letter(to, text string, design []byte) string {
	return m.withFile(to, "X-Wii-AppId: 2-354E4541-4142\nX-Wii-Cmd: 00042019\nX-Wii-AltName: "+base64.StdEncoding.EncodeToString(utf16Text("Wii Music"))+"\nX-Wii-MB-NoReply: -\n",
		"Boundary-NWC24-03BF040F00005", "Content-Type: text/plain; charset=utf-16be\nContent-Transfer-Encoding: base64\n\n"+wrap64(utf16Text(text))+"\n",
		"application/x-wii-msgboard", "a0000009.wii", design)
}

// receiptText tells a player which of their songs are new on the site.
func receiptText(songs []string) string {
	return "Thank you for sharing!\n\nWe added your music to the\nWii Music song site:\n\n* " + strings.Join(songs, "\n* ") + "\n\nwiimusic.quatricsoftware.com"
}

// SendSong mails a song to a Wii. No letter goes with it: the game has its own notice for a song that arrives.
func (m *mailer) SendSong(to string, e *Entry) error {
	region, known := m.store.Region(to)
	var mails []string
	if !known {
		mails = append(mails, m.friendRequest(to))
	}
	mails = append(mails, m.clipMail(to, region, e.File))
	if err := m.send(mails...); err != nil {
		return err
	}
	if !known {
		return m.store.requested(to)
	}
	return nil
}

// Befriend sends a friend request.
func (m *mailer) Befriend(to string) error {
	if err := m.send(m.friendRequest(to)); err != nil {
		return err
	}
	return m.store.requested(to)
}

// splitInbox cuts a receive reply into mails. Its first line is the separator.
func splitInbox(reply string) []string {
	reply = strings.ReplaceAll(reply, "\r\n", "\n")
	sep, _, _ := strings.Cut(reply, "\n")
	sep = strings.TrimSpace(sep)
	if !strings.HasPrefix(sep, "--") {
		return nil
	}
	var out []string
	for _, p := range strings.Split("\n"+reply, "\n"+sep)[1:] {
		if strings.HasPrefix(p, "--") {
			break
		}
		// Each part has a line or two of its own before the mail's headers.
		p = strings.TrimLeft(p, "\n")
		if h, rest, ok := strings.Cut(p, "\n\n"); ok && !strings.Contains(strings.ToLower("\n"+h), "\nfrom:") {
			p = rest
		}
		if strings.Contains(strings.ToLower("\n"+p), "\nfrom:") {
			out = append(out, strings.TrimLeft(p, "\n"))
		}
	}
	return out
}

// Poll collects new mail. The server hands each mail out once, so it goes to disk before anything else, and one
// that can't be handled yet stays there for the next poll.
func (m *mailer) Poll() (int, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	reply, err := m.post("receive", [][2]string{{"mlid", "w" + m.number}, {"passwd", m.password}, {"maxsize", "20000000"}})
	if err != nil {
		return 0, err
	}
	if c := resultCode.FindStringSubmatch(reply); c != nil && c[1] != "100" {
		return 0, errors.New("the mail server refused the sign-in with code " + c[1])
	}
	mails, spool := splitInbox(reply), filepath.Join(dataDir, "mail", "new")
	if err := os.MkdirAll(spool, 0o700); err != nil {
		return 0, err
	}
	for _, t := range mails {
		sum := sha256.Sum256([]byte(t))
		if err := os.WriteFile(filepath.Join(spool, hex.EncodeToString(sum[:])+".eml"), []byte(t), 0o600); err != nil {
			return 0, err
		}
	}
	if len(mails) > 0 {
		if _, err := m.post("delete", [][2]string{{"mlid", "w" + m.number}, {"passwd", m.password}, {"delnum", fmt.Sprint(len(mails))}}); err != nil {
			logging.Warn(module, "Deleting collected mail:", err)
		}
	}
	m.added = map[string][]string{}
	m.handleSpool(spool)
	m.sendReceipts()
	m.announceNew()
	return len(mails), nil
}

func (m *mailer) handleSpool(spool string) {
	files, _ := filepath.Glob(filepath.Join(spool, "*.eml"))
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err == nil {
			err = m.handle(b)
		}
		var bad badMail
		switch {
		case errors.As(err, &bad):
			logging.Notice(module, "Turned away a mail:", err)
			_ = os.MkdirAll(filepath.Join(spool, "..", "refused"), 0o700)
			_ = os.Rename(f, filepath.Join(spool, "..", "refused", filepath.Base(f)))
		case err != nil:
			logging.Error(module, "Keeping a mail for later:", err)
		default:
			_ = os.Remove(f)
		}
	}
	// Refused mails are kept a while in case the site was wrong about them.
	old, _ := filepath.Glob(filepath.Join(spool, "..", "refused", "*.eml"))
	for _, f := range old {
		if st, err := os.Stat(f); err == nil && time.Since(st.ModTime()) > 90*24*time.Hour {
			_ = os.Remove(f)
		}
	}
}

// badMail is a mail that will never be accepted.
type badMail struct{ error }

func refuse(format string, a ...any) error { return badMail{fmt.Errorf(format, a...)} }

func (m *mailer) handle(raw []byte) error {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return refuse("unreadable mail: %w", err)
	}
	from := wiiAddress.FindStringSubmatch(msg.Header.Get("From"))
	if from == nil {
		return refuse("not from a Wii")
	}
	sender := from[1]
	if sender == m.number {
		return nil
	}
	if strings.Contains(msg.Header.Get("Subject"), "WC24 Cmd Message") {
		// 80010001 asks to be friends and 80010002 accepts our own request. Answering the second would never end.
		cmd := strings.TrimSpace(msg.Header.Get("X-Wii-Cmd"))
		if cmd == "80010001" {
			return m.Befriend(sender)
		}
		return nil
	}
	region, err := gameRegion(msg.Header.Get("X-Wii-AppId"))
	if err != nil {
		return err
	}
	if err := m.store.seen(sender, region); err != nil {
		return err
	}
	if strings.TrimSpace(msg.Header.Get("X-Wii-Cmd")) == "00080100" {
		return m.send(m.hello(sender, region))
	}
	file, err := attachment(msg)
	if err != nil {
		return err
	}
	return m.receive(file, sender, region)
}

// gameRegion checks that a mail comes from the retail game. Modified discs give themselves another ID.
func gameRegion(app string) (byte, error) {
	g := gameID.FindStringSubmatch(strings.TrimSpace(app))
	if g == nil {
		return 0, refuse("no game ID")
	}
	id, _ := hex.DecodeString(g[1] + g[2])
	if string(id[:3]) != "R64" || string(id[4:]) != "01" || !bytes.ContainsRune([]byte("EPJK"), rune(id[3])) {
		return 0, refuse("sent by %q, not Wii Music", id)
	}
	return id[3], nil
}

func attachment(msg *mail.Message) ([]byte, error) {
	kind, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(kind, "multipart/") {
		return nil, refuse("no attachment")
	}
	r := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := r.NextRawPart()
		if err != nil {
			return nil, refuse("no clip attached")
		}
		if t, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type")); t != "application/octet-stream" {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(p, 1<<20))
		if err != nil {
			return nil, refuse("cut-off attachment: %w", err)
		}
		b = bytes.Map(func(r rune) rune {
			if r == '\r' || r == '\n' || r == ' ' {
				return -1
			}
			return r
		}, b)
		file, err := base64.StdEncoding.DecodeString(string(b))
		if err != nil {
			return nil, refuse("bad attachment: %w", err)
		}
		return file, nil
	}
}

func (m *mailer) receive(file []byte, sender string, region byte) error {
	d, err := unyaz(file)
	if err != nil {
		return refuse("%w", err)
	}
	c, err := parseClip(d)
	if err != nil {
		return refuse("%w", err)
	}
	id, err := m.store.Add(c, yaz1(cleanClip(d)), sender, region)
	if err == nil && id == 0 {
		logging.Notice(module, "Already have", c.Song.Title, "by", c.Band)
	} else if err == nil {
		logging.Notice(module, "New song", id, c.Song.Title, "by", c.Band)
		m.added[sender] = append(m.added[sender], c.Song.Title+"\n  by "+c.Band)
	}
	return err
}

// sendReceipts writes to each Wii whose songs were added this round: one letter for all of them.
func (m *mailer) sendReceipts() {
	design, err := os.ReadFile(filepath.Join(dataDir, "gift.bin"))
	if err != nil {
		return
	}
	for to, songs := range m.added {
		if err := m.send(m.letter(to, receiptText(songs), design)); err != nil {
			logging.Warn(module, "Sending a receipt:", err)
		} else {
			logging.Notice(module, "Sent a receipt for", len(songs), "new songs")
		}
	}
}

// announceNew reports songs not reported yet, so one that fails is tried again next time.
func (m *mailer) announceNew() {
	if m.announce == nil {
		return
	}
	l, err := m.store.query("WHERE NOT announced AND NOT hidden ORDER BY id LIMIT 10")
	if err != nil {
		logging.Error(module, "Finding new songs:", err)
		return
	}
	for _, e := range l {
		e.warm()
		post, err := m.announce(e)
		if err != nil {
			logging.Warn(module, "Announcing song", e.ID, "failed:", err)
			return
		}
		if err := m.store.announced(e.ID, post); err != nil {
			logging.Error(module, "Marking song", e.ID, "announced:", err)
			return
		}
		time.Sleep(time.Second)
	}
}

func webhook(address string) func(*Entry) (string, error) {
	if address == "" {
		return nil
	}
	return func(e *Entry) (string, error) {
		// A song posted before is being posted afresh, so its old post goes first.
		if e.Post != "" {
			q, err := http.NewRequest(http.MethodDelete, address+"/messages/"+e.Post, nil)
			if err != nil {
				return "", errors.New("bad webhook address")
			}
			r, err := webClient.Do(q)
			if err != nil {
				return "", errors.New("no answer from Discord")
			}
			_ = r.Body.Close()
			if r.StatusCode >= 300 && r.StatusCode != http.StatusNotFound {
				return "", errors.New("could not remove the old post: " + r.Status)
			}
		}
		var who strings.Builder
		for _, p := range e.Parts {
			fmt.Fprintf(&who, "**%s** on %s\n", discordText(p.Player), p.Name)
		}
		body, _ := json.Marshal(map[string]any{
			"username": "Wii Music", "avatar_url": SiteURL + "/assets/avatar.png?v=" + assetVersions["avatar.png"], "allowed_mentions": map[string]any{"parse": []string{}},
			"embeds": []any{map[string]any{"title": e.Song.Title, "url": SiteURL + e.Path(), "description": "by **" + discordText(e.Band) + "**",
				"color": 0xFBB42F, "timestamp": e.Received.UTC().Format(time.RFC3339), "image": map[string]string{"url": SiteURL + e.Path() + "cover.jpg?v=" + artVersion},
				"fields": []any{map[string]any{"name": "Players", "value": who.String()}, map[string]any{"name": "Stage", "value": e.Stage, "inline": true}}}},
		})
		r, err := webClient.Post(address+"?wait=true", "application/json", bytes.NewReader(body))
		if err != nil {
			return "", errors.New("no answer from Discord") // the error itself would print the address
		}
		defer func() { _ = r.Body.Close() }()
		if r.StatusCode >= 300 {
			return "", errors.New("unexpected answer from Discord: " + r.Status)
		}
		var post struct{ ID string }
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&post)
		return post.ID, nil
	}
}

var discordSpecial = regexp.MustCompile("([\\\\*_~`|>\\[\\]()#@<:-])")

func discordText(s string) string { return discordSpecial.ReplaceAllString(s, `\$1`) }
