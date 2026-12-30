package api

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"wwfc/database"
	"wwfc/logging"
)

// mvdkSiteURL is where the level browser is served.
const mvdkSiteURL = "https://mvdk.yawfc.com"

// A sitemap may hold 50,000 addresses, shared here between the three games.
const sitemapLevelsPerGame = 16000

var mvdkGameSlugs = []string{"march-of-the-minis", "mini-land-mayhem", "minis-march-again"}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// writeSitemap writes the level browser's sitemap: its pages, then one address per shared level.
func writeSitemap(w io.Writer, levels map[string][]database.SakeLevel) error {
	urls := []sitemapURL{{Loc: mvdkSiteURL + "/"}}
	for _, slug := range mvdkGameSlugs {
		urls = append(urls, sitemapURL{Loc: mvdkSiteURL + "/games/" + slug + "/"})
	}
	for _, slug := range mvdkGameSlugs {
		for _, level := range levels[slug] {
			urls = append(urls, sitemapURL{
				Loc:     fmt.Sprintf("%s/play/?game=%s&id=%d", mvdkSiteURL, slug, level.ID),
				LastMod: level.Created.UTC().Format("2006-01-02"),
			})
		}
	}

	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	return xml.NewEncoder(w).Encode(struct {
		XMLName xml.Name     `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		URLs    []sitemapURL `xml:"url"`
	}{URLs: urls})
}

// HandleSitemap serves the level browser's sitemap: GET /api/sitemap.xml
func HandleSitemap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	levels := map[string][]database.SakeLevel{}
	for _, slug := range mvdkGameSlugs {
		gameID, ok := mvdkGameID(slug)
		if !ok {
			continue
		}
		list, err := db.ListSakeLevels(gameID, "newest", sitemapLevelsPerGame, 0)
		if err != nil {
			logging.Error("API", "Listing levels for the sitemap:", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		levels[slug] = list
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	if err := writeSitemap(w, levels); err != nil {
		logging.Error("API", "Writing the sitemap:", err)
	}
}
