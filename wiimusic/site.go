package wiimusic

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

const (
	SiteURL  = "https://wiimusic.quatricsoftware.com"
	siteName = "Wii Music Songs"
)

//go:embed web
var web embed.FS

// artVersion goes up when covers, portraits or the files under /data/ change, so that nobody is shown an old one.
const artVersion = "6"

// assetVersions changes an asset's address whenever its contents change.
var assetVersions = func() map[string]string {
	out := map[string]string{}
	files, _ := web.ReadDir("web/assets")
	for _, f := range files {
		b, _ := web.ReadFile("web/assets/" + f.Name())
		sum := sha256.Sum256(b)
		out[f.Name()] = hex.EncodeToString(sum[:4])
	}
	return out
}()

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"asset": func(name string) string { return "/assets/" + name + "?v=" + assetVersions[name] },
	"art":   func() string { return "?v=" + artVersion },
	"number": func(s string) string {
		if len(s) != 16 {
			return s
		}
		return s[:4] + " " + s[4:8] + " " + s[8:12] + " " + s[12:]
	},
	"iso":  func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	"day":  func(t time.Time) string { return t.UTC().Format("January 2, 2006") },
	"bpm":  func(f float64) int { return int(f + 0.5) },
	"plus": func(a, b int) int { return a + b },
}).ParseFS(web, "web/t/*.html"))

// service is set by Start. Without it the pages show no songs.
var service struct {
	store *Store
	mail  *mailer
	admin [2]string
}

// Start opens the song tables and, with a Wii number in config.xml, checks for mail every hour.
func Start(config common.Config) {
	db, err := database.OpenSQL(config)
	if err == nil {
		err = start(db, config)
	}
	if err != nil {
		logging.Error(module, "Starting:", err)
	}
}

func start(db *sql.DB, config common.Config) error {
	store, err := openStore(db)
	if err != nil {
		return err
	}
	service.store = store
	service.admin = [2]string{config.WiiMusicAdminUser, config.WiiMusicAdminPassword}
	number := strings.TrimLeft(config.WiiMusicNumber, "wW")
	if !wiiNumber.MatchString(number) || config.WiiMusicPassword == "" {
		logging.Notice(module, "No Wii number in config.xml, so no mail")
		return nil
	}
	m := &mailer{number: number, password: config.WiiMusicPassword, server: "http://mtw.rc24.xyz/cgi-bin", domain: "rc24.xyz",
		store: store, announce: webhook(config.WiiMusicWebhook)}
	service.mail = m
	go func() {
		for wait := time.Minute; ; wait = time.Hour {
			time.Sleep(wait)
			if n, err := m.Poll(); err != nil {
				logging.Warn(module, "Checking mail:", err)
			} else if n > 0 {
				logging.Notice(module, "Collected", n, "mails")
				forgetSongs()
			}
		}
	}()
	return nil
}

// songs lists every visible song, newest first. The list is kept for a short while.
var songCache struct {
	sync.Mutex
	at   time.Time
	list []*Entry
}

func forgetSongs() {
	songCache.Lock()
	songCache.at = time.Time{}
	songCache.Unlock()
}

func songs() ([]*Entry, error) {
	songCache.Lock()
	defer songCache.Unlock()
	if service.store == nil || time.Since(songCache.at) < time.Minute {
		return songCache.list, nil
	}
	l, err := service.store.query("WHERE NOT hidden ORDER BY id DESC")
	if err == nil {
		songCache.list, songCache.at = l, time.Now()
	}
	return l, err
}

type page struct {
	Path, Title, Desc, Image, ImageAlt string
	NoIndex                            bool
	JSONLD                             []template.HTML
	Number                             string
	Data                               any
	URL, Site                          string
}

func ld(v any) template.HTML {
	b, _ := json.Marshal(v) // Marshal escapes <, > and &, so the block can't be closed early
	return template.HTML(`<script type="application/ld+json">` + string(b) + `</script>`)
}

func render(w http.ResponseWriter, status int, name string, p page) {
	p.URL, p.Site = SiteURL+p.Path, siteName
	if p.Image == "" {
		p.Image, p.ImageAlt = SiteURL+"/assets/og.jpg", "The Wii Music band playing under colorful stars and notes"
	}
	if service.mail != nil {
		p.Number = service.mail.number
	}
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, name+".html", p); err != nil {
		logging.Error(module, "Rendering", name+":", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write(out.Bytes())
}

func notFound(w http.ResponseWriter) {
	render(w, http.StatusNotFound, "message", page{Path: "/404", Title: "Page not found", Desc: "There's nothing at this address. The song may have been removed.", NoIndex: true})
}

// Handler serves the site.
func Handler() http.Handler { return http.HandlerFunc(serve) }

var (
	songPath = regexp.MustCompile(`^/songs/(\d{1,9})/(.*)$`)
	dataPath = regexp.MustCompile(`^/data/((?:songs|instruments)/\d{1,2}\.bin|patterns\.bin)$`)
)

func serve(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if r.Method == http.MethodPost {
		servePost(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case strings.HasPrefix(p, "/fonts/"):
		serveFont(w, r, strings.TrimPrefix(p, "/fonts/"))
		return
	case strings.HasPrefix(p, "/assets/"):
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFileFS(w, r, web, "web"+p)
		return
	case p == "/favicon.ico":
		http.ServeFileFS(w, r, web, "web/assets/icon.png")
		return
	case p == "/data/catalog.json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(catalogJSON)
		return
	case dataPath.MatchString(p):
		w.Header().Set("Cache-Control", "public, max-age=604800")
		http.ServeFile(w, r, filepath.Join(dataDir, filepath.FromSlash(strings.TrimPrefix(p, "/data/"))))
		return
	case strings.HasPrefix(p, "/admin"):
		serveAdmin(w, r)
		return
	case p == "/robots.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin/\n\nSitemap: %s/sitemap.xml\n", SiteURL)
		return
	}
	list, err := songs()
	if err != nil {
		logging.Error(module, "Listing songs:", err)
		http.Error(w, "The songs are unavailable right now.", http.StatusServiceUnavailable)
		return
	}
	switch {
	case p == "/":
		home(w, list)
	case p == "/songs/":
		library(w, list)
	case p == "/connect/":
		connect(w)
	case p == "/songs" || p == "/connect" || songPath.MatchString(p+"/") && !songPath.MatchString(p):
		http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
	case p == "/sitemap.xml":
		sitemap(w, list)
	case p == "/llms.txt":
		llms(w, list)
	default:
		if g := songPath.FindStringSubmatch(p); g != nil {
			for _, e := range list {
				if strconv.Itoa(e.ID) == g[1] {
					serveSong(w, r, e, g[2])
					return
				}
			}
		}
		notFound(w)
	}
}

// Questions for the home page, also given to search engines.
var faq = [][2]string{
	{"Does Wii Music still work online?", "Yes. Nintendo ended WiiConnect24 in 2013, but WiiLink runs a replacement mail service, so Wii Music can send and receive videos again."},
	{"How do I add my song to this site?", "Connect your Wii with WiiLink, add the site's Wii number to your address book, then send a video to it from Wii Music. Songs are collected every hour."},
	{"Can I get a song from the site in my copy of Wii Music?", "Yes. Open the song, enter your Wii number and the song is mailed to your Wii. Wii Music tells you when it has arrived."},
	{"How can a Wii Music video play in a browser?", "A video is a record of every move each player made, not sound. This site reads those moves, follows the game's own rules to work out the notes, and plays them with the game's instruments."},
	{"Are songs from modified copies of the game accepted?", "No. Custom songs need a modified disc to play, so the site only keeps videos that any copy of Wii Music can show."},
}

func home(w http.ResponseWriter, list []*Entry) {
	var qa []any
	for _, f := range faq {
		qa = append(qa, map[string]any{"@type": "Question", "name": f[0], "acceptedAnswer": map[string]any{"@type": "Answer", "text": f[1]}})
	}
	render(w, http.StatusOK, "home", page{Path: "/", Title: "Wii Music Songs: Play and Share Videos From Your Wii",
		Desc:   "Listen to songs recorded in Wii Music, right in your browser. Mute parts, save them as MIDI, send them to your own Wii, and share yours by Wii mail.",
		JSONLD: []template.HTML{ld(map[string]any{"@context": "https://schema.org", "@type": "WebSite", "name": siteName, "url": SiteURL + "/", "inLanguage": "en"}), ld(map[string]any{"@context": "https://schema.org", "@type": "FAQPage", "mainEntity": qa})},
		Data:   map[string]any{"Songs": list[:min(len(list), 8)], "Total": len(list), "FAQ": faq}})
}

func library(w http.ResponseWriter, list []*Entry) {
	var items []any
	for i, e := range list[:min(len(list), 100)] {
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "url": SiteURL + e.Path(), "name": e.Song.Title + " by " + e.Band})
	}
	render(w, http.StatusOK, "library", page{Path: "/songs/", Title: "All Wii Music Songs", Desc: fmt.Sprintf("Browse all %d songs players have shared from Wii Music, with the band, the instruments and the cover of each.", len(list)),
		JSONLD: []template.HTML{ld(map[string]any{"@context": "https://schema.org", "@type": "ItemList", "itemListElement": items})}, Data: list})
}

func connect(w http.ResponseWriter) {
	steps := []any{}
	for _, s := range []string{"Set your Wii's DNS to 95.217.72.119", "Start Wii Music with a Wiimmfi patcher", "Install WiiLink and register your Wii number", "Add each other as Wii friends", "Send a video from Wii Music"} {
		steps = append(steps, map[string]any{"@type": "HowToStep", "name": s})
	}
	render(w, http.StatusOK, "connect", page{Path: "/connect/", Title: "Connect Your Wii to Wii Music Songs", Desc: "Get Wii Music online again with WiiLink, add this site as a Wii friend, and send your videos by Wii mail.",
		JSONLD: []template.HTML{ld(map[string]any{"@context": "https://schema.org", "@type": "HowTo", "name": "Share Wii Music videos online", "step": steps})}})
}

func serveSong(w http.ResponseWriter, r *http.Request, e *Entry, rest string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	switch {
	case rest == "":
		length := e.seconds()
		img := SiteURL + e.Path() + "cover.jpg?v=" + artVersion
		var who []any
		for _, p := range e.Parts {
			who = append(who, map[string]any{"@type": "PerformanceRole", "roleName": p.Name, "member": map[string]any{"@type": "Person", "name": p.Player}})
		}
		render(w, http.StatusOK, "song", page{Path: e.Path(), Title: e.Song.Title + " by " + e.Band, Desc: e.Summary() + " Play it here, mute parts or save it as MIDI.",
			Image: img, ImageAlt: "Cover of " + e.Song.Title + " by " + e.Band, Data: e,
			JSONLD: []template.HTML{ld(map[string]any{"@context": "https://schema.org", "@type": "MusicRecording", "name": e.Song.Title, "url": SiteURL + e.Path(), "image": img,
				"duration": fmt.Sprintf("PT%dM%dS", length/60, length%60), "datePublished": e.Received.UTC().Format(time.RFC3339),
				"byArtist": map[string]any{"@type": "MusicGroup", "name": e.Band, "member": who}})}})
	case rest == "cover.jpg":
		b, err := e.cover(e.coverKey())
		if err != nil {
			logging.Warn(module, "Cover of", e.ID, ":", err)
			http.Error(w, "no cover", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(b)
	case rest == "clip.yaz":
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="wii-music-`+strconv.Itoa(e.ID)+`.yaz"`)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(e.File)
	case strings.HasPrefix(rest, "player-") && strings.HasSuffix(rest, ".png"):
		for _, p := range e.Parts {
			if rest == fmt.Sprintf("player-%d.png", p.Role) {
				b, err := p.face()
				if err != nil {
					http.Error(w, "no picture", http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "public, max-age=86400")
				_, _ = w.Write(b)
				return
			}
		}
		notFound(w)
	default:
		notFound(w)
	}
}

func (c *clip) seconds() int {
	return int(float64(c.Song.Beats*ticksBeat+c.Song.Intro) / ticksBeat * 60 / c.BPM)
}

// PlayerData is what the page's player needs to know.
func (e *Entry) PlayerData() map[string]any {
	tutes := [6]int{255, 255, 255, 255, 255, 255}
	for _, p := range e.Parts {
		if p.Tute {
			tutes[p.Role] = p.Instrument
		}
	}
	return map[string]any{"song": e.Song.ID, "title": e.Song.Title, "band": e.Band, "bpm": e.BPM, "beatsPerBar": e.Song.BeatsPerBar,
		"length": e.Song.Beats*ticksBeat + e.Song.Intro, "tutes": tutes, "parts": e.Parts, "version": artVersion, "engine": "/assets/engine.wasm?v=" + assetVersions["engine.wasm"]}
}

func sitemap(w http.ResponseWriter, list []*Entry) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">` + "\n")
	for _, p := range []string{"/", "/songs/", "/connect/"} {
		b.WriteString("<url><loc>" + SiteURL + p + "</loc></url>\n")
	}
	for _, e := range list {
		u := SiteURL + e.Path()
		b.WriteString("<url><loc>" + u + "</loc><lastmod>" + e.Received.UTC().Format(time.RFC3339) + "</lastmod><image:image><image:loc>" + u + "cover.jpg?v=" + artVersion + "</image:loc></image:image></url>\n")
	}
	_, _ = w.Write([]byte(b.String() + "</urlset>\n"))
}

func llms(w http.ResponseWriter, list []*Entry) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	var b strings.Builder
	b.WriteString("# " + siteName + "\n\n> Songs recorded in Wii Music (Nintendo, 2008) and shared by players over Wii mail. Each song plays in the browser with the game's own instruments and can be mailed to another Wii.\n\n")
	b.WriteString("- [All songs](" + SiteURL + "/songs/)\n- [Connect a Wii](" + SiteURL + "/connect/): DNS 95.217.72.119, a Wiimmfi patcher, and WiiLink with a registered Wii number\n\n## Questions\n\n")
	for _, f := range faq {
		b.WriteString("### " + f[0] + "\n\n" + f[1] + "\n\n")
	}
	b.WriteString("## Songs\n\n")
	for _, e := range list[:min(len(list), 500)] {
		b.WriteString("- [" + plain(e.Song.Title+" by "+e.Band) + "](" + SiteURL + e.Path() + "): " + plain(e.Players()) + "\n")
	}
	_, _ = w.Write([]byte(b.String()))
}

func plain(s string) string { return strings.NewReplacer("[", "(", "]", ")").Replace(s) }

// ---- forms ----

// limiter counts recent uses of the forms, which send mail to other people's consoles.
type limiter struct {
	sync.Mutex
	used map[string][]time.Time
}

var limits = limiter{used: map[string][]time.Time{}}

func (l *limiter) allow(key string, most int, window time.Duration) bool {
	l.Lock()
	defer l.Unlock()
	if len(l.used) > 20000 {
		clear(l.used)
	}
	var keep []time.Time
	for _, t := range l.used[key] {
		if time.Since(t) < window {
			keep = append(keep, t)
		}
	}
	ok := len(keep) < most
	if ok {
		keep = append(keep, time.Now())
	}
	l.used[key] = keep
	return ok
}

func visitor(r *http.Request) string {
	if common.IsInternalIP(r.RemoteAddr) { // only the proxy in front may say who is asking
		if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
			return ip
		}
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			return strings.TrimSpace(fwd[strings.LastIndexByte(fwd, ',')+1:])
		}
	}
	return common.HostOf(r.RemoteAddr)
}

func servePost(w http.ResponseWriter, r *http.Request) {
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			http.Error(w, "wrong origin", http.StatusForbidden)
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if strings.HasPrefix(r.URL.Path, "/admin") {
		serveAdmin(w, r)
		return
	}
	say := func(status int, title, text string) {
		if strings.Contains(r.Header.Get("Accept"), "application/json") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": status == http.StatusOK, "title": title, "text": text})
			return
		}
		render(w, status, "message", page{Path: r.URL.Path, Title: title, Desc: text, NoIndex: true})
	}
	g := songPath.FindStringSubmatch(r.URL.Path)
	befriend := r.URL.Path == "/connect/"
	if !befriend && (g == nil || g[2] != "send") {
		notFound(w)
		return
	}
	number := strings.Map(func(c rune) rune {
		if c >= '0' && c <= '9' {
			return c
		}
		return -1
	}, r.PostFormValue("number"))
	if !wiiNumber.MatchString(number) {
		say(http.StatusBadRequest, "Check the Wii number", "A Wii number has 16 digits. You'll find it in your Wii's address book.")
		return
	}
	m := service.mail
	if m == nil {
		say(http.StatusServiceUnavailable, "Mail is off", "The site can't send Wii mail right now. Try again later.")
		return
	}
	if number == m.number {
		say(http.StatusBadRequest, "That's the site's number", "Enter your own Wii's number here. The site's number goes in your address book.")
		return
	}
	if !limits.allow("ip "+visitor(r), 20, time.Hour) || !limits.allow("to "+number, 10, time.Hour) || !limits.allow("all", 300, time.Hour) {
		say(http.StatusTooManyRequests, "That's a lot of mail", "Wait an hour, then try again.")
		return
	}
	if befriend {
		if err := m.Befriend(number); err != nil {
			logging.Warn(module, "Friend request:", err)
			say(http.StatusBadGateway, "The request didn't go through", "WiiLink's mail service didn't take it. Try again in a few minutes.")
			return
		}
		say(http.StatusOK, "Friend request sent", "It reaches your Wii with its next mail check. Add the site's number too if you haven't yet.")
		return
	}
	list, _ := songs()
	for _, e := range list {
		if strconv.Itoa(e.ID) != g[1] {
			continue
		}
		if err := m.SendSong(number, e); err != nil {
			logging.Warn(module, "Sending song", e.ID, ":", err)
			say(http.StatusBadGateway, "The song didn't go through", "WiiLink's mail service didn't take it. Try again in a few minutes.")
			return
		}
		text := "Give the Wii a while to collect its mail, then start Wii Music to watch the video."
		if _, known := m.store.Region(number); !known {
			text = "Your Wii and the site need to be friends first, so a friend request is on its way too."
		}
		say(http.StatusOK, "Song sent", text)
		return
	}
	notFound(w)
}

func serveAdmin(w http.ResponseWriter, r *http.Request) {
	u, p, _ := r.BasicAuth()
	if service.store == nil || service.admin[0] == "" || service.admin[1] == "" {
		notFound(w)
		return
	}
	if subtle.ConstantTimeCompare([]byte(u), []byte(service.admin[0]))&subtle.ConstantTimeCompare([]byte(p), []byte(service.admin[1])) != 1 {
		if u != "" && !limits.allow("admin "+visitor(r), 10, time.Hour) {
			http.Error(w, "too many tries", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("WWW-Authenticate", `Basic realm="Wii Music Songs"`)
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodPost {
		id, err := strconv.Atoi(r.PostFormValue("id"))
		if err == nil {
			err = service.store.Hide(id, r.PostFormValue("hide") == "1")
		}
		if err != nil {
			http.Error(w, "couldn't change that song", http.StatusBadRequest)
			return
		}
		forgetSongs()
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
		return
	}
	list, err := service.store.query("ORDER BY id DESC")
	if err != nil {
		http.Error(w, "the songs are unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	render(w, http.StatusOK, "admin", page{Path: "/admin/", Title: "Manage songs", Desc: "Hide songs or show them again.", NoIndex: true, Data: list})
}

func init() {
	if d := os.Getenv("WIIMUSIC_DATA"); d != "" {
		dataDir = d
	}
}

// The typeface, FOT-Rodin NTLG Pro, is licensed, so it is not in the repository: tools/build_fonts.py makes the two
// subsets and the server keeps them in the data folder.

var fontName = regexp.MustCompile(`^rodin-(B|EB)\.woff2$`)

func serveFont(w http.ResponseWriter, r *http.Request, name string) {
	if !fontName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, filepath.Join(dataDir, "fonts", name))
}
