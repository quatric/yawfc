package qr2

import (
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// A client whose NAS login was forwarded to another revival (a <gameRoutes> entry or the <fallbackDNS> hand-off) is
// logged in over there, not here, so its QR2 packets mean nothing to this server ("dwc_pid is not logged in"). They
// are relayed to that revival's master server instead, and its replies sent back from our port, which is where the
// game expects them from. Without this the game reports error 84020 (master server down or UDP blocked).

const (
	// relayMasterHost is the name a client's master server lookup resolves; a DNS-pinned client's revival says where.
	relayMasterHost = "master.gs.nintendowifi.net"

	// relayIdle is how long a relay lives without a packet in either direction.
	relayIdle = 2 * time.Minute
)

// relayPort is the upstream's QR2 port, the same as ours. A variable so a test can point it at a local socket.
var relayPort = "27900"

type relaySession struct {
	up   net.Conn     // UDP socket connected to the upstream's master server
	last atomic.Int64 // unix nanoseconds of the last packet in either direction
}

var (
	relayMu sync.Mutex
	relays  = map[string]*relaySession{} // client "ip:port" -> its relay
)

// tryRelay relays a QR2 packet to the upstream its sender is pinned to and reports whether it took the packet. A client
// with a relay already running keeps it after its pin expires, so a long session isn't cut off halfway.
func tryRelay(conn net.PacketConn, addr net.UDPAddr, packet []byte) bool {
	pin := common.ClientUpstream(common.HostOf(addr.String()))
	if pin == "" && !hasRelay(addr.String()) {
		return false
	}

	waitGroup.Add(1)
	go func() {
		defer waitGroup.Done()
		relayPacket(conn, addr, packet, pin)
	}()
	return true
}

func hasRelay(key string) bool {
	relayMu.Lock()
	defer relayMu.Unlock()
	_, ok := relays[key]
	return ok
}

func relayPacket(conn net.PacketConn, addr net.UDPAddr, packet []byte, pin string) {
	moduleName := "QR2:" + addr.String()
	key := addr.String()

	relayMu.Lock()
	s := relays[key]
	relayMu.Unlock()

	if s == nil {
		if pin == "" {
			return
		}
		upstream := common.UpstreamFor(pin, relayMasterHost)
		if upstream == "" {
			// Warn, not Error: one line per packet would flood Sentry while an upstream's DNS is down.
			logging.Warn(moduleName, "Could not resolve", aurora.Cyan(relayMasterHost), "for a routed client")
			return
		}
		target := net.JoinHostPort(upstream, relayPort)
		up, err := net.Dial("udp", target)
		if err != nil {
			logging.Warn(moduleName, "Could not reach", aurora.Cyan(target), "for a routed client:", err)
			return
		}

		fresh := &relaySession{up: up}
		fresh.last.Store(time.Now().UnixNano())

		relayMu.Lock()
		if s = relays[key]; s == nil {
			relays[key] = fresh
			s = fresh
			relayMu.Unlock()
			logging.Info(moduleName, "Relaying QR2 to", aurora.Cyan(target))
			waitGroup.Add(1)
			go fresh.readReplies(conn, addr, key)
		} else {
			// Another packet from this client created the relay while this one was resolving.
			relayMu.Unlock()
			_ = up.Close()
		}
	}

	s.last.Store(time.Now().UnixNano())
	if _, err := s.up.Write(packet); err != nil {
		logging.Warn(moduleName, "QR2 relay write failed:", err)
	}
}

// readReplies sends the upstream's answers back to the client until the relay is idle or its socket fails.
func (s *relaySession) readReplies(conn net.PacketConn, addr net.UDPAddr, key string) {
	defer waitGroup.Done()
	defer s.remove(key)

	buf := make([]byte, 2048)
	for {
		if err := s.up.SetReadDeadline(time.Now().Add(relayIdle)); err != nil {
			return
		}
		n, err := s.up.Read(buf)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() && time.Since(time.Unix(0, s.last.Load())) < relayIdle {
				continue // the client was heard from since this wait began
			}
			return
		}

		s.last.Store(time.Now().UnixNano())
		_, _ = conn.WriteTo(buf[:n], &addr)
	}
}

func (s *relaySession) remove(key string) {
	relayMu.Lock()
	if relays[key] == s {
		delete(relays, key)
	}
	relayMu.Unlock()
	_ = s.up.Close()
}

// closeRelays ends every relay; each one's reader then returns and drops itself.
func closeRelays() {
	relayMu.Lock()
	defer relayMu.Unlock()
	for _, s := range relays {
		_ = s.up.Close()
	}
}
