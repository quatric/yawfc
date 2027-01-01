//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test

package nas

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"wwfc/common"
	"wwfc/nintendovideo"
)

func TestWithProxyHeader(t *testing.T) {
	for _, tc := range []struct {
		peer, want string
	}{
		{"10.126.200.1", "47.189.159.98"}, // l4front on the private bridge: trusted
		{"203.0.113.7", "203.0.113.7"},    // public peer: header ignored, not consumed
	} {
		srv, cli := net.Pipe()
		go func() {
			_, _ = io.WriteString(cli, "PROXY TCP4 47.189.159.98 95.217.72.119 50000 80\r\nGET / HTTP/1.1\r\n")
			cli.Close()
		}()
		pc := withProxyHeader(&fakeAddrConn{Conn: srv, peer: tc.peer})
		if got := common.HostOf(pc.RemoteAddr().String()); got != tc.want {
			t.Errorf("peer %s: RemoteAddr = %s, want %s", tc.peer, got, tc.want)
		}
		rest, _ := io.ReadAll(pc)
		trusted := tc.peer == "10.126.200.1"
		if strings.HasPrefix(string(rest), "PROXY") == trusted {
			t.Errorf("peer %s: remaining stream %q", tc.peer, rest)
		}
	}
}

func TestForwardPinnedClient(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "upstream "+r.Host+r.URL.Path)
	}))
	defer up.Close()
	upstream := strings.TrimPrefix(up.URL, "http://")

	common.SetClientUpstream("198.51.100.9", upstream)
	defer common.SetClientUpstream("198.51.100.9", "")

	r := httptest.NewRequest("POST", "http://dls1.nintendowifi.net/download", strings.NewReader("x"))
	r.RemoteAddr = "198.51.100.9:1234"
	w := httptest.NewRecorder()
	if !forwardRoutedGame(w, r) || w.Body.String() != "upstream dls1.nintendowifi.net/download" {
		t.Fatalf("pinned client not forwarded with its Host: %q", w.Body.String())
	}

	r.RemoteAddr = "198.51.100.10:1234" // not pinned: served here
	if forwardRoutedGame(httptest.NewRecorder(), r) {
		t.Fatal("unpinned client was forwarded")
	}
}

// Everything through the reverse proxy shares its address, so a pin belongs to the forwarded client, not to the proxy.
func TestPinBehindReverseProxy(t *testing.T) {
	common.SetClientUpstream("203.0.113.7", "192.0.2.1:80")
	defer common.SetClientUpstream("203.0.113.7", "")

	r := httptest.NewRequest("GET", "http://dls1.nintendowifi.net/", nil)
	r.RemoteAddr = "10.126.200.1:40000"
	for header, want := range map[string]string{
		"203.0.113.7":              "203.0.113.7",
		"203.0.113.7, 203.0.113.8": "203.0.113.8", // only the last entry is the proxy's own word
		"":                         "10.126.200.1",
	} {
		r.Header.Set("X-Forwarded-For", header)
		if got := pinIP(r); got != want {
			t.Errorf("X-Forwarded-For %q: pinIP = %s, want %s", header, got, want)
		}
	}

	r.Header.Set("X-Forwarded-For", "203.0.113.9") // another visitor through the same proxy
	if forwardRoutedGame(httptest.NewRecorder(), r) {
		t.Fatal("one visitor's pin forwarded another's request")
	}

	r.RemoteAddr = "198.51.100.10:1234" // a direct client can't claim an address
	r.Header.Set("X-Forwarded-For", "203.0.113.7")
	if got := pinIP(r); got != "198.51.100.10" {
		t.Errorf("direct client: pinIP = %s", got)
	}
}

// Nintendo Video is served from here, so a pin left by another game on the same address must not forward its requests.
func TestNintendoVideoIsOwnHost(t *testing.T) {
	const host = "npdl.cdn.nintendowifi.net"
	if !nintendovideo.Enabled() && isOwnHost(host) {
		t.Fatal("own host before Nintendo Video is served")
	}
	dir, err := os.MkdirTemp("", "nv") // not t.TempDir: the rotation goroutine outlives the test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	t.Setenv("NINTENDOVIDEO_BOSS_KEY", "000102030405060708090a0b0c0d0e0f")
	nintendovideo.Start(common.Config{NintendoVideo: common.NintendoVideoConfig{DataDir: dir}})
	if !isOwnHost(host) || isOwnHost("naswii.nintendowifi.net") {
		t.Fatalf("isOwnHost(%s) = %v", host, isOwnHost(host))
	}
}

type fakeAddrConn struct {
	net.Conn
	peer string
}

func (c *fakeAddrConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP(c.peer), Port: 1}
}

func TestIsOwnHost(t *testing.T) {
	for host, want := range map[string]bool{"jwtb.yawfc.com": true, "wiimusic.quatricsoftware.com": true, "wus.wapp.wii.com": true, "MVDK.yawfc.com:443": true, "video.mariocube.com": true, "naswii.nintendowifi.net": false, "yawfc.com.evil.test": false} {
		if isOwnHost(host) != want {
			t.Errorf("isOwnHost(%q) != %v", host, want)
		}
	}
}
