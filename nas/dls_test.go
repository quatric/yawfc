//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test

package nas

import (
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
