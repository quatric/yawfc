//go:build integration

package nas

import (
	"net/http/httptest"
	"testing"
)

// Without keys a known file is a server error and an unknown one is not found.
func TestNWCSRouting(t *testing.T) {
	t.Chdir(t.TempDir())
	for path, want := range map[string]int{"/wpf/massproduction.enc": 500, "/wpf/nope.enc": 404, "/ruu/x.enc": 404} {
		r := httptest.NewRequest("GET", "http://nwcs.wapp.wii.com"+path, nil)
		w := httptest.NewRecorder()
		matched := false
		for re, h := range hostMuxes {
			if re.MatchString(r.Host) {
				h.ServeHTTP(w, r)
				matched = true
			}
		}
		if !matched || w.Code != want {
			t.Errorf("%s: matched=%v code=%d", path, matched, w.Code)
		}
	}
}
