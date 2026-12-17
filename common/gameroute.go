package common

import (
	"context"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

// GameRoute sends a game to another revival's server. A NAS request whose gamecd starts with
// GameCode is forwarded to Upstream, and every other connection from that client (other HTTP
// hosts, GameSpy ports) follows it there for routeTTL after its last NAS request.
type GameRoute struct {
	GameCode string `xml:"gamecd,attr"`   // game code or prefix, e.g. "UOR" = WarioWare: D.I.Y. (all regions)
	Upstream string `xml:"upstream,attr"` // host or IP of that game's server, same ports as ours
	LocalNAS bool   `xml:"localnas,attr"` // answer the NAS login (/ac, /pr) here, forward only the rest
	// HTTPS forwards the NAS login (/ac, /pr) to Upstream over TLS (1.0 and up, certificate unchecked) instead of plain
	// HTTP, for a revival whose NAS only answers HTTPS (Sudomemo). The client's TLS is terminated here as usual.
	HTTPS bool `xml:"https,attr"`
	// DNSDirect lists the client in <dnsHintsFile> after each login, so the DNS answers its NAS lookup with the game's
	// own server and the console's retry reaches it directly. For a server that must see the console itself (Sudomemo).
	DNSDirect bool `xml:"dnsdirect,attr"`
	// DNS server of a revival that runs its own (Call of Duty, Rock Band 3): instead of a fixed Upstream, each
	// host the client asks for is sent wherever that server says it lives.
	DNS string `xml:"dns,attr"`
}

// dnsPin marks a client pin that resolves hosts through a revival's DNS server instead of naming an upstream.
const dnsPin = "dns="

// Pin is what a client is pinned to for this route.
func (r *GameRoute) Pin() string {
	if r.DNS != "" {
		return dnsPin + r.DNS
	}
	return r.Upstream
}

// UpstreamFor turns a client pin into the server to dial for host ("" when it cannot be resolved).
func UpstreamFor(pin, host string) string {
	server, ok := strings.CutPrefix(pin, dnsPin)
	if !ok {
		return pin
	}
	ip, err := ResolveVia(server, host)
	if err != nil {
		return ""
	}
	return ip
}

type dnsAnswer struct {
	ip    string
	until time.Time
}

var dnsCache sync.Map // server+" "+host -> dnsAnswer

// ResolveVia looks host up on the given DNS server (port 53 unless one is given), cached for 10 minutes.
func ResolveVia(server, host string) (string, error) {
	key := server + " " + host
	if a, ok := dnsCache.Load(key); ok && time.Now().Before(a.(dnsAnswer).until) {
		return a.(dnsAnswer).ip, nil
	}
	if _, _, err := net.SplitHostPort(server); err != nil {
		server = net.JoinHostPort(server, "53")
	}
	res := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ips, err := res.LookupIP(ctx, "ip4", host)
	if err != nil {
		return "", err
	}
	if len(ips) == 0 {
		return "", &net.DNSError{Err: "no A record", Name: host, Server: server}
	}
	dnsCache.Store(key, dnsAnswer{ips[0].String(), time.Now().Add(10 * time.Minute)})
	return ips[0].String(), nil
}

const routeTTL = 30 * time.Minute

type routedClient struct {
	upstream string
	until    time.Time
}

var (
	routedMu      sync.Mutex
	routedClients = map[string]routedClient{}
)

// RouteForGameCode returns the route configured for gamecd, or nil to serve it here.
func RouteForGameCode(gamecd string) *GameRoute {
	for _, r := range GetConfig().GameRoutes {
		if r.GameCode != "" && strings.HasPrefix(gamecd, r.GameCode) {
			r := r
			return &r
		}
	}
	return nil
}

// FallbackPin is the DNS pin for a game that has no route and isn't one of <localGames>, or "" to serve it here.
func FallbackPin(gamecd string) string {
	return FallbackPinFor(gamecd, false)
}

// FallbackPinFor is FallbackPin for a client known to be a DS (ds) or not: a DS goes to <fallbackDNSDS> when it is set.
func FallbackPinFor(gamecd string, ds bool) string {
	c := GetConfig()
	dns := c.FallbackDNS
	if ds && c.FallbackDNSDS != "" && dns != "" {
		dns = c.FallbackDNSDS
	}
	return fallbackPin(dns, c.LocalGames, gamecd)
}

func fallbackPin(fallbackDNS string, localGames []string, gamecd string) string {
	if fallbackDNS == "" || len(gamecd) < 3 {
		return ""
	}
	for _, g := range localGames {
		if g != "" && strings.HasPrefix(gamecd, g) {
			return ""
		}
	}
	return dnsPin + fallbackDNS
}

// WiimmfiHostPin is the pin for a client that asks for one of Wiimmfi's own names (a Wiimmfi-patched game: the CA
// download at ca.nas.wiimmfi.de, then HTTPS and GameSpy hosts under wiimmfi.de), or "" for any other host or when no
// fallback DNS is configured. Such a client is talking to Wiimmfi, so everything it does follows it there.
func WiimmfiHostPin(host string) string {
	return wiimmfiHostPin(GetConfig().FallbackDNS, host)
}

func wiimmfiHostPin(fallbackDNS, host string) string {
	if fallbackDNS == "" || !isWiimmfiHost(host) {
		return ""
	}
	return dnsPin + fallbackDNS
}

// isWiimmfiHost reports whether host (optionally with a port) is wiimmfi.de or one of its subdomains, the names a
// Wiimmfi-patched game asks for.
func isWiimmfiHost(host string) bool {
	host = strings.ToLower(host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host == "wiimmfi.de" || strings.HasSuffix(host, ".wiimmfi.de")
}

// SetClientUpstream pins (or with upstream "" unpins) a client IP to an upstream server.
func SetClientUpstream(ip, upstream string) {
	routedMu.Lock()
	defer routedMu.Unlock()
	if upstream == "" {
		delete(routedClients, ip)
		return
	}
	routedClients[ip] = routedClient{upstream, time.Now().Add(routeTTL)}
}

// ClientUpstream returns the upstream a client IP is pinned to, or "".
func ClientUpstream(ip string) string {
	routedMu.Lock()
	defer routedMu.Unlock()
	c, ok := routedClients[ip]
	if !ok {
		return ""
	}
	if time.Now().After(c.until) {
		delete(routedClients, ip)
		return ""
	}
	return c.upstream
}

// HostOf returns the IP part of a host:port address.
func HostOf(addr string) string {
	if h, _, err := net.SplitHostPort(addr); err == nil {
		return h
	}
	return addr
}

// PipeTCP joins conn to a new connection to addr until either side closes.
func PipeTCP(conn net.Conn, addr string) {
	_, _, _ = PipeTCPStats(conn, addr)
}

// PipeTCPStats is PipeTCP that reports the bytes sent to addr and received from it, and the dial error.
func PipeTCPStats(conn net.Conn, addr string) (sent, received int64, err error) {
	defer conn.Close()
	up, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return 0, 0, err
	}
	defer up.Close()
	done := make(chan struct{}, 2)
	go func() { sent, _ = io.Copy(up, conn); done <- struct{}{} }()
	go func() { received, _ = io.Copy(conn, up); done <- struct{}{} }()
	<-done
	return sent, received, nil
}

var (
	clientHostMu sync.Mutex
	clientHosts  = map[string]string{}
)

// SetClientHost remembers the Wiimmfi host a pinned client last asked for over HTTP, which is where its next HTTPS
// connection (it names no host at the TCP level) is going.
func SetClientHost(ip, host string) {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	clientHostMu.Lock()
	if host == "" {
		delete(clientHosts, ip)
	} else {
		clientHosts[ip] = strings.ToLower(host)
	}
	clientHostMu.Unlock()
}

// NoteClientLoginHost records the host a client just logged in to (a Wiimmfi-patched game: naswii.wiimmfi.de; a DS:
// nas.nintendowifi.net), which is where its next TLS connection (it names no host at the TCP level) is going. A later
// login by another console behind the same address replaces it.
func NoteClientLoginHost(ip, host string) {
	SetClientHost(ip, host)
}

// TLSPassthroughHost returns the host whose server a pinned client's TLS connection is piped to untouched, or "" when
// the connection is terminated here instead. The exception is a client handed to Wiimmfi (fallbackDNS) without having
// asked for a wiimmfi.de name: that is a DS or an unpatched game, whose SSLv3 hello Wiimmfi's servers refuse (error
// 20100). Our own TLS takes it, and the login is forwarded to Wiimmfi as plain HTTP. A Wiimmfi-patched game expects
// Wiimmfi's certificate and is piped through, as is a client routed to any other upstream.
func TLSPassthroughHost(pin, clientHost string, fallbackDNS ...string) string {
	if pin == "" {
		return ""
	}
	for _, dns := range fallbackDNS {
		if dns != "" && pin == dnsPin+dns && !isWiimmfiHost(clientHost) {
			return ""
		}
	}
	if clientHost == "" {
		return "naswii.nintendowifi.net"
	}
	return clientHost
}

// ClientHost returns the host SetClientHost recorded for ip, or "".
func ClientHost(ip string) string {
	clientHostMu.Lock()
	defer clientHostMu.Unlock()
	return clientHosts[ip]
}
