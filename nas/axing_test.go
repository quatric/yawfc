//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test -test.run Axing

package nas

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAxingForestMail(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, axingDir), 0o755)
	os.WriteFile(filepath.Join(dir, axingDir, "m.bin"), []byte("letter"), 0o644)
	t.Chdir(dir)

	for path, want := range map[string]int{"/cgi-bin/forest_mail/US/0001": 200, "/m.bin": 200, "/other": 404} {
		r := httptest.NewRequest("GET", "http://axing.nintendowifi.net:80"+path, nil)
		w := httptest.NewRecorder()
		matched := false
		for re, h := range hostMuxes {
			if re.MatchString(r.Host) {
				h.ServeHTTP(w, r)
				matched = true
			}
		}
		if !matched || w.Code != want || (want == 200 && w.Body.String() != "letter") {
			t.Errorf("%s: matched=%v code=%d body=%q", path, matched, w.Code, w.Body.String())
		}
	}
}
