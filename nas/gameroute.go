package nas

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// forwardRoutedGame passes a request to another revival when its game (NAS) or its client
// (everything else) is routed there by <gameRoutes>. Returns false to handle it here.
func forwardRoutedGame(w http.ResponseWriter, r *http.Request) bool {
	ip := common.HostOf(r.RemoteAddr)
	var upstream string
	if r.URL.Path == "/ac" || r.URL.Path == "/pr" {
		// Every NAS request names its game, so re-decide (and re-pin the client) on each one.
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			return false
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		form, _ := url.ParseQuery(string(body))
		gamecd, _ := common.Base64DwcEncoding.DecodeString(form.Get("gamecd"))
		route := common.RouteForGameCode(string(gamecd))
		if route != nil {
			upstream = route.Pin()
		} else {
			upstream = common.FallbackPin(string(gamecd))
		}
		common.SetClientUpstream(ip, upstream)
		if route != nil && route.LocalNAS {
			return false // the login is ours; the client's other connections still follow it to the upstream
		}
	} else {
		upstream = common.ClientUpstream(ip)
	}
	if upstream == "" {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	// A Wiimmfi-patched disc asks for naswii.wiimmfi.de, which a revival's DNS resolves to Wiimmfi itself; look up the Nintendo name instead.
	lookup := host
	if host == "naswii.wiimmfi.de" {
		lookup = "naswii.nintendowifi.net"
	}
	if upstream = common.UpstreamFor(upstream, lookup); upstream == "" {
		logging.Error(getModuleName(r), "Could not resolve", aurora.Cyan(host), "for a routed game")
		replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
		return true
	}

	logging.Info(getModuleName(r), "Forwarding", aurora.Cyan(r.Host+r.URL.Path), "to", aurora.Cyan(upstream))
	proxy := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(&url.URL{Scheme: "http", Host: upstream})
			p.Out.Host = p.In.Host // the upstream serves the same Nintendo hostnames
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logging.Error(getModuleName(r), "Upstream", aurora.Cyan(upstream), "error:", err)
			replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
		},
	}
	proxy.ServeHTTP(w, r)
	return true
}

// proxiedConn reads through r (which may hold bytes peeked past a PROXY header) and reports the
// client address given in that header.
type proxiedConn struct {
	net.Conn
	r      *bufio.Reader
	remote net.Addr
}

func (c *proxiedConn) Read(b []byte) (int, error) { return c.r.Read(b) }

func (c *proxiedConn) RemoteAddr() net.Addr {
	if c.remote != nil {
		return c.remote
	}
	return c.Conn.RemoteAddr()
}

// withProxyHeader consumes an optional PROXY v1 line ("PROXY TCP4 src dst sport dport"), as sent by
// tools/l4front, so wwfc sees the real client address. Only trusted from private/loopback peers.
func withProxyHeader(conn net.Conn) *proxiedConn {
	c := &proxiedConn{Conn: conn, r: bufio.NewReader(conn)}
	peer, ok := conn.RemoteAddr().(*net.TCPAddr)
	if !ok || !(peer.IP.IsPrivate() || peer.IP.IsLoopback()) {
		return c
	}
	if b, err := c.r.Peek(6); err != nil || string(b) != "PROXY " {
		return c
	}
	line, err := c.r.ReadString('\n')
	if err != nil {
		return c
	}
	f := strings.Fields(line)
	if len(f) == 6 {
		if ip := net.ParseIP(f[2]); ip != nil {
			port, _ := strconv.Atoi(f[4])
			c.remote = &net.TCPAddr{IP: ip, Port: port}
		}
	}
	return c
}
