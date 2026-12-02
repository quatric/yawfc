//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test

package nas

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wwfc/common"
)

func dlsRequest(t *testing.T, kv ...string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		form.Set(kv[i], common.Base64DwcEncoding.EncodeToString([]byte(kv[i+1])))
	}
	r := httptest.NewRequest("POST", "http://dls1.nintendowifi.net/download", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handleDownloadEndpoint(w, r)
	return w
}

func TestDLS1Local(t *testing.T) {
	t.Chdir(t.TempDir())
	dir := filepath.Join(dlcDir, "TEST")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	list := "a.bin\t\tEN\t\t\t3\r\nb.bin\t\tEN\t\t\t3\r\nc.bin\t\tFR\t\t\t3\r\n"
	_ = os.WriteFile(filepath.Join(dir, "_list.txt"), []byte(list), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b.bin"), []byte("BBB"), 0o644)

	for _, tc := range []struct {
		name string
		kv   []string
		want string
	}{
		{"count all", []string{"action", "count", "gamecd", "TEST"}, "3"},
		{"count attr1", []string{"action", "count", "gamecd", "TEST", "attr1", "EN"}, "2"},
		{"list unfiltered", []string{"action", "list", "gamecd", "TEST"}, list},
		{"list paged", []string{"action", "list", "gamecd", "TEST", "attr1", "EN", "offset", "1", "num", "5"}, "b.bin\t\tEN\t\t\t3\r\n"},
		{"list no match", []string{"action", "list", "gamecd", "TEST", "attr1", "DE"}, "\r\n"},
		{"contents", []string{"action", "contents", "gamecd", "TEST", "contents", "../../TEST/b.bin"}, "BBB"},
	} {
		if w := dlsRequest(t, tc.kv...); w.Code != 200 || w.Body.String() != tc.want {
			t.Errorf("%s: %d %q, want %q", tc.name, w.Code, w.Body.String(), tc.want)
		}
	}
	if w := dlsRequest(t, "action", "contents", "gamecd", "TEST", "contents", "nope.bin"); w.Code != 404 {
		t.Errorf("missing file: %d, want 404", w.Code)
	}
	_ = os.MkdirAll(filepath.Join(dlcDir, "RVL-TEST"), 0o755)
	_ = os.WriteFile(filepath.Join(dlcDir, "RVL-TEST", "w.bin"), []byte("W"), 0o644)
	if w := dlsRequest(t, "action", "count", "gamecd", "RVL-TEST"); w.Body.String() != "1" {
		t.Errorf("RVL- gamecd: %d %q, want 1", w.Code, w.Body.String())
	}
	if w := dlsRequest(t, "action", "count", "gamecd", "../x"); w.Code != 400 {
		t.Errorf("bad gamecd: %d, want 400", w.Code)
	}
}

// Fishing Resort (RVL-S22J) unlocks one bonus fish per listed file name (<Fish>_usa on the USA disc, <Fish> on the Japanese
// discs); it sends empty attrs and never fetches the files.
func TestDLS1FishingResort(t *testing.T) {
	if w := dlsRequest(t, "action", "count", "gamecd", "RVL-S22J", "attr1", "", "attr2", "", "attr3", ""); w.Body.String() != "20" {
		t.Fatalf("count: %q, want 20", w.Body.String())
	}
	list := dlsRequest(t, "action", "list", "gamecd", "RVL-S22J", "attr1", "", "attr2", "", "attr3", "").Body.String()
	for _, fish := range strings.Fields("BashouKajiki Mituboshi Napoleon ChainPike Tachiuo SuketouDara FlyingFish ShortNoseGar Harisenbon RockBass") {
		for _, name := range []string{fish + "_usa", fish} {
			if !strings.Contains(list, name+"\t") {
				t.Errorf("%s missing from list", name)
			}
			if w := dlsRequest(t, "action", "contents", "gamecd", "RVL-S22J", "contents", name); w.Code != 200 {
				t.Errorf("%s contents: %d", name, w.Code)
			}
		}
	}
}

// WarioWare D.I.Y. Showcase (RVL-WA4E/J/P) goes to DIY-Fi, under the Nintendo vhost, instead of Billy's server.
func TestDLS1DIYFi(t *testing.T) {
	var host string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		_, _ = w.Write([]byte("6"))
	}))
	defer srv.Close()
	old := diyFiDLS
	diyFiDLS = dlsProxy(strings.TrimPrefix(srv.URL, "http://"), "dls1.nintendowifi.net")
	defer func() { diyFiDLS = old }()
	for _, gc := range []string{"RVL-WA4E", "RVL-WA4J", "RVL-WA4P"} {
		host = ""
		if w := dlsRequest(t, "action", "count", "gamecd", gc); w.Body.String() != "6" || host != "dls1.nintendowifi.net" {
			t.Errorf("%s: %q via host %q", gc, w.Body.String(), host)
		}
	}
}

// GTI Club Supermini Festa! (RVL-SGIJ) only reads the list: DL_JPN_00..15 filtered by its region in attr1.
// The list is a guess (the game's own checks are not tested on hardware).
func TestDLS1GTIClub(t *testing.T) {
	for _, region := range []string{"JPN", "USA", "EUR"} {
		if w := dlsRequest(t, "action", "count", "gamecd", "RVL-SGIJ", "attr1", region, "attr2", "", "attr3", ""); w.Body.String() != "16" {
			t.Errorf("%s count: %q, want 16", region, w.Body.String())
		}
	}
}

// Dragon Quest IX asks wf001.wifi.square-enix.com for its DLS1 downloads instead of dls1.nintendowifi.net.
func TestDLS1SquareEnixHost(t *testing.T) {
	dlsMux.HandleFunc("/download", handleDownloadEndpoint) // StartServer does this at runtime
	t.Chdir(t.TempDir())
	dir := filepath.Join(dlcDir, "YDQE")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "q.bin"), []byte("Q"), 0o644)
	form := url.Values{"action": {common.Base64DwcEncoding.EncodeToString([]byte("count"))}, "gamecd": {common.Base64DwcEncoding.EncodeToString([]byte("YDQE"))}}
	r := httptest.NewRequest("POST", "http://wf001.wifi.square-enix.com/download", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handleRequest(w, r)
	if w.Code != 200 || w.Body.String() != "1" {
		t.Errorf("%d %q, want 200 \"1\"", w.Code, w.Body.String())
	}
}
