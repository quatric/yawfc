// Package jwtb serves the Jam with the Band song site (jwtb.yawfc.com): Nintendo's songs and the songs players
// upload, with a page per song, a sitemap and llms.txt. It is part of wwfc, so the lists are always current.
package jwtb

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"wwfc/api"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

const (
	SiteURL  = "https://jwtb.yawfc.com"
	siteName = "Jam with the Band Songs"
	gameName = "Jam with the Band"
)

//go:embed web
var web embed.FS

// LaunchAt is when the site opens: 11:00 AM on Saturday 19 December 2026 in US Central time (CST, UTC-6), the same instant as
// site/src/data/launch.js. Until then every page answers with a countdown (503, so search engines come back later); the
// moderator page, the API and the assets stay up. The zero time means the site is open. Now is replaceable for tests.
var (
	LaunchAt = time.Date(2026, time.December, 19, 11, 0, 0, 0, time.FixedZone("CST", -6*60*60))
	Now      = time.Now
)

// Songs and RemoveSong are variables so tests can replace them.
var (
	Songs      = func() ([]database.SakeSong, error) { return api.ListSongs("newest", 1000, 0) }
	RemoveSong = api.RemoveSong
	// AdminLogin is the user and password for /admin/ from config.xml; blank turns the page off.
	AdminLogin = func() (string, string) { c := common.GetConfig(); return c.JWTBAdminUser, c.JWTBAdminPassword }
)

var faq = [][2]string{
	{"Which songs are on this site?", "Every song the revived online service for Jam with the Band offers: the songs Nintendo made available for the game, and the songs players have uploaded since."},
	{"Is this Nintendo's site?", "No. This is a fan-run site. The songs come from YAWFC (yawfc.com), a fan-run replacement for Nintendo Wi-Fi Connection, which Nintendo shut down on 20 May 2014. YAWFC revives this game's online song sharing."},
	{"Which version of the game works?", "The European and American versions of Jam with the Band for the Nintendo DS (also called Daigasso! Band Brothers DX in Japan) are supported. The Japanese version has not been confirmed yet."},
	{"How do I get a song into my game?", "Connect your game to YAWFC, then open the game's online song list and download it from there. The game lists the same songs as this site."},
	{"Can I upload my own song?", "Yes. Songs you upload from the game appear here after the game sends them, with the name and creator you gave them."},
}

type song struct {
	database.SakeSong
	Date    string
	Stamp   int64
	Stars   string
	Display string
}

func toSong(s database.SakeSong) song {
	v := song{SakeSong: s, Date: s.Created.Format("2 Jan 2006"), Stamp: s.Created.Unix(), Display: strings.TrimSpace(s.Name)}
	if v.Display == "" {
		v.Display = "Song " + strconv.Itoa(int(s.ID))
	}
	v.Creator = strings.TrimSpace(s.Creator)
	if s.Ratings > 0 {
		plural := "s"
		if s.Ratings == 1 {
			plural = ""
		}
		v.Stars = fmt.Sprintf("%.1f / 5 from %d rating%s", s.Average, s.Ratings, plural)
	}
	return v
}

var (
	cacheMu   sync.Mutex
	cached    []song
	cachedAt  time.Time
	cacheTime = 30 * time.Second
)

func allSongs() ([]song, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if cached != nil && time.Since(cachedAt) < cacheTime {
		return cached, nil
	}
	rows, err := Songs()
	if err != nil {
		return nil, err
	}
	cached = make([]song, len(rows))
	for i, r := range rows {
		cached[i] = toSong(r)
	}
	cachedAt = time.Now()
	return cached, nil
}

func dropCache() {
	cacheMu.Lock()
	cached = nil
	cacheMu.Unlock()
}

type layout struct {
	Path, Title, Desc string
	Body              template.HTML
	JSONLD            []template.HTML
	Script, NoIndex   bool
	URL, SiteName     string
}

func ldJSON(v any) template.HTML {
	b, _ := json.Marshal(v) // json escapes <, > and & so the value cannot close the script tag
	return template.HTML(`<script type="application/ld+json">` + string(b) + `</script>`)
}

// The page templates are written in jwtb-site (Astro) and built into web/t as Go html/template files.
var tmpl = func() *template.Template {
	t := template.New("").Funcs(template.FuncMap{"sub": func(a, b int) int { return a - b }})
	files, err := fs.Glob(web, "web/t/*.html")
	if err != nil || len(files) == 0 {
		panic("jwtb: no templates in web/t, run `npm run build` in jwtb-site")
	}
	for _, f := range files {
		src, err := fs.ReadFile(web, f)
		if err != nil {
			panic(err)
		}
		if _, err := t.New(strings.TrimSuffix(path.Base(f), ".html")).Parse(string(src)); err != nil {
			panic("jwtb: " + f + ": " + err.Error())
		}
	}
	return t
}()

func render(w http.ResponseWriter, status int, p layout, name string, data any) {
	var body strings.Builder
	if err := tmpl.ExecuteTemplate(&body, name, data); err != nil {
		logging.Error("JWTB", "Rendering", name+":", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	p.Body = template.HTML(body.String())
	p.URL, p.SiteName = SiteURL+p.Path, siteName
	var out strings.Builder
	if err := tmpl.ExecuteTemplate(&out, "layout", p); err != nil {
		logging.Error("JWTB", "Rendering layout:", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(out.String()))
}

func notFound(w http.ResponseWriter) {
	render(w, http.StatusNotFound, layout{Path: "/404.html", Title: "Page not found", Desc: "This page doesn't exist.", NoIndex: true}, "notfound", nil)
}

func serverError(w http.ResponseWriter, err error) {
	logging.Error("JWTB", "Listing songs:", err)
	http.Error(w, "The songs are unavailable right now.", http.StatusInternalServerError)
}

// Handler serves the site. Paths under /api/ go to the regular API so the site and its API share an origin.
func Handler() http.Handler {
	return http.HandlerFunc(serve)
}

func serve(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/api/"):
		http.DefaultServeMux.ServeHTTP(w, r)
		return
	case strings.HasPrefix(p, "/assets/"):
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFileFS(w, r, web, "web/assets/"+strings.TrimPrefix(p, "/assets/"))
		return
	case p == "/favicon.ico":
		http.ServeFileFS(w, r, web, "web/favicon.ico")
		return
	case strings.HasPrefix(p, "/admin"):
		serveAdmin(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if p != "/robots.txt" && Now().Before(LaunchAt) {
		serveCountdown(w)
		return
	}
	switch {
	case p == "/act/" || p == "/act":
		render(w, http.StatusOK, layout{Path: "/act/", Title: "Remove a song", Desc: "Remove a song.", NoIndex: true, Script: true}, "act", nil)
	case p == "/robots.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /act/\nDisallow: /admin/\n\nSitemap: %s/sitemap.xml\n", SiteURL)
	case p == "/sitemap.xml" || p == "/llms.txt" || p == "/" || p == "/songs/" || p == "/songs" || strings.HasPrefix(p, "/songs/"):
		serveSongPages(w, r)
	default:
		notFound(w)
	}
}

// serveCountdown is every page before LaunchAt.
func serveCountdown(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Retry-After", strconv.Itoa(int(LaunchAt.Sub(Now()).Seconds())+1))
	render(w, http.StatusServiceUnavailable, layout{Path: "/", Title: "Opening soon: " + siteName, Desc: "The Jam with the Band song site opens soon.", NoIndex: true},
		"countdown", map[string]string{"LaunchAt": LaunchAt.Format(time.RFC3339), "Label": LaunchAt.Format("Monday, January 2 at 3:04 PM MST")})
}

func serveSongPages(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	songs, err := allSongs()
	if err != nil {
		serverError(w, err)
		return
	}
	switch {
	case p == "/":
		var players, official []song
		for _, s := range songs {
			if s.Official {
				official = append(official, s)
			} else {
				players = append(players, s)
			}
		}
		head := func(l []song) []song { return l[:min(len(l), 8)] }
		data := map[string]any{"Nintendo": len(official), "Players": len(players), "Newest": head(players), "Some": head(official), "Total": len(songs), "FAQ": faq}
		var qa []map[string]any
		for _, f := range faq {
			qa = append(qa, map[string]any{"@type": "Question", "name": f[0], "acceptedAnswer": map[string]any{"@type": "Answer", "text": f[1]}})
		}
		render(w, http.StatusOK, layout{Path: "/", Title: "Jam with the Band Songs: Browse Every Online Song",
			Desc: fmt.Sprintf("Browse all %d songs available online for Jam with the Band on the Nintendo DS, from Nintendo and from players, with search and ratings.", len(songs)),
			JSONLD: []template.HTML{
				ldJSON(map[string]any{"@context": "https://schema.org", "@type": "WebSite", "name": siteName, "url": SiteURL + "/", "inLanguage": "en",
					"description": "Every song available online for Jam with the Band on the Nintendo DS, from Nintendo and from players.",
					"isPartOf":    map[string]any{"@type": "WebSite", "name": "YAWFC", "url": "https://yawfc.com/"}}),
				ldJSON(map[string]any{"@context": "https://schema.org", "@type": "FAQPage", "mainEntity": qa}),
			}}, "home", data)
	case p == "/songs/" || p == "/songs":
		sorted := append([]song(nil), songs...)
		sort.Slice(sorted, func(i, j int) bool { return strings.ToLower(sorted[i].Display) < strings.ToLower(sorted[j].Display) })
		var items []map[string]any
		for i, s := range sorted[:min(len(sorted), 100)] {
			items = append(items, map[string]any{"@type": "ListItem", "position": i + 1, "name": s.Display, "url": fmt.Sprintf("%s/songs/%d/", SiteURL, s.ID)})
		}
		render(w, http.StatusOK, layout{Path: "/songs/", Title: fmt.Sprintf("All %d Jam with the Band Songs", len(songs)),
			Desc:   fmt.Sprintf("The full list of %d songs for Jam with the Band on the Nintendo DS, from Nintendo and from players. Search by title or creator.", len(songs)),
			Script: true,
			JSONLD: []template.HTML{ldJSON(map[string]any{"@context": "https://schema.org", "@type": "ItemList", "name": "Jam with the Band songs", "numberOfItems": len(songs), "itemListElement": items})}},
			"songs", map[string]any{"Songs": sorted, "SiteName": siteName})
	case p == "/sitemap.xml":
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+"\n")
		fmt.Fprintf(w, "<url><loc>%s/</loc></url>\n<url><loc>%s/songs/</loc></url>\n", SiteURL, SiteURL)
		for _, s := range songs {
			fmt.Fprintf(w, "<url><loc>%s/songs/%d/</loc></url>\n", SiteURL, s.ID)
		}
		fmt.Fprint(w, "</urlset>\n")
	case p == "/llms.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "# %s\n\n> Every song available online for %s on the Nintendo DS, from Nintendo and from players, with ratings. A fan-run site, not affiliated with Nintendo, and part of YAWFC (https://yawfc.com), a revival of the game's online song sharing.\n\n## Pages\n\n- [All songs](%s/songs/): the full list, searchable\n", siteName, gameName, SiteURL)
		for _, s := range songs {
			by := ""
			if s.Creator != "" {
				by = " by " + s.Creator
			}
			fmt.Fprintf(w, "- [%s](%s/songs/%d/)%s\n", s.Display, SiteURL, s.ID, by)
		}
		fmt.Fprint(w, "\n## Questions\n\n")
		for _, f := range faq {
			fmt.Fprintf(w, "- %s %s\n", f[0], f[1])
		}
	default:
		id, err := strconv.Atoi(strings.Trim(strings.TrimPrefix(p, "/songs/"), "/"))
		var found *song
		for i := range songs {
			if err == nil && int(songs[i].ID) == id {
				found = &songs[i]
			}
		}
		if found == nil {
			notFound(w)
			return
		}
		serveSong(w, *found, songs)
	}
}

func serveSong(w http.ResponseWriter, s song, songs []song) {
	by := ""
	if s.Creator != "" {
		by = " by " + s.Creator
	}
	source := "a song uploaded by a player"
	if s.Official {
		source = "a song Nintendo made available online"
	}
	desc := fmt.Sprintf("%s%s: %s, for %s on the Nintendo DS.", s.Display, by, source, gameName)
	var same []song
	for _, o := range songs {
		if s.Creator != "" && o.Creator == s.Creator && o.ID != s.ID && len(same) < 8 {
			same = append(same, o)
		}
	}
	url := fmt.Sprintf("%s/songs/%d/", SiteURL, s.ID)
	work := map[string]any{"@context": "https://schema.org", "@type": "MusicComposition", "name": s.Display, "url": url, "inLanguage": "en",
		"isPartOf": map[string]any{"@type": "VideoGame", "name": gameName, "gamePlatform": "Nintendo DS"}}
	if s.Creator != "" && !s.Official {
		work["composer"] = map[string]any{"@type": "Person", "name": s.Creator}
	}
	if s.Ratings > 0 {
		work["aggregateRating"] = map[string]any{"@type": "AggregateRating", "ratingValue": s.Average, "ratingCount": s.Ratings, "bestRating": 5, "worstRating": 1}
	}
	crumbs := map[string]any{"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": []map[string]any{
		{"@type": "ListItem", "position": 1, "name": siteName, "item": SiteURL + "/"},
		{"@type": "ListItem", "position": 2, "name": "All songs", "item": SiteURL + "/songs/"},
		{"@type": "ListItem", "position": 3, "name": s.Display, "item": url}}}
	render(w, http.StatusOK, layout{Path: fmt.Sprintf("/songs/%d/", s.ID), Title: s.Display + by + " - " + gameName + " Song", Desc: desc,
		JSONLD: []template.HTML{ldJSON(work), ldJSON(crumbs)}},
		"song", map[string]any{"Song": s, "Desc": desc, "Same": same, "SiteName": siteName})
}

func removeToken(password string, id int) string {
	m := hmac.New(sha256.New, []byte(password))
	fmt.Fprintf(m, "remove %d", id)
	return hex.EncodeToString(m.Sum(nil))
}

// serveAdmin is the moderator page: HTTP basic auth with the user and password from config.xml, then a list of
// player uploads with a Remove button. Each button carries a token so another site cannot post the form for you.
func serveAdmin(w http.ResponseWriter, r *http.Request) {
	adminUser, adminPass := AdminLogin()
	if adminUser == "" || adminPass == "" {
		notFound(w)
		return
	}
	user, pass, ok := r.BasicAuth()
	good := subtle.ConstantTimeCompare([]byte(user), []byte(adminUser)) &
		subtle.ConstantTimeCompare([]byte(pass), []byte(adminPass))
	if !ok || good != 1 {
		w.Header().Set("WWW-Authenticate", `Basic realm="Jam with the Band songs", charset="UTF-8"`)
		http.Error(w, "sign in", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	done := ""
	if r.URL.Path == "/admin/remove" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		id, err := strconv.Atoi(r.FormValue("id"))
		if err != nil || id <= 0 || !hmac.Equal([]byte(r.FormValue("t")), []byte(removeToken(adminPass, id))) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		removed, err := RemoveSong(int32(id))
		if err != nil {
			serverError(w, err)
			return
		}
		dropCache()
		logging.Notice("JWTB:"+user, "Removed song", id)
		done = "That song was removed."
		if !removed {
			done = "That song was already gone."
		}
	} else if r.URL.Path != "/admin/" {
		http.Redirect(w, r, "/admin/", http.StatusFound)
		return
	}

	songs, err := allSongs()
	if err != nil {
		serverError(w, err)
		return
	}
	var mine []song
	tokens := map[int32]string{}
	for _, s := range songs {
		if !s.Official {
			mine = append(mine, s)
			tokens[s.ID] = removeToken(adminPass, int(s.ID))
		}
	}
	render(w, http.StatusOK, layout{Path: "/admin/", Title: "Uploaded songs", Desc: "Remove uploaded songs.", NoIndex: true},
		"admin", map[string]any{"Songs": mine, "Tokens": tokens, "Done": done})
}
