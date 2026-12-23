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
	size := map[string]int{"/axmail/forest_mail_USA.bin?brid=ADME30io38k": 0x108, "/axmail/forest_bbs_USA.bin": 0xD2,
		"/axmail/EUR/forest_mail_GER.bin?brid=ADMP": 0x108, "/axmail/EUR/forest_bbs_ITA.bin": 0xD2,
		"/ds/admj/oidydm/forest_mail_JPN.bin": 0, "/axmail/forest_mail_GER.bin": 0, "/axmail/EUR/forest_bbs_USA.bin": 0, "/m.bin": 0}
	for path, length := range size {
		want := 200
		if length == 0 {
			want = 404
		}
		r := httptest.NewRequest("GET", "http://axing.nintendowifi.net:80"+path, nil)
		w := httptest.NewRecorder()
		matched := false
		for re, h := range hostMuxes {
			if re.MatchString(r.Host) {
				h.ServeHTTP(w, r)
				matched = true
			}
		}
		if !matched || w.Code != want || (want == 200 && w.Body.Len() != length) {
			t.Errorf("%s: matched=%v code=%d len=%d", path, matched, w.Code, w.Body.Len())
		}
	}
	if _, err := os.Stat("axing/state.json"); err != nil {
		t.Error("serial state not saved:", err)
	}
}

func TestAxingNintendoJapan(t *testing.T) {
	t.Chdir(t.TempDir())
	for path, length := range map[string]int{
		"/ds/admj/oidydm/forest_mail_JPN.bin": 0xA0, "/ds/admj/oidydm/forest_bbs_JPN.bin": 0x72,
		"/ds/admj/oidydm/forest_mail_KOR.bin": 0x114, "/ds/admj/oidydm/forest_bbs_KOR.bin": 0xD2,
		"/axmail/forest_mail_USA.bin": 0, "/": 0,
	} {
		r := httptest.NewRequest("GET", "http://www.nintendo.co.jp"+path, nil)
		w := httptest.NewRecorder()
		for re, h := range hostMuxes {
			if re.MatchString(r.Host) {
				h.ServeHTTP(w, r)
			}
		}
		if (length == 0 && w.Code != 404) || (length != 0 && (w.Code != 200 || w.Body.Len() != length)) {
			t.Errorf("%s: code=%d len=%d", path, w.Code, w.Body.Len())
		}
	}
}
