package common

import (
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
	defer conn.Close()
	up, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return
	}
	defer up.Close()
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(up, conn); done <- struct{}{} }()
	go func() { _, _ = io.Copy(conn, up); done <- struct{}{} }()
	<-done
}
