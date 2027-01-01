package nas

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/logging"
	"wwfc/nintendovideo"

	"github.com/logrusorgru/aurora/v3"
)

// isOwnHost reports whether host (optionally with a port) is one of this server's own sites, which no other revival
// knows of.
func isOwnHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(host)
	return strings.HasSuffix(host, ".yawfc.com") || host == "video.mariocube.com" || host == "wiimusic.quatricsoftware.com" ||
		host == "wus.wapp.wii.com" || host == "wus.wii.rc24.xyz" ||
		(nintendovideo.Enabled() && nintendovideo.HostRe.MatchString(host))
}

// pinIP is the address a client's upstream pin is kept under. Requests through the reverse proxy in front all connect from
// its one private address, so those go by the address the proxy appended to X-Forwarded-For; otherwise one visitor's pin
// would send everyone else's requests upstream too.
func pinIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" && common.IsInternalIP(r.RemoteAddr) {
		if last := strings.TrimSpace(fwd[strings.LastIndexByte(fwd, ',')+1:]); last != "" {
			return last
		}
	}
	return common.HostOf(r.RemoteAddr)
}

// forwardRoutedGame passes a request to another revival when its game (NAS) or its client
// (everything else) is routed there by <gameRoutes>. Returns false to handle it here.
func forwardRoutedGame(w http.ResponseWriter, r *http.Request) bool {
	if isMarioKartChannelHost(r.Host) {
		return false // the Channel's revived host has no server to forward to; mkc.go sends what needs to go upstream
	}
	if isOwnHost(r.Host) {
		return false // served here even for a client whose game is routed elsewhere
	}
	ip := pinIP(r)
	var upstream string
	var nasBody []byte      // a NAS login's body, kept to replay it here if the upstream refuses it
	origHost := r.Host      // as the client sent it, before rewriteRMCHost
	loginPin := ""          // the pin a forwarded NAS login takes again once the upstream accepts it
	localOnRefusal := false // answer the login here when the upstream says the game needs its patcher
	httpsNAS := false       // forward a NAS login over TLS, for an upstream whose NAS only answers HTTPS
	if r.URL.Path == "/ac" || r.URL.Path == "/pr" {
		// Every NAS request names its game, so re-decide (and re-pin the client) on each one.
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			return false
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		nasBody = body
		form, _ := url.ParseQuery(string(body))
		gamecd, _ := common.Base64DwcEncoding.DecodeString(form.Get("gamecd"))
		route := common.RouteForGameCode(string(gamecd))
		if route != nil {
			upstream = route.Pin()
		} else {
			upstream = common.FallbackPinFor(string(gamecd), isDSClient(r))
		}
		common.SetClientUpstream(ip, upstream)
		if strings.HasPrefix(string(gamecd), "YDQ") {
			common.NoteDQ9DNS(ip) // its downloads stay here, though the DNS sends their host to DIY-Fi
		}
		action, _ := common.Base64DwcEncoding.DecodeString(form.Get("action"))
		if upstream != "" && (route == nil || !route.LocalNAS) && common.ExpectGameSync(ip, string(gamecd), string(action)) {
			logging.Info(getModuleName(r), "Relaying this console's Game Sync")
		}
		if route == nil || !route.DNSDirect {
			loginPin = upstream
		}
		common.NoteClientLoginHost(ip, r.Host) // the client's TLS follows the host it really asked for, so note it before the rewrite
		rewriteRMCHost(r, string(gamecd))
		localOnRefusal = strings.HasPrefix(string(gamecd), "RMC")
		httpsNAS = route != nil && route.HTTPS && !route.LocalNAS
		if route != nil && route.DNSDirect {
			// The console's retry goes to the game's server by DNS, not through here, so nothing of its should follow it there
			// afterwards: another game on the same address would be piped to the wrong server.
			common.NoteDirectDNS(ip)
			common.SetClientUpstream(ip, "")
		}
		if route != nil && route.LocalNAS {
			return false // the login is ours; the client's other connections still follow it to the upstream
		}
	} else {
		upstream = common.ClientUpstream(ip)
		// A fixed-IP upstream is one game's server (RexiMemo), not a full revival: it answers the console's connection
		// test with a redirect, failing the system's own test (3DS/DSi error 003-3101). Serve that here.
		if !strings.HasPrefix(upstream, "dns=") && isConnTestHost(r.Host) {
			return false
		}
		// The race service's WiiConnect24 downloads are plain HTTP on the side; the client's next HTTPS connection is
		// still the login's, so they must not move the host its TLS follows.
		if common.WiimmfiHostPin(r.Host) != "" && !isRaceServiceHost(r.Host) {
			common.SetClientHost(ip, r.Host)
		}
		if upstream == "" {
			// A Wiimmfi-patched game starts with ca.nas.wiimmfi.de/ca, before any login names its game (and after a
			// restart there is no pin left): follow the host it asked for.
			if upstream = common.WiimmfiHostPin(r.Host); upstream != "" {
				common.SetClientUpstream(ip, upstream)
			}
		}
		// A console whose Mario Kart Wii login was answered here (Wiimmfi wanted the game patched, so it is unpinned) still
		// asks the race host for maindl, and nothing here can answer it: the Mario Kart Channel reports error 10312 when
		// it gets a 404. Fetch it from where Mario Kart Wii is sent, for this request only; the client stays unpinned.
		if upstream == "" && isMarioKartMainDL(r.Host, r.URL.Path) {
			upstream = mkcPin()
		}
		// The same for Mario Kart Wii's SAKE requests: without a pin, a ticket the upstream issued would be refused here
		// (LoginTicketInvalid, error 60000).
		if upstream == "" && isMarioKartSake(r) {
			upstream = mkcPin()
		}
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

	if serveSpecialGhostDownload(specialGhosts, w, r) {
		return true
	}

	logging.Info(getModuleName(r), "Forwarding", aurora.Cyan(r.Host+r.URL.Path), "to", aurora.Cyan(upstream),
		"("+r.Method, r.Proto, "user-agent", strconv.Quote(r.UserAgent()), "content-length", strconv.FormatInt(r.ContentLength, 10)+")")
	started := time.Now()
	scheme := "http"
	var transport http.RoundTripper
	if httpsNAS {
		scheme, transport = "https", legacyTLSTransport
	}
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(&url.URL{Scheme: scheme, Host: upstream})
			p.Out.Host = p.In.Host // the upstream serves the same Nintendo hostnames
		},
		ModifyResponse: func(resp *http.Response) error {
			logging.Info(getModuleName(r), "Upstream", aurora.Cyan(upstream), "answered", aurora.Cyan(r.URL.Path), resp.Status, "after", time.Since(started).Round(time.Millisecond))
			if err := addSpecialGhostsToMainDL(specialGhosts, r, resp); err != nil {
				return err
			}
			if r.URL.Path == "/ac" || r.URL.Path == "/pr" {
				logRoutedLogin(r, resp)
				if localOnRefusal && resp.StatusCode == statusNeedsPatcher {
					return errNeedsPatcher
				}
				repinAfterLogin(ip, loginPin, resp.StatusCode)
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, errNeedsPatcher) {
				// The game isn't patched for the upstream, so this server answers its NAS login instead. The token it issues
				// means nothing to the upstream's GameSpy servers (error 61010), so the client is unpinned and all its other
				// connections (GPCM, matchmaking, SAKE, ...) are served here too.
				common.SetClientUpstream(ip, "")
				logging.Notice(getModuleName(r), "Upstream", aurora.Cyan(upstream), "wants the game patched; answering", aurora.Cyan(r.URL.Path), "here")
				r.Body = io.NopCloser(bytes.NewReader(nasBody))
				r.ContentLength = int64(len(nasBody))
				r.Host = origHost
				serveLocalNAS(w, r)
				return
			}
			how := ""
			if errors.Is(err, context.Canceled) {
				how = " (the client closed its connection first)"
			}
			// A client giving up, or an upstream that is slow or unreachable, is not a fault of this server.
			log := logging.Error
			var netErr net.Error
			if errors.Is(err, context.Canceled) {
				log = logging.Info
			} else if errors.As(err, &netErr) && netErr.Timeout() {
				log = logging.Warn
			}
			log(getModuleName(r), "Upstream", aurora.Cyan(upstream), "error after", time.Since(started).Round(time.Millisecond), "on", r.URL.Path+":", err, how)
			replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
		},
	}
	proxy.ServeHTTP(w, r)
	return true
}

// legacyTLSTransport reaches an upstream NAS that only speaks what a DS/DSi does: TLS 1.0 with RSA key exchange and a
// certificate signed by Nintendo's old CA, none of which Go's client accepts by default. The certificate is not checked.
var legacyTLSTransport http.RoundTripper = &http.Transport{
	TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true, // #nosec G402 -- Nintendo's CA is not in any trust store; the connection is to a configured upstream
		MinVersion:         tls.VersionTLS10,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
			tls.TLS_RSA_WITH_AES_128_CBC_SHA, tls.TLS_RSA_WITH_AES_256_CBC_SHA,
		},
	},
	ForceAttemptHTTP2:     false,
	TLSHandshakeTimeout:   10 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
}

// isConnTestHost reports whether host (optionally with a port) is Nintendo's connection test host.
func isConnTestHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.EqualFold(host, "conntest.nintendowifi.net")
}

// isMarioKartSake reports whether r is a Mario Kart Wii SAKE request carrying another server's login ticket. It leaves
// the body readable.
func isMarioKartSake(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if r.Method != http.MethodPost || !strings.HasPrefix(strings.ToLower(host), "mariokartwii.sake.gs.") {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), r.Body))
	return err == nil && hasForeignTicket(body)
}

// repinAfterLogin pins the client again when the upstream accepts its NAS login. Pins are per address, so another
// console behind the same one can replace or clear the pin while the upstream is still answering, and the game's GPCM
// connection, which follows this answer, would then be served here and refused for its foreign token (DS error 61800).
func repinAfterLogin(ip, pin string, status int) {
	if pin != "" && status == http.StatusOK {
		common.SetClientUpstream(ip, pin)
	}
}

// isDSClient reports whether a request comes from a DS game: its network library is the Nitro WiFi SDK, where a Wii's
// is the RVL SDK.
func isDSClient(r *http.Request) bool {
	return strings.HasPrefix(r.UserAgent(), "Nitro WiFi SDK")
}

// logRoutedLogin records what a forwarded NAS login looked like and how the upstream answered, for finding out why an
// upstream rejects a client. It logs header names and values, the form's field names, and the reply's status and
// return code, but never the field values (identifiers, tokens).
func logRoutedLogin(r *http.Request, resp *http.Response) {
	var hdr []string
	for k, v := range r.Header {
		hdr = append(hdr, k+"="+strings.Join(v, ","))
	}
	sort.Strings(hdr)
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	resp.Body = io.NopCloser(bytes.NewReader(body))
	var fields []string
	if form, err := url.ParseQuery(string(body)); err == nil {
		for k := range form {
			fields = append(fields, k)
		}
		sort.Strings(fields)
	}
	rc := ""
	if form, err := url.ParseQuery(string(body)); err == nil {
		if b, err := common.Base64DwcEncoding.DecodeString(form.Get("returncd")); err == nil {
			rc = string(b)
		}
	}
	logging.Info(getModuleName(r), "Forwarded login:", r.Method, r.Proto, "headers", strings.Join(hdr, " | "),
		"-> reply", resp.Status, "returncd", rc, "fields", strings.Join(fields, ","), "reply headers", resp.Header)
}

// statusNeedsPatcher is the HTTP status Wiimmfi's NAS answers a login with ("You have to update your game with the new
// patcher") when the game isn't patched for it.
const statusNeedsPatcher = 904

var errNeedsPatcher = errors.New("upstream refused the login: game not patched")

// serveLocalNAS answers a NAS request here; a variable so tests can stand in for the real handlers.
var serveLocalNAS = func(w http.ResponseWriter, r *http.Request) { authMux.ServeHTTP(w, r) }

// rewriteRMCHost sets the Host of a Mario Kart Wii (RMC*) request from naswii.nintendowifi.net to
// naswii.wiimmfi.de, keeping any port. Other games and hosts are left alone.
func rewriteRMCHost(r *http.Request, gamecd string) {
	if !strings.HasPrefix(gamecd, "RMC") {
		return
	}
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host, port = r.Host, ""
	}
	if !strings.EqualFold(host, "naswii.nintendowifi.net") {
		return
	}
	r.Host = "naswii.wiimmfi.de"
	if port != "" {
		r.Host = net.JoinHostPort(r.Host, port)
	}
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
	if !ok || (!peer.IP.IsPrivate() && !peer.IP.IsLoopback()) {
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
