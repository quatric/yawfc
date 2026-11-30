//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test -test.run Axing

package nas

import (
	"net/http/httptest"
	"os"
	"testing"
)

func TestAxingForestMail(t *testing.T) {
	t.Chdir(t.TempDir())
	for path, want := range map[string]int{"/axmail/forest_mail_USA.bin?brid=ADME30io38k": 200, "/axmail/forest_bbs_USA.bin": 404, "/m.bin": 404} {
		r := httptest.NewRequest("GET", "http://axing.nintendowifi.net:80"+path, nil)
		w := httptest.NewRecorder()
		matched := false
		for re, h := range hostMuxes {
			if re.MatchString(r.Host) {
				h.ServeHTTP(w, r)
				matched = true
			}
		}
		if !matched || w.Code != want || (want == 200 && w.Body.Len() != 0x108) {
			t.Errorf("%s: matched=%v code=%d len=%d", path, matched, w.Code, w.Body.Len())
		}
	}
	if _, err := os.Stat("axing/state.json"); err != nil {
		t.Error("serial state not saved:", err)
	}
}
