package wdbctl

import (
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
)

// The card speaks HTTP/1.0 and finds NI2RESPONSE by name: check the bytes net/http really writes.
func TestWireFormat(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(Handler)}
	go srv.Serve(l)
	defer srv.Close()

	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = io.WriteString(c, "GET /ds/service/status.cgi?dsmac=A06C0602C46C&status=200 HTTP/1.0\r\nHost: "+Host+"\r\n\r\n")
	out, _ := io.ReadAll(c)
	s := string(out)
	for _, want := range []string{"HTTP/1.0 200 OK\r\n", "\r\nNI2RESPONSE: OK-STATUS\r\n", "\r\nContent-Length: 2\r\n", "\r\nDate: "} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %q", want, s)
		}
	}
	if !strings.HasSuffix(s, "\r\n\r\n<\x00") {
		t.Errorf("body %q", s[len(s)-6:])
	}
}
