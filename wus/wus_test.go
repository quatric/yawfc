package wus

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	const n = "1111111111111111"
	for _, c := range []struct {
		method, path, form, result, body string
		code                             int
	}{
		{"POST", "/notify", "uid=RVL-R64J&wiino=" + n + "&action=U", "001", "", 200},
		{"POST", "/inquiry", "uid=RVL-R64J&chkno=" + n, "011", "1", 200},
		{"POST", "/inquiry", "uid=RVL-R64J&chkno=" + n + "," + n + "," + n, "011", "111", 200},
		{"GET", "/inquiry", "", "011", "1", 200}, // the uptime monitor asks this way
		{"POST", "/inquiry", "chkno=" + strings.Repeat(",", 100), "", "too many friends\n", 400},
		{"GET", "/", "", "", "404 page not found\n", 404},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		Handler(w, r)
		if w.Code != c.code || w.Body.String() != c.body || w.Header().Get("X-RESULT") != c.result {
			t.Error(c.path, c.form, w.Code, w.Body.String(), w.Header())
		}
	}
}
