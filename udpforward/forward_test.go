package udpforward

import (
	"encoding/binary"
	"net"
	"net/netip"
	"testing"
	"time"
)

var lo = netip.MustParseAddr("127.0.0.1")

type console struct {
	*net.UDPConn
	t *testing.T
}

func newConsole(t *testing.T, ip string) console {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(ip)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return console{c, t}
}

func (c console) to(port uint16, d []byte) {
	c.WriteToUDPAddrPort(d, netip.AddrPortFrom(lo, port))
}

// want reads one datagram; it must be d and come from the relay port. nil = nothing may arrive.
func (c console) want(port uint16, d []byte) {
	c.t.Helper()
	wait := time.Second
	if d == nil {
		wait = 100 * time.Millisecond
	}
	c.SetReadDeadline(time.Now().Add(wait))
	b := make([]byte, 2048)
	n, from, err := c.ReadFromUDPAddrPort(b)
	if d == nil {
		if err == nil {
			c.t.Fatalf("got %x, want nothing", b[:n])
		}
		return
	}
	if err != nil || string(b[:n]) != string(d) || from.Port() != port {
		c.t.Fatalf("got %x from port %d (%v), want %x from %d", b[:n], from.Port(), err, d, port)
	}
}

// stop ends a pair and waits for it, so no pair is left when a test changes the limits.
func stop(p *Pair) {
	p.Close()
	<-p.Done()
}

// needLoopback skips the test when the system has no such loopback address. macOS only has 127.0.0.1 unless it is
// added with: sudo ifconfig lo0 alias 127.0.0.2
func needLoopback(t *testing.T, ip string) {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(ip)})
	if err != nil {
		t.Skipf("cannot bind %s, add it to the loopback interface first: %v", ip, err)
	}
	c.Close()
}

func ping(cookie uint32, got byte) []byte {
	d := append(append([]byte{}, magic...), 3, 7)
	d = binary.BigEndian.AppendUint32(d, cookie)
	return append(d, 0, 0, 0, 0, 0, 0, got, 0)
}

func TestPair(t *testing.T) {
	needLoopback(t, "127.0.0.2")
	f := &Forwarder{Bind: lo, Low: 39100, Top: 39120, MaxPairs: 8}
	p, err := f.Open(7, lo, lo) // both consoles behind one public IP
	if err != nil {
		t.Fatal(err)
	}
	defer stop(p)
	a, b, x := newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.2")

	x.to(p.Port, ping(7, 0))     // right cookie, wrong IP
	a.to(p.Port, ping(8, 0))     // wrong cookie
	a.to(p.Port, []byte("game")) // no ping yet
	a.to(p.Port, ping(7, 0))     // held: b is not known
	a.want(p.Port, nil)
	b.to(p.Port, ping(7, 1))
	a.want(p.Port, ping(7, 1))
	b.want(p.Port, ping(7, 0)) // the held ping
	big := make([]byte, 1472)
	big[0], big[1471] = 0xfe, 9
	a.to(p.Port, big)
	b.want(p.Port, big)
	b.to(p.Port, []byte{1})
	a.want(p.Port, []byte{1})
	x.to(p.Port, []byte("game"))
	a.want(p.Port, nil)
	b.want(p.Port, nil)
	x.want(p.Port, nil)
}

// Three players: every console sees each peer at its own port.
func TestMesh(t *testing.T) {
	f := &Forwarder{Bind: lo, Low: 39130, Top: 39150, MaxPairs: 3}
	c := []console{newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.1")}
	ports := map[[2]int]uint16{}
	for _, k := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
		p, err := f.Open(9, lo, lo)
		if err != nil {
			t.Fatal(err)
		}
		defer stop(p)
		ports[k] = p.Port
		c[k[0]].to(p.Port, ping(9, 0))
		c[k[1]].to(p.Port, ping(9, 1))
		c[k[0]].want(p.Port, ping(9, 1))
		c[k[1]].want(p.Port, ping(9, 0))
	}
	if _, err := f.Open(9, lo, lo); err == nil {
		t.Fatal("MaxPairs not kept")
	}
	c[2].to(ports[[2]int{0, 2}], []byte("to 0"))
	c[0].want(ports[[2]int{0, 2}], []byte("to 0"))
	c[1].want(0, nil)
	if len(ports) != 3 || ports[[2]int{0, 1}] == ports[[2]int{0, 2}] {
		t.Fatal("ports not separate", ports)
	}
}

func TestReturnLimitAndPortRest(t *testing.T) {
	oldS, oldM := StaleAfter, MaxPerSec
	needLoopback(t, "127.0.0.2")
	StaleAfter, MaxPerSec = 150*time.Millisecond, 50
	defer func() { StaleAfter, MaxPerSec = oldS, oldM }() // runs last: the pair is stopped below
	f := &Forwarder{Bind: lo, Low: 39160, Top: 39160, MaxPairs: 8}
	p, err := f.Open(5, lo, netip.MustParseAddr("127.0.0.2"))
	if err != nil {
		t.Fatal(err)
	}
	defer stop(p) // also on a failed check, so the pair never outlives the test
	a, a2, b := newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.2")
	a.to(p.Port, ping(5, 0))
	b.to(p.Port, ping(5, 0))
	a.want(p.Port, ping(5, 0))
	b.want(p.Port, ping(5, 0))
	a2.to(p.Port, ping(5, 1)) // a is live: no takeover
	b.want(p.Port, nil)
	time.Sleep(200 * time.Millisecond)
	a2.to(p.Port, ping(5, 1)) // a went silent
	b.want(p.Port, ping(5, 1))
	b.to(p.Port, []byte("hi"))
	a2.want(p.Port, []byte("hi"))

	for i := 0; i < 300; i++ {
		b.to(p.Port, []byte{2})
	}
	got := 0
	for {
		a2.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		if _, _, err := a2.ReadFromUDPAddrPort(make([]byte, 9)); err != nil {
			break
		}
		got++
	}
	if got == 0 || got > 2*MaxPerSec { // the burst can cross one second boundary
		t.Fatal("limit let through", got)
	}
	stop(p)
	time.Sleep(50 * time.Millisecond)
	if _, err := f.Open(6, lo, lo); err == nil {
		t.Fatal("port reused without a rest")
	}
}

func ended(p *Pair, wait time.Duration) bool {
	select {
	case <-p.Done():
		return true
	case <-time.After(wait):
		return false
	}
}

func TestTimeoutsAndLargePackets(t *testing.T) {
	oldI, oldS := IdleTimeout, SetupLimit
	IdleTimeout, SetupLimit = 2500*time.Millisecond, 500*time.Millisecond
	f := &Forwarder{Bind: lo, Low: 39170, Top: 39180, MaxPairs: 8}
	alone, err := f.Open(1, lo, lo)
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.Open(2, lo, lo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { // after both have ended, so nothing reads the limits
		stop(alone)
		stop(p)
		IdleTimeout, SetupLimit = oldI, oldS
	}()
	a, b := newConsole(t, "127.0.0.1"), newConsole(t, "127.0.0.1")
	a.to(alone.Port, ping(1, 0))
	a.to(p.Port, ping(2, 0))
	b.to(p.Port, ping(2, 0))
	a.want(p.Port, ping(2, 0))
	b.want(p.Port, ping(2, 0))
	a.to(p.Port, make([]byte, 2500))
	b.want(p.Port, nil)
	if !ended(alone, 2*time.Second) {
		t.Fatal("a pair with one console stayed open")
	}
	a.to(p.Port, []byte("still here"))
	b.want(p.Port, []byte("still here"))
	if ended(p, 1500*time.Millisecond) {
		t.Fatal("a live pair was closed")
	}
	if !ended(p, 4*time.Second) {
		t.Fatal("a quiet pair stayed open")
	}
}
