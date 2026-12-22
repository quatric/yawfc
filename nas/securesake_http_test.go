package nas

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A Mini-Land Mayhem ROM patched to plain HTTP keeps the secure Sake host names, which must reach the Sake handlers.
func TestSecureSakeHostsAreServedOverHTTP(t *testing.T) {
	sakeMux.HandleFunc("POST /SakeStorageServer/secure-host-probe", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})

	for _, host := range []string{"secure.sake.gs.nintendowifi.net", "secure2.sake.gs.nintendowifi.net"} {
		r := httptest.NewRequest(http.MethodPost, "http://"+host+"/SakeStorageServer/secure-host-probe", nil)
		w := httptest.NewRecorder()
		handleRequest(w, r)
		if w.Code != http.StatusTeapot {
			t.Errorf("%s: status %d, the request did not reach the Sake handlers", host, w.Code)
		}
	}
}
