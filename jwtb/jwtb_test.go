package jwtb

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wwfc/database"
)

// The tests run with the site open; TestCountdown sets the launch time itself.
func init() { LaunchAt = time.Time{} }

func TestCountdown(t *testing.T) {
	defer func(l time.Time, n func() time.Time) { LaunchAt, Now = l, n }(LaunchAt, Now)
	LaunchAt = time.Date(2026, time.December, 19, 11, 0, 0, 0, time.FixedZone("CST", -6*60*60))
	if !LaunchAt.Equal(time.Date(2026, time.December, 19, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("LaunchAt is %v, want 17:00 UTC (11:00 AM CST)", LaunchAt.UTC())
	}
	Now = func() time.Time { return LaunchAt.Add(-90 * time.Minute) }
	Songs = func() ([]database.SakeSong, error) {
		return []database.SakeSong{{ID: 1282, Name: "Summer Holiday", Creator: "GB Music", Official: true, Created: time.Now()}}, nil
	}
	dropCache()

	for _, path := range []string{"/", "/songs/", "/songs/1282/", "/sitemap.xml", "/llms.txt", "/act/", "/nothing-here"} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		body := w.Body.String()
		if w.Code != http.StatusServiceUnavailable || !strings.Contains(body, "opens soon") || !strings.Contains(body, `data-launch-at="2026-12-19T11:00:00-06:00"`) ||
			!strings.Contains(body, "Saturday, December 19 at 11:00 AM CST") || strings.Contains(body, "Summer Holiday") {
			t.Errorf("GET %s before launch = %d, want the countdown with a 503:\n%s", path, w.Code, body)
		}
		if got := w.Header().Get("Retry-After"); got != "5401" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("GET %s: Retry-After %q, Cache-Control %q", path, got, w.Header().Get("Cache-Control"))
		}
	}
	for path, want := range map[string]string{"/robots.txt": "Disallow: /admin/", "/assets/countdown.js": "launch-at", "/assets/style.css": ".clock"} {
		if code, body := get(t, path); code != http.StatusOK || !strings.Contains(body, want) {
			t.Errorf("GET %s before launch = %d, want 200 with %q", path, code, want)
		}
	}
	defer func(a func() (string, string)) { AdminLogin = a }(AdminLogin)
	AdminLogin = func() (string, string) { return "mod", "pw" }
	if code, _ := get(t, "/admin/"); code != http.StatusUnauthorized {
		t.Errorf("GET /admin/ before launch = %d, want 401 (the moderator page stays behind its own sign-in, not the countdown)", code)
	}

	Now = func() time.Time { return LaunchAt }
	if code, body := get(t, "/songs/1282/"); code != http.StatusOK || !strings.Contains(body, "Summer Holiday") {
		t.Errorf("GET /songs/1282/ at launch = %d, want the song page", code)
	}
	Now = func() time.Time { return LaunchAt.Add(-time.Nanosecond) }
	if code, _ := get(t, "/"); code != http.StatusServiceUnavailable {
		t.Errorf("GET / a nanosecond before launch = %d, want 503", code)
	}
}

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
