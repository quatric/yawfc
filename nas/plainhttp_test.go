//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test

package nas

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

// A NoSSL-patched game (MotoHeroz, Boom Blox) sends plain HTTP to the HTTPS port.
func TestHTTPSPortAcceptsPlainHTTP(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "plain "+r.Host)
	})}
	go srv.Serve(&tlsListener{Listener: l})
	defer srv.Close()

	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = io.WriteString(c, "GET /BrServer/BrService HTTP/1.1\r\nHost: gs1.motoheroz.com:7003\r\nConnection: close\r\n\r\n")
	out, _ := io.ReadAll(c)
	if !strings.Contains(string(out), "200 OK") || !strings.HasSuffix(string(out), "plain gs1.motoheroz.com:7003") {
		t.Errorf("reply %q", out)
	}
}
