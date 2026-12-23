package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The lookup hands out login challenges, so the public handler must not have it, even for a private address
// (which is what every request looks like behind l4front).
func TestLoginLookupIsInternalOnly(t *testing.T) {
	captureDir = ""
	r := httptest.NewRequest("GET", "/internal/gpprofile?token=x", nil)
	r.RemoteAddr = "10.0.0.1:5000"
	w := httptest.NewRecorder()
	serveHTTP(w, r)
	if w.Code != http.StatusNotFound || w.Body.Len() != 0 && w.Header().Get("Content-Type") == "application/json" {
		t.Errorf("public handler: %d %q", w.Code, w.Body)
	}

	r = httptest.NewRequest("GET", "/internal/gpprofile?token=", nil)
	r.RemoteAddr = "203.0.113.5:5000"
	w = httptest.NewRecorder()
	internalHandler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("a public address on the internal listener: %d", w.Code)
	}
}
