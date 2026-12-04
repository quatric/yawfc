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
	"net/http"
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

//go:embed assets
var assets embed.FS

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
	{"Which version of the game works?", "The European version of Jam with the Band for the Nintendo DS (also called Daigasso! Band Brothers DX in Japan) is supported. The American and Japanese versions are not served yet."},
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

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{"sub": func(a, b int) int { return a - b }}).Parse(`
{{define "layout"}}<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<meta name="description" content="{{.Desc}}">
<link rel="canonical" href="{{.URL}}">
<meta name="robots" content="{{if .NoIndex}}noindex, nofollow{{else}}index, follow, max-image-preview:large{{end}}">
<meta name="theme-color" content="#2b1a17">
<meta property="og:type" content="website">
<meta property="og:site_name" content="{{.SiteName}}">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Desc}}">
<meta property="og:url" content="{{.URL}}">
<meta property="og:image" content="https://jwtb.yawfc.com/assets/logo.png">
<meta name="twitter:card" content="summary">
<link rel="icon" href="/favicon.ico" sizes="48x48">
<link rel="icon" type="image/png" sizes="32x32" href="/assets/favicon-32.png">
<link rel="apple-touch-icon" href="/assets/apple-touch-icon.png">
<link rel="stylesheet" href="/assets/materialize.min.css">
<link rel="stylesheet" href="/assets/style.css">
{{if .Script}}<script src="/assets/app.js" defer></script>{{end}}
{{range .JSONLD}}{{.}}{{end}}
</head>
<body>
<a class="skip" href="#main">Skip to content</a>
<header class="top">
<nav class="bar" aria-label="Main">
<div class="wrapper container">
<a class="brand-logo" href="/"><img src="/assets/logo.png" width="48" height="43" alt=""><span>{{.SiteName}}</span></a>
<ul><li><a href="/songs/">All songs</a></li><li><a href="/#about">About</a></li></ul>
</div>
</nav>
</header>
<main id="main">
{{.Body}}
</main>
<footer class="page-footer foot">
<div class="container">
<p class="copy">&copy; 2026 YAWFC</p>
<p>YAWFC is brought to you by <a href="https://quatricsoftware.com/" rel="noopener">quatric</a></p>
<p>Part of <a href="https://yawfc.com" rel="noopener"><strong>YAWFC</strong></a> (yawfc.com), the revival of this game's online song sharing. A fan-run site, not affiliated with Nintendo. Jam with the Band and Nintendo DS are trademarks of Nintendo. Built with Materialize.</p>
</div>
</footer>
</body>
</html>{{end}}

{{define "row"}}<li class="song{{if .Official}} nintendo{{end}}" data-name="{{.Display}}" data-creator="{{.Creator}}" data-id="{{.ID}}" data-created="{{.Stamp}}" data-rating="{{.Average}}" data-votes="{{.Ratings}}" data-who="{{if .Official}}nintendo{{else}}players{{end}}"><a href="/songs/{{.ID}}/"><span class="t">{{.Display}}{{if .Official}}<span class="badge">Nintendo</span>{{end}}</span>{{if .Creator}}<span class="by">by {{.Creator}}</span>{{end}}{{if .Stars}}<span class="meta">{{.Stars}}</span>{{end}}{{if not .Official}}<span class="meta">Added {{.Date}}</span>{{end}}</a></li>{{end}}

{{define "home"}}<section class="hero">
<div class="container"><div class="row-hero">
<img class="logo" src="/assets/logo.png" width="300" height="266" alt="Jam with the Band">
<div>
<h1>Browse the songs for Jam with the Band.</h1>
<p class="lead">Online song sharing is back, revived by YAWFC. {{.Nintendo}} songs from Nintendo and {{.Players}} from players so far.</p>
<a class="btn btn-large paper" href="/songs/">Browse all songs</a>
</div></div>
</div>
</section>
<section class="sec">
<div class="container">
<h2><a href="/songs/">Newest from players</a></h2>
<ul class="songs">{{range .Newest}}{{template "row" .}}{{else}}<li class="state">No player songs yet. Be the first to upload one from the game.</li>{{end}}</ul>
</div>
</section>
<section class="sec">
<div class="container">
<h2><a href="/songs/">Songs from Nintendo</a></h2>
<ul class="songs">{{range .Some}}{{template "row" .}}{{end}}</ul>
<p><a class="btn btn-large" href="/songs/">All {{.Total}} songs</a></p>
</div>
</section>
<section class="sec" id="about">
<div class="container"><div class="card-panel">
<h2>About these songs</h2>
<div class="faq">{{range .FAQ}}<div class="qa"><h3>{{index . 0}}</h3><p>{{index . 1}}</p></div>{{end}}</div>
</div></div>
</section>{{end}}

{{define "songs"}}<section class="hero hero-page"><div class="container">
<p class="crumb"><a href="/">{{.SiteName}}</a> / All songs</p>
<h1>All songs</h1>
<p class="lead">{{len .Songs}} songs for Jam with the Band. Search by title or creator.</p>
</div></section>
<section class="sec"><div class="container">
<div class="tools">
<input type="search" data-search placeholder="Search songs" aria-label="Search songs" autocomplete="off">
<div role="group" aria-label="Sort songs">
<button class="chip" type="button" data-sort="az" aria-pressed="true">A to Z</button>
<button class="chip" type="button" data-sort="newest" aria-pressed="false">Newest</button>
<button class="chip" type="button" data-sort="top" aria-pressed="false">Top rated</button>
</div>
<div role="group" aria-label="Filter by source">
<button class="chip" type="button" data-who="all" aria-pressed="true">All</button>
<button class="chip" type="button" data-who="nintendo" aria-pressed="false">Nintendo</button>
<button class="chip" type="button" data-who="players" aria-pressed="false">Players</button>
</div>
</div>
<ul class="songs" data-songs>{{range .Songs}}{{template "row" .}}{{end}}</ul>
<p class="state" data-empty hidden>No song matches that.</p>
</div></section>{{end}}

{{define "song"}}<section class="hero hero-page"><div class="container">
<p class="crumb"><a href="/">{{.SiteName}}</a> / <a href="/songs/">All songs</a></p>
<h1>{{.Song.Display}}</h1>
<p class="lead">{{.Desc}}</p>
</div></section>
<section class="sec"><div class="container"><div class="card-panel">
<h2>About this song</h2>
<dl class="facts">
<div><dt>Game</dt><dd>Jam with the Band (Nintendo DS, European version)</dd></div>
{{if .Song.Creator}}<div><dt>Creator</dt><dd>{{.Song.Creator}}</dd></div>{{end}}
<div><dt>From</dt><dd>{{if .Song.Official}}Nintendo{{else}}A player{{end}}</dd></div>
{{if not .Song.Official}}<div><dt>Added</dt><dd>{{.Song.Created.Format "2 January 2006"}}</dd></div>{{end}}
{{if .Song.Stars}}<div><dt>Rating</dt><dd>{{.Song.Stars}}</dd></div>{{end}}
</dl>
<p>To play it, connect your game to YAWFC and download it from the game's online song list. Songs here match that list.</p>
<p><a class="btn btn-large" href="/songs/">Back to all songs</a></p>
</div></div></section>
{{if .Same}}<section class="sec"><div class="container"><h2>More from {{.Song.Creator}}</h2><ul class="songs">{{range .Same}}{{template "row" .}}{{end}}</ul></div></section>{{end}}{{end}}

{{define "act"}}<section class="hero hero-page"><div class="container">
<h1 data-title>Remove a song</h1>
</div></section>
<section class="sec" id="act"><div class="container"><div class="card-panel">
<p data-body>This page needs the link from a Discord message about a new song.</p>
<p class="state" data-status role="status"></p>
<button class="btn btn-large" type="button" data-go hidden>Remove song</button>
</div></div></section>{{end}}

{{define "admin"}}<section class="hero hero-page"><div class="container">
<h1>Uploaded songs</h1>
<p class="lead">Remove a song a player uploaded. Nintendo's songs can't be removed here.</p>
</div></section>
<section class="sec"><div class="container"><div class="card-panel">
{{if .Done}}<p class="state" role="status">{{.Done}}</p>{{end}}
<ul class="collection">{{range .Songs}}<li class="collection-item"><form method="post" action="/admin/remove"><input type="hidden" name="id" value="{{.ID}}"><input type="hidden" name="t" value="{{index $.Tokens .ID}}"><a href="/songs/{{.ID}}/">{{.Display}}</a>{{if .Creator}} by {{.Creator}}{{end}}, added {{.Date}} <button class="btn" type="submit">Remove</button></form></li>{{else}}<li class="collection-item">No uploaded songs.</li>{{end}}</ul>
</div></div></section>{{end}}

{{define "notfound"}}<section class="hero hero-page"><div class="container">
<h1>That page isn't here.</h1>
<p class="lead">Try the song list.</p>
<a class="btn btn-large paper" href="/songs/">All songs</a>
</div></section>{{end}}
`))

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
		http.ServeFileFS(w, r, assets, "assets/"+strings.TrimPrefix(p, "/assets/"))
		return
	case p == "/favicon.ico":
		http.ServeFileFS(w, r, assets, "assets/favicon.ico")
		return
	case strings.HasPrefix(p, "/admin"):
		serveAdmin(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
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
