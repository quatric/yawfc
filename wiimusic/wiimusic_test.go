package wiimusic

import (
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v4/stdlib"
)

// bitWriter builds recorded moves for made-up clips.
type bitWriter struct {
	b []byte
	n int
}

func (w *bitWriter) put(v, n int) {
	for n--; n >= 0; n-- {
		if w.n%8 == 0 {
			w.b = append(w.b, 0)
		}
		w.b[w.n/8] |= byte(v>>n&1) << (7 - w.n%8)
		w.n++
	}
}

// makeClip builds a small clip: one Mii on the piano and a Tute on bass, playing "Twinkle, Twinkle, Little Star".
func makeClip(end int, change func(r []byte)) []byte {
	be := binary.BigEndian
	d := make([]byte, clipSize)
	copy(d, "MCL.")
	r := d[8:]
	be.PutUint32(r[8:], 20)
	r[0x10], r[0x11] = 2, 1
	be.PutUint64(r[0x18:], uint64(366*86400)*60750000)
	for i := range 6 {
		be.PutUint32(r[trackAt+i*trackSize+0x2880:], 1)
		r[trackAt+i*trackSize+0x2884] = 0xFF
		r[trackAt+i*trackSize+0x2885] = 0xFF
		be.PutUint32(r[jacketAt+0x90+i*4:], 0xFFFFFFFF)
	}
	mel := r[trackAt:]
	be.PutUint32(mel[0x2880:], 0)
	mel[0x2884] = 0
	name := utf16Text("Ana <b>")
	copy(mel[0xC:], name)
	mii := mel[0x22:]
	be.PutUint16(mii, 0x800A|5<<10|17<<5)
	copy(mii[2:], name)
	copy(mii[0x18:], []byte{0x81, 0x28, 0x78, 0x66, 0xC2, 0xD3, 0x18, 0x69})
	copy(mel, mii[0x18:0x20])
	copy(mii[0x36:], utf16Text("Maker"))
	var w bitWriter
	abs := func(t, kind int) { w.put(0, 2); w.put(t, 15); w.put(1, kind+1) }
	abs(1, 7)
	w.put(1234, 32)
	w.put(1, 4)
	w.put(0, 6)
	for i := range 20 {
		abs(384+i*48, 1)
		w.put(0, 2)
		w.put(64, 7)
		w.put(0, 4)
	}
	abs(end, 6)
	w.put(0, 17)
	copy(mel[0x7C:], w.b)
	be.PutUint32(r[trackAt+3*trackSize+0x287C:], 1)
	if change != nil {
		change(r)
	}
	be.PutUint32(r, crc32.ChecksumIEEE(r[4:]))
	be.PutUint32(d[4:], crc32.ChecksumIEEE(r))
	return d
}

func TestParse(t *testing.T) {
	c, err := parseClip(makeClip(3600, nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Song.Title != "Twinkle, Twinkle, Little Star" || len(c.Parts) != 2 || c.Parts[0].Player != "Ana <b>" || c.Parts[1].Player != "Bob Tute" || c.Parts[1].Name != "Upright Bass" {
		t.Errorf("parsed %+v", c)
	}
	if !strings.Contains(c.Band, "Ana <b>") || c.Created.Year() != 2001 {
		t.Errorf("band %q, created %v", c.Band, c.Created)
	}
	for name, d := range map[string][]byte{
		"short song": makeClip(2000, nil), "long song": makeClip(9000, nil), "unknown song": makeClip(3600, func(r []byte) { r[11] = 90 }),
		"unknown cover": makeClip(3600, func(r []byte) { r[0xFD39] = 40 }), "unknown stage": makeClip(3600, func(r []byte) { r[0x13] = 30 }),
	} {
		if _, err := parseClip(d); err == nil {
			t.Error(name, "was accepted")
		}
	}
	d := makeClip(3600, nil)
	d[500]++
	if _, err := parseClip(d); err == nil {
		t.Error("damaged clip was accepted")
	}
}

func TestYaz(t *testing.T) {
	d := makeClip(3600, nil)
	back, err := unyaz(yaz1(d))
	if err != nil || string(back) != string(d) {
		t.Fatal("round trip failed", err)
	}
	z := yaz1(d)
	for i := range len(z) {
		_, _ = unyaz(z[:i]) // must not panic
	}
}

// Nothing that identifies a console or a person may survive cleaning.
func TestCleanClip(t *testing.T) {
	d := makeClip(3600, func(r []byte) { copy(r[0x624:], []byte{0x81, 0x25, 0xA9, 0x08, 0xC2, 0xD3, 0x18, 0x69}) })
	out := cleanClip(d)
	for name, v := range map[string]string{"console ID": "\xC2\xD3\x18\x69", "Mii ID": "\x81\x28\x78\x66", "creator": string(utf16Text("Maker"))} {
		if !strings.Contains(string(d), v) || strings.Contains(string(out), v) {
			t.Error(name, "is still in the clip")
		}
	}
	if b := binary.BigEndian.Uint16(out[8+trackAt+0x22:]); b&0x3FE0 != 0 || b&0x1F != 0x0A {
		t.Errorf("birthday bits left: %04x", b)
	}
	a, _ := parseClip(d)
	b, err := parseClip(out)
	if err != nil || a.Band != b.Band || a.Parts[0].Player != b.Parts[0].Player {
		t.Error("cleaning changed the clip:", err)
	}
}

func TestBandNames(t *testing.T) {
	five := make([]part, 5)
	for i := range five {
		five[i] = part{Player: string(rune('A' + i)), leader: byte(i)}
	}
	if got := bandName(five, 0); got != "The A Quintet" {
		t.Error(got)
	}
	for n := 1; n <= 6; n++ {
		for seed := range uint32(200) {
			l := append(append([]part{}, five...), part{Player: "F", leader: 254})[:n]
			if got := bandName(l, seed*7919); got == "" || strings.Contains(got, "%") || !strings.Contains(got, "A") {
				t.Fatalf("%d players, seed %d: %q", n, seed, got)
			}
		}
	}
}

func TestGameRegion(t *testing.T) {
	for id, ok := range map[string]bool{"1-52363445-3031": true, "1-52363450-3031": true, "1-5236344A-3031": true, "1-5236344b-3031": true,
		"1-52363445-3032": false, "1-574D5845-3031": false, "1-4D444945-3031": false, "": false} {
		if _, err := gameRegion(id); (err == nil) != ok {
			t.Errorf("%q: %v", id, err)
		}
	}
}

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("WIIMUSIC_TEST_DSN")
	if dsn == "" {
		t.Skip("WIIMUSIC_TEST_DSN not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("DROP TABLE IF EXISTS wiimusic_songs, wiimusic_friends"); err != nil {
		t.Fatal(err)
	}
	s, err := openStore(db)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const ours, theirs = "1111222233334444", "5555666677778888"

func rawMail(headers, body string) string {
	return "Content-Type: text/plain\n\nDate: 01 Jan 2027 20:33:27 -0000\nFrom: w" + theirs + "@rc24.xyz\nTo: w" + ours + "@rc24.xyz\n" + headers + "MIME-Version: 1.0\n" + body
}

func clipMailBody(d []byte) string {
	return "Content-Type: multipart/mixed;\n boundary=\"Boundary-NWC24-03FB3E110001A\"\n\n--Boundary-NWC24-03FB3E110001A\nContent-Type: text/plain; charset=us-ascii\nContent-Transfer-Encoding: 7bit\n\n\n" +
		"--Boundary-NWC24-03FB3E110001A\nContent-Type: application/octet-stream;\n name=a0000026.dat\nContent-Transfer-Encoding: base64\nContent-Disposition: attachment;\n filename=a0000026.dat\n\n" +
		wrap64(yaz1(d)) + "\n\n--Boundary-NWC24-03FB3E110001A--\n"
}

// A whole round: mail comes in, songs are stored once and announced, and songs go out.
func TestMail(t *testing.T) {
	s := testStore(t)
	dataDir = t.TempDir()
	miiServer = "http://127.0.0.1:1" // no pictures in tests
	resent := makeClip(3600, func(r []byte) { r[0xFC55], r[0xFD43], r[7] = 9, 7, 3 })
	inbox := []string{
		"Content-Type: text/plain\n\nThis part is ignored.\n", "Content-Type: text/plain\n\ncd=100\nmsg=Success.\nmailnum=6\n",
		rawMail("Subject: X\nX-Wii-AppId: 1-52363445-3031\nX-Wii-Cmd: 00080100\n", "Content-Type: text/plain; charset=us-ascii\n\n\n"),
		rawMail("Subject: C\nX-Wii-AppId: 1-52363445-3031\n", clipMailBody(makeClip(3600, nil))),
		rawMail("Subject: C\nX-Wii-AppId: 1-52363445-3031\n", clipMailBody(resent)),
		rawMail("Subject: C\nX-Wii-AppId: 1-52363445-3032\n", clipMailBody(makeClip(3700, nil))),
		rawMail("Subject: C\nX-Wii-AppId: 1-52363445-3031\n", clipMailBody(makeClip(9000, nil))),
		rawMail("Subject: WC24 Cmd Message\nX-Wii-AppId: 0-00000001-0001\nX-Wii-Cmd: 80010001\n", "Content-Type: text/plain; charset=us-ascii\n\n\n"),
		rawMail("Subject: WC24 Cmd Message\nX-Wii-AppId: 0-00000001-0001\nX-Wii-Cmd: 80010002\n", "Content-Type: text/plain; charset=us-ascii\n\n\n"),
	}
	var sent []string
	deleted := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(8 << 20)
		switch r.URL.Path {
		case "/receive.cgi":
			reply := "--BOUND\r\n" + strings.ReplaceAll(strings.Join(inbox, "\n--BOUND\n"), "\n", "\r\n") + "\r\n--BOUND--\r\n"
			if deleted != "" {
				reply = "--BOUND\r\n" + strings.ReplaceAll(strings.Join(inbox[:2], "\n--BOUND\n"), "\n", "\r\n") + "\r\n--BOUND--\r\n"
			}
			_, _ = io.WriteString(w, reply)
		case "/delete.cgi":
			deleted = r.FormValue("delnum")
			_, _ = io.WriteString(w, "cd=100\n")
		case "/send.cgi":
			out := "cd=100\nmsg=Success.\n"
			for i := 1; r.FormValue(fmt.Sprintf("m%d", i)) != ""; i++ {
				m := r.FormValue(fmt.Sprintf("m%d", i))
				if strings.Count(m, "\n") != strings.Count(m, "\r\n") || strings.Count(m, "\r") != strings.Count(m, "\r\n") {
					t.Error("a mail has line ends other than CRLF")
				}
				sent = append(sent, m)
				out += fmt.Sprintf("cd%d=100\nmsg%d=Success.\n", i, i)
			}
			_, _ = io.WriteString(w, out)
		}
	}))
	defer srv.Close()
	_ = os.WriteFile(dataDir+"/gift.bin", []byte("design"), 0o600)
	var told []int
	m := &mailer{number: ours, password: "pw", server: srv.URL, domain: "rc24.xyz", store: s}
	m.announce = func(e *Entry) (string, error) {
		if len(told) == 0 {
			told = append(told, -1)
			return "", errors.New("webhook down")
		}
		told = append(told, e.ID)
		return "77", nil
	}
	if n, err := m.Poll(); err != nil || n != 7 {
		t.Fatal("poll:", n, err)
	}
	if deleted != "7" {
		t.Error("deleted", deleted)
	}
	l, err := s.query("")
	if err != nil || len(l) != 1 {
		t.Fatalf("%d songs, %v", len(l), err)
	}
	if len(sent) != 3 || !strings.Contains(strings.Join(sent, ""), "X-Wii-Cmd: 00080100") || !strings.Contains(strings.Join(sent, ""), "80010001") {
		t.Errorf("answers: %q", sent)
	}
	// The same song came twice, so it was added once: one letter, naming it once.
	var letters []string
	for _, x := range sent {
		if strings.Contains(x, "application/x-wii-msgboard") {
			letters = append(letters, x)
		}
	}
	if len(letters) != 1 || !strings.Contains(letters[0], "RCPT TO: w"+theirs) {
		t.Error(len(letters), "receipts")
	}
	if n := strings.Count(receiptText([]string{"a", "b"}), "\n* "); n != 2 {
		t.Error("receipt lines", n)
	}
	sent = nil
	m.added = map[string][]string{}
	if err := m.receive(yaz1(makeClip(3600, nil)), theirs, 'E'); err != nil {
		t.Error(err)
	}
	if m.sendReceipts(); len(m.added) != 0 || len(sent) != 0 {
		t.Error("a receipt for a song the site already had")
	}
	if _, err := m.Poll(); err != nil || len(told) != 2 || told[1] != l[0].ID {
		t.Error("announced", told, err)
	}
	if left, _ := os.ReadDir(dataDir + "/mail/new"); len(left) != 0 {
		t.Error(len(left), "mails left over")
	}
	if kept, _ := os.ReadDir(dataDir + "/mail/refused"); len(kept) != 2 {
		t.Error(len(kept), "mails refused, want 2")
	}

	if l, err = s.query(""); err != nil || l[0].Post != "77" {
		t.Error("post not remembered", err)
	}

	// What goes out must read back as the same song.
	sent = nil
	if err := m.SendSong(theirs, l[0]); err != nil || len(sent) != 1 {
		t.Fatal("send:", len(sent), err)
	}
	if !strings.Contains(sent[0], "RCPT TO: w"+theirs+"@rc24.xyz\r\nDATA\r\n") || strings.Contains(strings.ReplaceAll(sent[0], "\r\n", ""), "\n") {
		t.Error("bad envelope", sent[0][:200])
	}
	file := regexp.MustCompile(`(?s)filename=a0000026.dat\r\n\r\n(.*?)\r\n\r\n--`).FindStringSubmatch(sent[0])
	b, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(file[1], "\r\n", ""))
	if err != nil {
		t.Fatal(err)
	}
	d, err := unyaz(b)
	if err != nil {
		t.Fatal(err)
	}
	if c, err := parseClip(d); err != nil || c.Band != l[0].Band {
		t.Error("sent clip doesn't read back:", err)
	}
}

func TestPages(t *testing.T) {
	c, err := parseClip(makeClip(3600, nil))
	if err != nil {
		t.Fatal(err)
	}
	songCache.list, songCache.at = []*Entry{{clip: c, ID: 7, Received: time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC), File: yaz1(makeClip(3600, nil))}}, time.Now()
	get := func(method, path string, form url.Values) (int, string) {
		r := httptest.NewRequest(method, "https://wiimusic.quatricsoftware.com"+path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		serve(w, r)
		return w.Code, w.Body.String()
	}
	for path, want := range map[string]string{"/": "Twinkle", "/songs/": "Ana &lt;b&gt;", "/songs/7/": "song-data", "/connect/": "95.217.72.119", "/sitemap.xml": "/songs/7/",
		"/llms.txt": "Twinkle", "/robots.txt": "Sitemap", "/assets/player.js": "midi", "/data/catalog.json": "Piano", "/songs/7/clip.yaz": "Yaz1"} {
		if code, body := get("GET", path, nil); code != 200 || !strings.Contains(body, want) || strings.Contains(body, "Ana <b>") && path != "/llms.txt" {
			t.Error(path, code, len(body))
		}
	}
	for path, want := range map[string]int{"/assets/avatar.png": 200, "/songs/8/": 404, "/nope": 404, "/songs/7": 301, "/admin/": 404, "/data/songs/../catalog.json": 404, "/data/mail/new": 404} {
		if code, _ := get("GET", path, nil); code != want {
			t.Error(path, code, "want", want)
		}
	}
	if code, _ := get("POST", "/songs/7/send", url.Values{"number": {"123"}}); code != 400 {
		t.Error("short number:", code)
	}
	if code, _ := get("POST", "/songs/7/send", url.Values{"number": {theirs}}); code != 503 {
		t.Error("mail off:", code)
	}
}

// Runs the site on real clips to look at in a browser: WIIMUSIC_SERVE is the address, WIIMUSIC_CLIPS a folder of .yaz.
func TestServe(t *testing.T) {
	addr := os.Getenv("WIIMUSIC_SERVE")
	if addr == "" {
		t.Skip("WIIMUSIC_SERVE not set")
	}
	dataDir = os.Getenv("WIIMUSIC_DATA")
	files, _ := os.ReadDir(os.Getenv("WIIMUSIC_CLIPS"))
	songCache.list, songCache.at = nil, time.Now()
	for _, f := range files {
		b, _ := os.ReadFile(os.Getenv("WIIMUSIC_CLIPS") + "/" + f.Name())
		d, err := unyaz(b)
		if err != nil {
			continue
		}
		c, err := parseClip(d)
		if err != nil {
			t.Log(f.Name(), err)
			continue
		}
		songCache.list = append(songCache.list, &Entry{clip: c, ID: len(songCache.list) + 1, Received: time.Now(), Region: 'E', File: yaz1(cleanClip(d))})
	}
	t.Fatal(http.ListenAndServe(addr, Handler()))
}

// Posting a song again must remove its earlier post.
func TestWebhook(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.String())
		if r.Method == http.MethodPost && !strings.Contains(string(b), SiteURL+"/assets/avatar.png") {
			t.Error("no icon")
		}
		_, _ = io.WriteString(w, `{"id":"5"}`)
	}))
	defer srv.Close()
	c, err := parseClip(makeClip(3600, nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"", "4"} {
		if id, err := webhook(srv.URL + "/hook")(&Entry{clip: c, ID: 1, Post: old}); id != "5" || err != nil {
			t.Error(id, err)
		}
	}
	if got := strings.Join(calls, ","); got != "POST /hook?wait=true,DELETE /hook/messages/4,POST /hook?wait=true" {
		t.Error(got)
	}
}
