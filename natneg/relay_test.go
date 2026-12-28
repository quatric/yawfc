package natneg

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/xml"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"wwfc/common"
	"wwfc/qr2"
	"wwfc/udpforward"
)

const (
	addrA = "192.0.2.1:1000"
	addrB = "192.0.2.2:2000"
	addrC = "192.0.2.3:3000" // logged in, but not a test profile
	addrD = "192.0.2.4:4000" // not logged in
)

var testPlayers = map[string]uint32{addrA: 11, addrB: 22, addrC: 33}

// useFakeLookup stands in for the QR2 sessions: the listed addresses are logged-in players of one group.
func useFakeLookup(t *testing.T) {
	old := lookupPair
	lookupPair = func(a string, b string) (qr2.NATNEGPeer, qr2.NATNEGPeer, bool) {
		pa, okA := testPlayers[a]
		pb, okB := testPlayers[b]
		if !okA || !okB || pa == pb {
			return qr2.NATNEGPeer{}, qr2.NATNEGPeer{}, false
		}
		return qr2.NATNEGPeer{ProfileID: pa}, qr2.NATNEGPeer{ProfileID: pb}, true
	}
	t.Cleanup(func() { lookupPair = old })
}

// useRelay turns the relay on for a test, with the given settings file, and off again after it.
func useRelay(t *testing.T, settings string) *relayState {
	t.Helper()
	useFakeLookup(t)

	file := filepath.Join(t.TempDir(), "relay.xml")
	if settings != "" {
		if err := os.WriteFile(file, []byte(settings), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := &relayState{
		fwd:          &udpforward.Forwarder{Bind: netip.MustParseAddr("127.0.0.1"), Low: 39300, Top: 39340, MaxPairs: 20},
		publicIP:     "203.0.113.10",
		settingsFile: file,
		maxPerPlayer: 8,
		maxPerIP:     16,
		failed:       map[[2]uint32]time.Time{},
		perPlayer:    map[uint32]int{},
		perIP:        map[netip.Addr]int{},
	}
	relay.Store(r)
	t.Cleanup(func() { relay.Store(nil) })

	return r
}

func count(r *relayState, player uint32) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.perPlayer[player]
}

// closePairs ends every pair a session opened and waits for it.
func closePairs(t *testing.T, sessions ...*NATNEGSession) {
	t.Helper()
	t.Cleanup(func() {
		for _, session := range sessions {
			for _, entry := range session.relays {
				if entry.pair != nil {
					entry.pair.Close()
					<-entry.pair.Done()
				}
			}
		}
	})
}

func newPair(cookie uint32, game string, a string, b string) (*NATNEGSession, *NATNEGClient, *NATNEGClient) {
	session := &NATNEGSession{Open: true, Version: 3, Cookie: cookie, Clients: map[byte]*NATNEGClient{}}
	ca := &NATNEGClient{Cookie: cookie, Index: 0, ConnectingIndex: 0, Result: map[byte]byte{}, GameName: game, ServerIP: a}
	cb := &NATNEGClient{Cookie: cookie, Index: 1, ConnectingIndex: 1, Result: map[byte]byte{}, GameName: game, ServerIP: b}
	session.Clients[0], session.Clients[1] = ca, cb

	return session, ca, cb
}

func relayPort(t *testing.T, addr string) int {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host != "203.0.113.10" {
		t.Fatalf("not a relay address: %q (%v)", addr, err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 39300 || n > 39340 {
		t.Fatalf("port outside the relay range: %q", addr)
	}

	return n
}

func TestParseRelaySettings(t *testing.T) {
	settings, warnings, err := parseRelaySettings([]byte(`<natnegRelay everyone="true">
		<game name=" MarioKartDS " mode="Fallback"/>
		<game name="other" mode="always"/>
		<game name="odd" mode="sometimes"/>
		<game name="" mode="always"/>
		<testProfile>12</testProfile><testProfile>34</testProfile>
	</natnegRelay>`))
	if err != nil {
		t.Fatal(err)
	}
	if !settings.everyone || settings.modes["mariokartds"] != "fallback" || settings.modes["other"] != "always" ||
		settings.modes["odd"] != "off" || len(settings.modes) != 3 {
		t.Error("wrong modes", settings.modes, settings.everyone)
	}
	if !settings.testProfiles[12] || !settings.testProfiles[34] || len(settings.testProfiles) != 2 {
		t.Error("wrong test profiles", settings.testProfiles)
	}
	if len(warnings) != 2 {
		t.Error("want a warning for the unknown mode and for the nameless game, got", warnings)
	}

	off, _, err := parseRelaySettings([]byte(`<natnegRelay/>`))
	if err != nil || off.everyone || len(off.modes) != 0 {
		t.Error("an empty file must turn everything off", off, err)
	}
	for _, bad := range []string{``, `<natnegRelay>`, `<other/>`, `<natnegRelay><testProfile>x</testProfile></natnegRelay>`} {
		if _, _, err := parseRelaySettings([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestStartRelay(t *testing.T) {
	t.Cleanup(func() { relay.Store(nil) })

	for name, cfg := range map[string]common.NATNEGRelayConfig{
		"no public IP":      {},
		"public IP not v4":  {PublicIP: "2001:db8::1"},
		"public IP garbage": {PublicIP: "example.com"},
		"bind not v4":       {PublicIP: "203.0.113.10", Bind: "::"},
		"low port":          {PublicIP: "203.0.113.10", PortLow: 80, PortHigh: 90},
		"reversed range":    {PublicIP: "203.0.113.10", PortLow: 40000, PortHigh: 39000},
		"range too high":    {PublicIP: "203.0.113.10", PortLow: 40000, PortHigh: 70000},
	} {
		relay.Store(&relayState{}) // anything left from before must be switched off
		startRelay(cfg)
		if relay.Load() != nil {
			t.Error("relay on with:", name)
		}
	}

	startRelay(common.NATNEGRelayConfig{PublicIP: "203.0.113.10"})
	r := relay.Load()
	if r == nil {
		t.Fatal("relay off with a valid configuration")
	}
	if r.fwd.Low != 30000 || r.fwd.Top != 31999 || r.fwd.MaxPairs != 2000 || r.maxPerPlayer != 8 || r.maxPerIP != 16 ||
		r.settingsFile != "natneg_relay.xml" || r.fwd.Bind != netip.IPv4Unspecified() || r.publicIP != "203.0.113.10" {
		t.Error("wrong defaults", r.fwd, r.maxPerPlayer, r.maxPerIP, r.settingsFile)
	}
}

func TestSettingsAreReadLive(t *testing.T) {
	r := useRelay(t, `<natnegRelay><game name="g" mode="always"/></natnegRelay>`)
	recheck := func() *relaySettings {
		r.mu.Lock()
		r.lastCheck = time.Time{}
		r.mu.Unlock()
		return r.currentSettings()
	}

	if recheck().modes["g"] != "always" {
		t.Fatal("settings not read")
	}
	if r.currentSettings() != r.currentSettings() {
		t.Error("the file was read again at once")
	}

	write := func(data string) {
		if err := os.WriteFile(r.settingsFile, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`<natnegRelay><game name="g" mode="fallback"/><game name="h" mode="always"/></natnegRelay>`)
	if s := recheck(); s.modes["g"] != "fallback" || s.modes["h"] != "always" {
		t.Error("a change was not noticed", s.modes)
	}
	write(`<natnegRelay><game name="g" mode="always"`) // broken
	if s := recheck(); len(s.modes) != 0 {
		t.Error("a broken file must turn everything off", s.modes)
	}
	write(`<natnegRelay><game name="g" mode="always"/></natnegRelay>`)
	if recheck().modes["g"] != "always" {
		t.Error("a repaired file was not read")
	}
	if err := os.Remove(r.settingsFile); err != nil {
		t.Fatal(err)
	}
	if s := recheck(); len(s.modes) != 0 {
		t.Error("a missing file must turn everything off", s.modes)
	}
	write(`<natnegRelay><game name="g" mode="always"/></natnegRelay>`)
	if recheck().modes["g"] != "always" {
		t.Error("a file that came back was not read")
	}
}

func TestRelayIsOffByDefault(t *testing.T) {
	useFakeLookup(t)
	session, a, b := newPair(1, "game", addrA, addrB)

	if relay.Load() != nil {
		t.Fatal("the relay is on without configuration")
	}
	if got := session.relayEndpoint(a, b); got != "" || session.relays != nil {
		t.Error("relay off, but got", got)
	}

	// On, but nothing listed, an unknown game, a game that is off and a broken file: all direct.
	for name, settings := range map[string]string{
		"no file":      "",
		"empty":        `<natnegRelay everyone="true"/>`,
		"other game":   `<natnegRelay everyone="true"><game name="x" mode="always"/></natnegRelay>`,
		"game off":     `<natnegRelay everyone="true"><game name="game" mode="off"/></natnegRelay>`,
		"unknown mode": `<natnegRelay everyone="true"><game name="game" mode="x"/></natnegRelay>`,
		"broken":       `<natnegRelay everyone="true"><game name="game" mode="always"/>`,
	} {
		useRelay(t, settings)
		session, a, b := newPair(2, "game", addrA, addrB)
		if got := session.relayEndpoint(a, b); got != "" {
			t.Error(name+": relayed as", got)
		}
	}
}

func TestRelayAlways(t *testing.T) {
	r := useRelay(t, `<natnegRelay><game name="Game" mode="always"/><testProfile>11</testProfile><testProfile>22</testProfile></natnegRelay>`)

	session, a, b := newPair(7, "GAME", addrA, addrB)
	closePairs(t, session)
	addr := session.relayEndpoint(a, b)
	port := relayPort(t, addr)
	entry := session.relays[relayKey(0, 1)]
	if entry == nil || entry.pair == nil || int(entry.pair.Port) != port || entry.game != "game" {
		t.Fatal("no pair in the session", entry)
	}

	// A resend of the same NN_CONNECT, or the other direction, gets the same address and no second port.
	if again := session.relayEndpoint(a, b); again != addr {
		t.Error("a retry got another address", again)
	}
	if again := session.relayEndpoint(b, a); again != addr {
		t.Error("the other direction got another address", again)
	}
	if len(session.relays) != 1 || count(r, 11) != 1 || count(r, 22) != 1 {
		t.Error("a retry opened a second pair", session.relays)
	}

	// A pair with a player who is not a test profile, one who is not logged in, and one with an address that is not IPv4.
	for name, other := range map[string]string{"not a test profile": addrC, "not logged in": addrD, "no IPv4": "[2001:db8::1]:5"} {
		s, x, y := newPair(8, "game", addrA, other)
		if got := s.relayEndpoint(x, y); got != "" || s.relays != nil {
			t.Error(name+": relayed as", got)
		}
	}

	// A session that ends forgets the pair, but the forwarder goes on.
	t.Cleanup(func() {
		entry.pair.Close()
		<-entry.pair.Done()
	})
	closeSession("test", session)
	if session.relays != nil {
		t.Error("the session kept its relay pairs")
	}
	select {
	case <-entry.pair.Done():
		t.Error("the forwarder ended with the NATNEG session")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestRelayEveryone(t *testing.T) {
	useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)

	session, a, b := newPair(9, "game", addrA, addrC) // no test profiles at all
	closePairs(t, session)
	relayPort(t, session.relayEndpoint(a, b))
}

func TestRelayFallback(t *testing.T) {
	r := useRelay(t, `<natnegRelay><game name="game" mode="fallback"/><testProfile>11</testProfile><testProfile>22</testProfile></natnegRelay>`)

	// The first try is direct, and the session knows the pair for the report.
	first, a, b := newPair(21, "game", addrA, addrB)
	if got := first.relayEndpoint(a, b); got != "" {
		t.Fatal("fallback relayed the first try:", got)
	}
	if entry := first.relays[relayKey(0, 1)]; entry == nil || entry.pair != nil || entry.addr != "" {
		t.Fatal("the direct decision was not kept", entry)
	}
	if got := first.relayEndpoint(a, b); got != "" {
		t.Error("a retry changed the decision", got)
	}

	// A success is not remembered, a failure is, by profile ID and in either order.
	first.relayReport(0, 1, "game", 1)
	if r.recentlyFailed(11, 22) {
		t.Fatal("a success was remembered as a failure")
	}
	first.relayReport(1, 0, "game", 0)
	if !r.recentlyFailed(11, 22) || !r.recentlyFailed(22, 11) || r.recentlyFailed(11, 33) {
		t.Fatal("the failure was not remembered for this pair only")
	}

	// The next try has a new cookie, and now goes through the relay.
	second, a2, b2 := newPair(22, "game", addrA, addrB)
	closePairs(t, second)
	relayPort(t, second.relayEndpoint(a2, b2))

	// A failure on the relay frees the port at once, and is not remembered as a direct failure.
	entry := second.relays[relayKey(0, 1)]
	second.relayReport(0, 1, "game", 0)
	select {
	case <-entry.pair.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the pair of a failed relayed match stayed open")
	}

	// The memory ends after 30 minutes.
	r.mu.Lock()
	r.failed[failedKey(11, 22)] = time.Now().Add(-relayFailureMemory - time.Minute)
	r.mu.Unlock()
	third, a3, b3 := newPair(23, "game", addrA, addrB)
	if got := third.relayEndpoint(a3, b3); got != "" {
		t.Error("an old failure was still remembered", got)
	}
}

func TestRelayLimits(t *testing.T) {
	r := useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)
	r.maxPerPlayer, r.maxPerIP = 2, 16
	waitFree := func(player uint32) {
		t.Helper()
		for i := 0; i < 100; i++ {
			r.mu.Lock()
			n := r.perPlayer[player]
			r.mu.Unlock()
			if n == 0 {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("the count of player", player, "was not given back")
	}

	var sessions []*NATNEGSession
	for i := 0; i < 2; i++ { // 11 is in two pairs, which is the limit
		s, a, b := newPair(uint32(30+i), "game", addrA, addrB)
		sessions = append(sessions, s)
		relayPort(t, s.relayEndpoint(a, b))
	}
	closePairs(t, sessions...)
	s, a, b := newPair(40, "game", addrA, addrC)
	if got := s.relayEndpoint(a, b); got != "" {
		t.Fatal("a third pair of one player was relayed:", got)
	}

	// Per IP: two consoles behind one IP count once, and a limit of 1 stops the next pair of that IP.
	r.maxPerPlayer, r.maxPerIP = 8, 2
	for _, s := range sessions {
		for _, entry := range s.relays {
			entry.pair.Close()
			<-entry.pair.Done()
		}
	}
	waitFree(11)
	waitFree(22)
	r.mu.Lock()
	r.perIP[netip.MustParseAddr("192.0.2.1")] = 2
	r.mu.Unlock()
	s2, a2, b2 := newPair(42, "game", addrA, addrB)
	if got := s2.relayEndpoint(a2, b2); got != "" {
		t.Error("a pair of an IP at its limit was relayed:", got)
	}
	r.mu.Lock()
	delete(r.perIP, netip.MustParseAddr("192.0.2.1"))
	r.mu.Unlock()
	s3, a3, b3 := newPair(43, "game", addrA, addrB)
	closePairs(t, s3)
	relayPort(t, s3.relayEndpoint(a3, b3))
}

func TestRelayPortsRunOut(t *testing.T) {
	r := useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)
	r.fwd.MaxPairs = 1

	s1, a1, b1 := newPair(50, "game", addrA, addrB)
	closePairs(t, s1)
	relayPort(t, s1.relayEndpoint(a1, b1))
	s2, a2, b2 := newPair(51, "game", addrA, addrC)
	if got := s2.relayEndpoint(a2, b2); got != "" {
		t.Error("relayed beyond MaxPairs:", got)
	}
	if count(r, 33) != 0 {
		t.Error("a pair that was not opened kept its count")
	}
}

// consoleSocket stands in for a console's NATNEG socket.
func consoleSocket(t *testing.T) net.PacketConn {
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })

	return c
}

// opponent reads an NN_CONNECT and returns the address it names as the opponent.
func opponent(t *testing.T, c net.PacketConn, cookie uint32) string {
	t.Helper()
	buf := make([]byte, 64)
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := c.ReadFrom(buf)
	if err != nil {
		t.Fatal("no NN_CONNECT:", err)
	}
	if n != 12+4+2+2 || buf[7] != NNConnectRequest || binary.BigEndian.Uint32(buf[8:12]) != cookie {
		t.Fatalf("not an NN_CONNECT: %x", buf[:n])
	}

	return net.JoinHostPort(net.IP(buf[12:16]).String(), strconv.Itoa(int(binary.BigEndian.Uint16(buf[16:18]))))
}

// connectFlow runs the NN_CONNECT exchange of two clients and returns what each console was told, first at once
// and then in the resend half a second later.
func connectFlow(t *testing.T, session *NATNEGSession, a *NATNEGClient, b *NATNEGClient) (first [2]string, resent [2]string) {
	t.Helper()
	ca, cb := consoleSocket(t), consoleSocket(t)
	a.NegotiateIP, b.NegotiateIP = ca.LocalAddr().String(), cb.LocalAddr().String()

	old := natnegConn
	natnegConn = consoleSocket(t)
	defer func() { natnegConn = old }()

	session.mutex.Lock() // as handleInit and handleReport have it
	session.sendConnectRequests("test")
	session.mutex.Unlock()

	first = [2]string{opponent(t, ca, session.Cookie), opponent(t, cb, session.Cookie)}
	resent = [2]string{opponent(t, ca, session.Cookie), opponent(t, cb, session.Cookie)}

	// Both acknowledge, so the resend loop ends, and wait for it to have ended before natnegConn is put back.
	session.mutex.Lock()
	a.ConnectAck, b.ConnectAck = true, true
	session.mutex.Unlock()
	time.Sleep(700 * time.Millisecond)
	session.mutex.Lock() // the resend loop's last lock: what it did with natnegConn is now ordered before the restore
	session.mutex.Unlock()

	return first, resent
}

func TestConnectRequestsDirect(t *testing.T) {
	session, a, b := newPair(0x1234, "game", "198.51.100.1:5000", "198.51.100.2:6000")

	if relay.Load() != nil {
		t.Fatal("the relay is on")
	}
	first, resent := connectFlow(t, session, a, b)
	// Each console is told the other one's address.
	if first[0] != "198.51.100.2:6000" || first[1] != "198.51.100.1:5000" || resent != first {
		t.Error("the direct NN_CONNECT changed", first, resent)
	}
}

func TestConnectRequestsRelayed(t *testing.T) {
	useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)
	session, a, b := newPair(0x1235, "game", addrA, addrB)
	closePairs(t, session)

	first, resent := connectFlow(t, session, a, b)
	port := relayPort(t, first[0])
	if first[0] != first[1] {
		t.Error("the two consoles were given different addresses", first)
	}
	if resent != first || len(session.relays) != 1 {
		t.Error("a resend changed the address or opened another pair", first, resent)
	}
	if first[0] == addrA || first[0] == addrB || strings.Contains(first[0], "192.0.2.") {
		t.Error("a console's own address leaked into the NN_CONNECT", first)
	}
	if entry := session.relays[relayKey(0, 1)]; int(entry.pair.Port) != port {
		t.Error("the address is not the pair's port")
	}
}

func TestShortReportsWithRelay(t *testing.T) {
	useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)
	session, _, _ := newPair(60, "game", addrA, addrB)

	// A report about a pair the relay knows nothing about must not do anything.
	session.relayReport(0, 1, "game", 0)
	session.relayReport(5, 6, "", 1)
}

// Shutdown saves every session with gob and panics on an error, so the relay's state must not get in the way.
func TestSessionsWithRelayStateAreSaved(t *testing.T) {
	useRelay(t, `<natnegRelay everyone="true"><game name="game" mode="always"/></natnegRelay>`)
	session, a, b := newPair(70, "game", addrA, addrB)
	closePairs(t, session)
	relayPort(t, session.relayEndpoint(a, b))

	var saved bytes.Buffer
	if err := gob.NewEncoder(&saved).Encode(map[uint32]*NATNEGSession{session.Cookie: session}); err != nil {
		t.Fatal(err)
	}
	var loaded map[uint32]*NATNEGSession
	if err := gob.NewDecoder(&saved).Decode(&loaded); err != nil {
		t.Fatal(err)
	}
	if got := loaded[70]; got == nil || got.relays != nil || len(got.Clients) != 2 {
		t.Error("a saved session came back wrong", got)
	}
}

func TestExampleFiles(t *testing.T) {
	data, err := os.ReadFile("../natneg_relay.example.xml")
	if err != nil {
		t.Fatal(err)
	}
	settings, warnings, err := parseRelaySettings(data)
	if err != nil || len(warnings) != 0 || settings.everyone || len(settings.modes) != 0 {
		t.Error("the example settings must be valid and turn everything off", err, warnings)
	}

	var config common.Config
	err = xml.Unmarshal([]byte(`<Config><natnegRelay>
		<publicIP>203.0.113.10</publicIP><bind>10.0.0.1</bind><portLow>30000</portLow><portHigh>31999</portHigh>
		<maxPairs>2000</maxPairs><maxPairsPerPlayer>8</maxPairsPerPlayer><maxPairsPerIP>16</maxPairsPerIP>
		<settingsFile>x.xml</settingsFile></natnegRelay></Config>`), &config)
	want := common.NATNEGRelayConfig{PublicIP: "203.0.113.10", Bind: "10.0.0.1", PortLow: 30000, PortHigh: 31999,
		MaxPairs: 2000, MaxPairsPerPlayer: 8, MaxPairsPerIP: 16, SettingsFile: "x.xml"}
	if err != nil || config.NATNEGRelay != want {
		t.Error("the config block is not read as documented", err, config.NATNEGRelay)
	}
}
