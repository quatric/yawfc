package jwtb

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wwfc/database"
)

func TestConnectPanel(t *testing.T) {
	Songs = func() ([]database.SakeSong, error) { return nil, nil }
	dropCache()
	_, body := get(t, "/")
	for _, want := range []string{`id="connect"`, "95.217.72.119", "https://yawfc.com/#connect"} {
		if !strings.Contains(body, want) {
			t.Errorf("home page lacks %q", want)
		}
	}
}

func get(t *testing.T, path string) (int, string) {
	t.Helper()
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, w.Body.String()
}

func TestPages(t *testing.T) {
	now := time.Now()
	Songs = func() ([]database.SakeSong, error) {
		return []database.SakeSong{
			{ID: 350363102, Name: "A <b>Good</b> Song", Creator: "o", Ratings: 2, Average: 4.5, Created: now},
			{ID: 1282, Name: "Summer Holiday", Creator: "GB Music", Official: true, Created: now},
		}, nil
	}
	dropCache()
	RenumberedSong = func(oldID int32) (int32, bool) { return 350363102, oldID == 583200753 }

	for old, want := range map[string]string{
		"/songs/583200753/":           "/songs/350363102/",
		"/songs/583200753/score.json": "/songs/350363102/score.json",
	} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("GET", old, nil))
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != want {
			t.Errorf("%s: %d to %q, want 301 to %q", old, w.Code, w.Header().Get("Location"), want)
		}
	}

	for path, want := range map[string]string{
		"/":                 "1 songs from Nintendo and 1 from players",
		"/songs/":           "Summer Holiday",
		"/songs/1282/":      "a song Nintendo made available online",
		"/songs/350363102/": "4.5 / 5 from 2 ratings",
		"/sitemap.xml":      "/songs/1282/",
		"/llms.txt":         "Summer Holiday",
		"/robots.txt":       "Disallow: /admin/",
		"/assets/style.css": "--green",
		"/act/":             "Remove a song",
	} {
		code, body := get(t, path)
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("%s: %d, want %q in %.200q", path, code, want, body)
		}
	}
	if _, body := get(t, "/songs/350363102/"); strings.Contains(body, "<b>Good</b>") {
		t.Error("song name was not escaped")
	}
	if code, _ := get(t, "/songs/999/"); code != http.StatusNotFound {
		t.Errorf("missing song: %d", code)
	}
	AdminLogin = func() (string, string) { return "", "" }
	if code, _ := get(t, "/admin/"); code != http.StatusNotFound {
		t.Errorf("admin without config: %d", code)
	}

	AdminLogin = func() (string, string) { return "mod", "pw" }
	var removed int32
	RemoveSong = func(id int32) (bool, error) { removed = id; return true, nil }
	do := func(method, path, body string, auth bool) int {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if auth {
			r.SetBasicAuth("mod", "pw")
		}
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, r)
		return w.Code
	}
	if c := do("GET", "/admin/", "", false); c != http.StatusUnauthorized {
		t.Errorf("admin without sign-in: %d", c)
	}
	if c := do("GET", "/admin/", "", true); c != 200 {
		t.Errorf("admin: %d", c)
	}
	if c := do("POST", "/admin/remove", "id=350363102&t=wrong", true); c != http.StatusBadRequest || removed != 0 {
		t.Errorf("remove with a bad token: %d, removed %d", c, removed)
	}
	if c := do("POST", "/admin/remove", "id=350363102&t="+removeToken("pw", 350363102), true); c != 200 || removed != 350363102 {
		t.Errorf("remove: %d, removed %d", c, removed)
	}
}
