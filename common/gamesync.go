package common

import (
	"net"
	"strings"
	"sync"
	"time"
)

// Game Sync (Pokemon Black/White and their sequels) goes to a replacement Global Link over HTTPS right after the
// console asks the NAS for a service token. That server has to see the token request and the connection that spends
// it come from one address, so when this server forwards the first it relays the second too. A DS names no host in
// its TLS hello, hence the short window on the console's address.
const (
	gameSyncWindow = 2 * time.Minute  // from the token request, and again from each relayed connection
	gameSyncLimit  = 15 * time.Minute // after the token request, whatever is relayed
)

type gameSyncClient struct{ until, limit time.Time }

var (
	gameSyncMu      sync.Mutex
	gameSyncServer  string
	gameSyncClients = map[string]gameSyncClient{}
	gameSyncNow     = time.Now
)

// The Black and White games, in every region.
var gameSyncGames = map[string]bool{"IRA": true, "IRB": true, "IRD": true, "IRE": true}

// SetGameSync sets the server Game Sync is relayed to, "host" or "host:port"; empty turns the relay off.
func SetGameSync(server string) {
	if server != "" {
		if _, _, err := net.SplitHostPort(server); err != nil {
			server = net.JoinHostPort(server, "443")
		}
	}
	gameSyncMu.Lock()
	defer gameSyncMu.Unlock()
	gameSyncServer = server
	clear(gameSyncClients)
}

// ExpectGameSync notes a NAS request this server is forwarding, and reports whether the console's next TLS
// connections will be relayed because of it: a Black or White game asking for a service token.
func ExpectGameSync(ip, gamecd, action string) bool {
	if len(gamecd) < 3 || !gameSyncGames[gamecd[:3]] || !strings.EqualFold(action, "svcloc") {
		return false
	}
	return armGameSync(ip)
}

// GameSyncStarting notes a console's "is the service up?" check, its first packet of a session, and reports whether
// its TLS connections will be relayed. Black and White ask as syachi2ds. The relay has to start here, before the
// login: a DS resumes its login's TLS session for Game Sync, and dropped the connection when this server had
// taken the login itself.
func GameSyncStarting(ip, gameName string) bool {
	return gameName == "syachi2ds" && armGameSync(ip)
}

func armGameSync(ip string) bool {
	gameSyncMu.Lock()
	defer gameSyncMu.Unlock()
	if gameSyncServer == "" || ip == "" {
		return false
	}
	now := gameSyncNow()
	for key, c := range gameSyncClients {
		if now.After(c.until) {
			delete(gameSyncClients, key)
		}
	}
	gameSyncClients[ip] = gameSyncClient{now.Add(gameSyncWindow), now.Add(gameSyncLimit)}
	return true
}

// GameSyncTarget returns where to relay a TLS connection from ip, or "" to handle it as usual.
func GameSyncTarget(ip string) string {
	gameSyncMu.Lock()
	defer gameSyncMu.Unlock()
	c, ok := gameSyncClients[ip]
	now := gameSyncNow()
	if !ok || now.After(c.until) || now.After(c.limit) {
		delete(gameSyncClients, ip)
		return ""
	}
	c.until = now.Add(gameSyncWindow)
	gameSyncClients[ip] = c
	return gameSyncServer
}
