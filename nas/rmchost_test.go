package nas

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"wwfc/common"
)

func TestRewriteRMCHost(t *testing.T) {
	for _, tc := range []struct {
		gamecd, host, want string
	}{
		{"RMCJ", "naswii.nintendowifi.net", "naswii.wiimmfi.de"},
		{"RMCE", "naswii.nintendowifi.net:80", "naswii.wiimmfi.de:80"},
		{"RMCP", "NASWII.nintendowifi.net", "naswii.wiimmfi.de"},
		{"RMCJ", "naswii.wiimmfi.de", "naswii.wiimmfi.de"},
		{"RMCJ", "nas.nintendowifi.net", "nas.nintendowifi.net"},
		{"RMCJ", "naswii.nintendowifi.net.evil.com", "naswii.nintendowifi.net.evil.com"},
		{"RSBE", "naswii.nintendowifi.net", "naswii.nintendowifi.net"},
		{"", "naswii.nintendowifi.net", "naswii.nintendowifi.net"},
	} {
		r := &http.Request{Host: tc.host}
		rewriteRMCHost(r, tc.gamecd)
		if r.Host != tc.want {
			t.Errorf("gamecd %q host %q: got %q, want %q", tc.gamecd, tc.host, r.Host, tc.want)
		}
	}
}

var (
	testUpstream     atomic.Value // http.HandlerFunc answering as the routed-to server
	testUpstreamAddr string
	testTLSUpstream  atomic.Value // http.HandlerFunc answering as an HTTPS-only routed-to server (KGU)
	testConfigOnce   sync.Once
)

// useUpstream routes RMC* and UOR* games to a local test server answering with h. GetConfig reads config.xml from the
// working directory once per process, so the first caller writes it.
func useUpstream(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	testUpstream.Store(h)
	testConfigOnce.Do(func() {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			testUpstream.Load().(http.HandlerFunc)(w, r)
		}))
		testUpstreamAddr = srv.Listener.Addr().String() // lives as long as the test binary
		tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			testTLSUpstream.Load().(http.HandlerFunc)(w, r)
		}))
		cfg := fmt.Sprintf(`<config><gameRoutes><route gamecd="RMC" upstream=%q/><route gamecd="UOR" upstream=%q/><route gamecd="WA4" upstream=%q/><route gamecd="KGU" upstream=%q https="true"/><route gamecd="KGD" upstream=%q https="true" dnsdirect="true"/></gameRoutes></config>`,
			testUpstreamAddr, testUpstreamAddr, testUpstreamAddr, tlsSrv.Listener.Addr().String(), tlsSrv.Listener.Addr().String())
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "config.xml"), []byte(cfg), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		common.GetConfig() // load it while the file is there
	})
	return testUpstreamAddr
}

func nasLogin(ip, gamecd string) (*http.Request, string) {
	body := "gamecd=" + common.Base64DwcEncoding.EncodeToString([]byte(gamecd)) + "&unitcd=MQ**"
	r := httptest.NewRequest(http.MethodPost, "http://naswii.nintendowifi.net/ac", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.RemoteAddr = ip + ":4000"
	r.Host = "naswii.nintendowifi.net"
	return r, body
}

func noLocalNAS(t *testing.T) {
	t.Helper()
	old := serveLocalNAS
	serveLocalNAS = func(w http.ResponseWriter, r *http.Request) { t.Error("login answered locally, want forwarded") }
	t.Cleanup(func() { serveLocalNAS = old })
}

// The Host goes upstream as naswii.wiimmfi.de, but the client's TLS connection follows the host it really logged in to:
// a wiimmfi.de name makes that TLS get piped to Wiimmfi, which refuses a Wii's SSLv3 hello (error 20100).
func TestRMCLoginForwardedWithRewrittenHost(t *testing.T) {
	var sawHost string
	addr := useUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		sawHost = r.Host
		_, _ = io.WriteString(w, "upstream says hi")
	})
	noLocalNAS(t)
	r, _ := nasLogin("203.0.113.50", "RMCJ")
	rec := httptest.NewRecorder()
	if !forwardRoutedGame(rec, r) {
		t.Fatal("login not forwarded")
	}
	if rec.Code != 200 || rec.Body.String() != "upstream says hi" {
		t.Errorf("reply = %d %q", rec.Code, rec.Body.String())
	}
	if sawHost != "naswii.wiimmfi.de" {
		t.Errorf("upstream saw Host %q, want naswii.wiimmfi.de", sawHost)
	}
	if got := common.ClientHost("203.0.113.50"); got != "naswii.nintendowifi.net" {
		t.Errorf("recorded login host = %q, want naswii.nintendowifi.net", got)
	}
	if got := common.ClientUpstream("203.0.113.50"); got != addr {
		t.Errorf("client pinned to %q, want %q", got, addr)
	}
}

// When the upstream answers 904 (the game isn't patched for it) an RMC login is answered here instead, with the
// client's own request, and the client is unpinned so its GameSpy connections are served here as well.
func TestRMCLoginAnsweredLocallyWhenUpstreamWantsPatcher(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(904)
		_, _ = io.WriteString(w, "You have to update your game with the new patcher.")
	})
	old := serveLocalNAS
	t.Cleanup(func() { serveLocalNAS = old })
	var localBody, localHost string
	serveLocalNAS = func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		localBody, localHost = string(b), r.Host
		_, _ = io.WriteString(w, "local login")
	}
	r, body := nasLogin("203.0.113.51", "RMCE")
	rec := httptest.NewRecorder()
	if !forwardRoutedGame(rec, r) {
		t.Fatal("request not handled")
	}
	if rec.Code != 200 || rec.Body.String() != "local login" {
		t.Errorf("reply = %d %q, want the local handler's", rec.Code, rec.Body.String())
	}
	if localBody != body {
		t.Errorf("local handler got body %q, want %q", localBody, body)
	}
	if localHost != "naswii.nintendowifi.net" {
		t.Errorf("local handler got Host %q, want the client's own", localHost)
	}
	// The token our NAS issued is useless to the upstream's GPCM (error 61010), so nothing else may follow it there.
	if got := common.ClientUpstream("203.0.113.51"); got != "" {
		t.Errorf("client still pinned to %q after a local login, want unpinned", got)
	}
}

// A route with https="true" forwards the NAS login over TLS (the upstream's certificate is not Nintendo's, so it is not
// checked), and the client is pinned to the upstream like any other routed client.
func TestHTTPSRouteForwardsLoginOverTLS(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) { t.Error("plain HTTP upstream was used") })
	var sawTLS bool
	var sawHost, sawBody string
	testTLSUpstream.Store(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawTLS = r.TLS != nil
		sawHost = r.Host
		b, _ := io.ReadAll(r.Body)
		sawBody = string(b)
		_, _ = io.WriteString(w, "reximemo says hi")
	}))
	noLocalNAS(t)
	r, body := nasLogin("203.0.113.60", "KGUE")
	r.Host = "nas.nintendowifi.net"
	rec := httptest.NewRecorder()
	if !forwardRoutedGame(rec, r) {
		t.Fatal("login not forwarded")
	}
	if rec.Code != 200 || rec.Body.String() != "reximemo says hi" {
		t.Errorf("reply = %d %q", rec.Code, rec.Body.String())
	}
	if !sawTLS {
		t.Error("login reached the upstream without TLS")
	}
	if sawHost != "nas.nintendowifi.net" || sawBody != body {
		t.Errorf("upstream saw Host %q body %q", sawHost, sawBody)
	}
	if common.ClientUpstream("203.0.113.60") == "" {
		t.Error("client not pinned to the upstream")
	}
}

// A client pinned to a game's fixed-IP server still gets the connection test from here, not the game's server (which
// answers it with a redirect and fails the console's own connection test).
func TestConnTestStaysLocalForIPPinnedClient(t *testing.T) {
	addr := useUpstream(t, func(w http.ResponseWriter, r *http.Request) { t.Error("connection test was forwarded") })
	common.SetClientUpstream("203.0.113.61", addr)
	r := httptest.NewRequest(http.MethodGet, "http://conntest.nintendowifi.net/", nil)
	r.RemoteAddr = "203.0.113.61:4000"
	r.Host = "conntest.nintendowifi.net"
	if forwardRoutedGame(httptest.NewRecorder(), r) {
		t.Error("connection test was forwarded to the pinned upstream")
	}
	r.Host = "conntest.nintendowifi.net:80"
	if forwardRoutedGame(httptest.NewRecorder(), r) {
		t.Error("connection test with a port was forwarded")
	}
}

// A dnsdirect route's console reaches the game's server by DNS on its retry, so it must not stay pinned there: a different
// game it plays next from the same address would be piped to the wrong server.
func TestDNSDirectRouteDoesNotPinClient(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) { t.Error("plain HTTP upstream was used") })
	testTLSUpstream.Store(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "retry me") }))
	common.SetClientUpstream("203.0.113.62", "198.51.100.9") // left over from an earlier login
	noLocalNAS(t)
	r, _ := nasLogin("203.0.113.62", "KGDE")
	rec := httptest.NewRecorder()
	if !forwardRoutedGame(rec, r) {
		t.Fatal("login not forwarded")
	}
	if got := common.ClientUpstream("203.0.113.62"); got != "" {
		t.Errorf("client pinned to %q after a dnsdirect login, want unpinned", got)
	}
}

// Only RMC falls back; another routed game's 904 reaches the client as it is.
func TestOtherGame904NotAnsweredLocally(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(904) })
	noLocalNAS(t)
	r, _ := nasLogin("203.0.113.52", "UORE")
	rec := httptest.NewRecorder()
	forwardRoutedGame(rec, r)
	if rec.Code != 904 {
		t.Errorf("status = %d, want 904 passed through", rec.Code)
	}
}

// DIY-Fi's DLS1 only takes a token its own NAS issued, so a Showcase login is forwarded there and its download follows.
func TestShowcaseDownloadFollowsLogin(t *testing.T) {
	var saw []string
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		saw = append(saw, r.Host+r.URL.Path)
		_, _ = io.WriteString(w, "ok")
	})
	noLocalNAS(t)
	const ip = "198.51.100.44"
	defer common.SetClientUpstream(ip, "")

	login, _ := nasLogin(ip, "WA4E")
	if !forwardRoutedGame(httptest.NewRecorder(), login) {
		t.Fatal("Showcase login not forwarded")
	}
	dl := httptest.NewRequest(http.MethodPost, "http://dls1.nintendowifi.net/download", strings.NewReader("x"))
	dl.RemoteAddr = ip + ":4001"
	if !forwardRoutedGame(httptest.NewRecorder(), dl) {
		t.Fatal("Showcase download not forwarded")
	}
	want := "naswii.nintendowifi.net/ac dls1.nintendowifi.net/download"
	if got := strings.Join(saw, " "); got != want {
		t.Fatalf("upstream saw %q, want %q", got, want)
	}
}
