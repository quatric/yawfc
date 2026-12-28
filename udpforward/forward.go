// Package udpforward passes UDP datagrams between the two consoles of one NATNEG negotiation, unread and
// unchanged. One Pair = two consoles = one UDP port. It knows nothing about any game.
package udpforward

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"
)

var (
	IdleTimeout = 90 * time.Second // no traffic from either console: the match is over
	SetupLimit  = 60 * time.Second // both consoles must have shown up by then
	StaleAfter  = 5 * time.Second  // a silent console may come back from another port
	PortRest    = 2 * time.Minute  // a used port rests, so late packets never reach a new match
	MaxPerSec   = 600              // datagrams per console per second; measure your games, then tune
)

var magic = []byte{0xfd, 0xfc, 0x1e, 0x66, 0x6a, 0xb2}

// pingCookie returns the cookie of an NN_CONNECT_PING (type 7, 20 bytes or more).
func pingCookie(d []byte) (uint32, bool) {
	if len(d) < 20 || !bytes.Equal(d[:6], magic) || d[7] != 7 {
		return 0, false
	}
	return binary.BigEndian.Uint32(d[8:12]), true
}

type side struct {
	ip     netip.Addr     // public IP that NATNEG saw for this console
	addr   netip.AddrPort // its game socket, learned from its first ping
	last   time.Time
	held   []byte // its newest ping, kept until the other console is known
	second int64
	count  int
}

type Pair struct {
	conn   *net.UDPConn
	cookie uint32
	side   [2]side // used only by run
	Port   uint16
	done   chan struct{}
}

// Done is closed when the pair has ended and its port is no longer usable.
func (p *Pair) Done() <-chan struct{} { return p.done }

type Forwarder struct {
	Bind     netip.Addr // address to listen on
	Low, Top uint16     // port range, open in the firewall
	MaxPairs int

	mu   sync.Mutex
	next uint16
	open int
	rest map[uint16]time.Time
}

// Open starts a forwarder for one pair. Call it BEFORE sending NN_CONNECT, and put the server's public IP and
// Pair.Port in the NN_CONNECT of both consoles. ipA and ipB are the public IPs of the INITs with port type 0 (the
// game socket). If it returns an error, send the normal direct NN_CONNECT.
func (f *Forwarder) Open(cookie uint32, ipA, ipB netip.Addr) (*Pair, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.open >= f.MaxPairs {
		return nil, errors.New("forwarder full")
	}
	if f.rest == nil {
		f.rest = map[uint16]time.Time{}
	}
	now := time.Now()
	for n := int(f.Top) - int(f.Low) + 1; n > 0; n-- {
		if f.next < f.Low || f.next > f.Top {
			f.next = f.Low
		}
		port := f.next
		f.next++
		if now.Before(f.rest[port]) {
			continue
		}
		c, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(f.Bind, port)))
		if err != nil {
			continue // in use
		}
		p := &Pair{conn: c, cookie: cookie, Port: port, done: make(chan struct{})}
		p.side[0].ip, p.side[1].ip = ipA.Unmap(), ipB.Unmap()
		f.open++
		go func() {
			p.run()
			c.Close()
			f.mu.Lock()
			f.open--
			f.rest[port] = time.Now().Add(PortRest)
			f.mu.Unlock()
			close(p.done) // last: whoever sees Done may Open again at once and finds the slot free
		}()
		return p, nil
	}
	return nil, errors.New("no free port")
}

// Close ends the pair at once.
func (p *Pair) Close() { p.conn.Close() }

func (p *Pair) run() {
	buf := make([]byte, 2049) // DS packets are below 1500 bytes; larger ones than 2048 are dropped, never cut
	started, last := time.Now(), time.Now()
	for {
		p.conn.SetReadDeadline(time.Now().Add(time.Second))
		n, from, err := p.conn.ReadFromUDPAddrPort(buf)
		now := time.Now()
		both := p.side[0].addr.IsValid() && p.side[1].addr.IsValid()
		if now.Sub(last) > IdleTimeout || (!both && now.Sub(started) > SetupLimit) {
			return
		}
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			if errors.Is(err, net.ErrClosed) {
				return
			}
			time.Sleep(10 * time.Millisecond) // some systems report a closed remote port here; the match goes on
			continue
		}
		if n == len(buf) {
			continue
		}
		from = netip.AddrPortFrom(from.Addr().Unmap(), from.Port())
		d := buf[:n]
		i := p.who(d, from, now)
		if i < 0 {
			continue // a stranger: no answer, nothing stored
		}
		me, other := &p.side[i], &p.side[1-i]
		if s := now.Unix(); s != me.second {
			me.second, me.count = s, 0
		}
		if me.count++; me.count > MaxPerSec {
			continue
		}
		me.last, last = now, now
		if !other.addr.IsValid() {
			if _, ok := pingCookie(d); ok {
				me.held = append(me.held[:0], d...)
			}
			continue
		}
		p.conn.WriteToUDPAddrPort(d, other.addr)
		if other.held != nil { // the other console's ping came before this one was known
			p.conn.WriteToUDPAddrPort(other.held, me.addr)
			other.held = nil
		}
	}
}

// who says which console sent a datagram, or -1. A new address counts only when it sends a NATNEG ping with this
// pair's cookie from the public IP that NATNEG saw for that console.
func (p *Pair) who(d []byte, from netip.AddrPort, now time.Time) int {
	for i := range p.side {
		if p.side[i].addr == from {
			return i
		}
	}
	if c, ok := pingCookie(d); !ok || c != p.cookie {
		return -1
	}
	for i := range p.side { // a free place first (two consoles can share one public IP)
		if s := &p.side[i]; s.ip == from.Addr() && !s.addr.IsValid() {
			s.addr = from
			return i
		}
	}
	for i := range p.side { // else a console that went silent and came back from another port
		if s := &p.side[i]; s.ip == from.Addr() && now.Sub(s.last) > StaleAfter {
			s.addr = from
			return i
		}
	}
	return -1
}
