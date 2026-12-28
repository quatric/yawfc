package natneg

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"wwfc/common"
	"wwfc/logging"
	"wwfc/qr2"
	"wwfc/udpforward"

	"github.com/logrusorgru/aurora/v3"
)

// The match relay: instead of telling the two consoles of a match each other's address, NN_CONNECT can give both the
// address of a UDP port on this server (one port per pair, see package udpforward). The consoles then talk through it.
// Everything is off unless <natnegRelay><publicIP> is set in config.xml, and then each game is off unless the settings
// file says otherwise. Anything that goes wrong means a normal direct match.

const (
	relayModeOff      = "off"
	relayModeFallback = "fallback" // direct first; the relay for a pair that just failed
	relayModeAlways   = "always"

	relayFailureMemory = 30 * time.Minute // how long a failed pair is remembered in fallback mode
	relaySettingsEvery = time.Second      // how often the settings file is checked for changes
	relayMaxFailed     = 10000            // remembered failed pairs, at most
)

// relaySettingsFile is natneg_relay.xml:
//
//	<natnegRelay everyone="false">
//	  <game name="mariokartds" mode="fallback"/>
//	  <testProfile>1234</testProfile>
//	</natnegRelay>
//
// While everyone is not "true", only a pair of two listed test profiles uses the relay.
type relaySettingsFile struct {
	XMLName  xml.Name `xml:"natnegRelay"`
	Everyone bool     `xml:"everyone,attr"`
	Games    []struct {
		Name string `xml:"name,attr"`
		Mode string `xml:"mode,attr"`
	} `xml:"game"`
	TestProfiles []uint32 `xml:"testProfile"`
}

type relaySettings struct {
	everyone     bool
	modes        map[string]string // by lower case game name
	testProfiles map[uint32]bool
}

func parseRelaySettings(data []byte) (*relaySettings, []string, error) {
	var file relaySettingsFile
	if err := xml.Unmarshal(data, &file); err != nil {
		return nil, nil, err
	}

	settings := &relaySettings{
		everyone:     file.Everyone,
		modes:        map[string]string{},
		testProfiles: map[uint32]bool{},
	}
	var warnings []string
	for _, game := range file.Games {
		name := strings.ToLower(strings.TrimSpace(game.Name))
		mode := strings.ToLower(strings.TrimSpace(game.Mode))
		switch mode {
		case relayModeOff, relayModeFallback, relayModeAlways:
		default:
			warnings = append(warnings, "unknown mode \""+game.Mode+"\" for game \""+game.Name+"\": left off")
			mode = relayModeOff
		}
		if name == "" {
			warnings = append(warnings, "a <game> with no name was ignored")
			continue
		}
		settings.modes[name] = mode
	}
	for _, profileID := range file.TestProfiles {
		settings.testProfiles[profileID] = true
	}

	return settings, warnings, nil
}

type relayState struct {
	fwd          *udpforward.Forwarder
	publicIP     string
	settingsFile string
	maxPerPlayer int
	maxPerIP     int

	mu            sync.Mutex
	settings      *relaySettings
	settingsStamp [2]int64 // modification time and size of the settings file that was read
	settingsOK    bool     // the file existed at the last check
	lastCheck     time.Time
	failed        map[[2]uint32]time.Time
	perPlayer     map[uint32]int
	perIP         map[netip.Addr]int
}

// relay is nil while the relay is off.
var relay atomic.Pointer[relayState]

// lookupPair is qr2.LookupNATNEGPair; tests replace it.
var lookupPair = qr2.LookupNATNEGPair

// startRelay reads the static settings from config.xml. It leaves the relay off if they are missing or wrong.
func startRelay(config common.NATNEGRelayConfig) {
	if config.PublicIP == "" {
		relay.Store(nil)
		return
	}

	publicIP, err := netip.ParseAddr(config.PublicIP)
	if err != nil || !publicIP.Is4() {
		logging.Error("NATNEG", "Match relay is off: publicIP must be an IPv4 address")
		relay.Store(nil)
		return
	}

	bind := netip.IPv4Unspecified()
	if config.Bind != "" {
		bind, err = netip.ParseAddr(config.Bind)
		if err != nil || !bind.Is4() {
			logging.Error("NATNEG", "Match relay is off: bind must be an IPv4 address")
			relay.Store(nil)
			return
		}
	}

	low, high := config.PortLow, config.PortHigh
	if low == 0 && high == 0 {
		low, high = 30000, 31999
	}
	if low < 1024 || high > 65535 || low > high {
		logging.Error("NATNEG", "Match relay is off: the port range is not valid")
		relay.Store(nil)
		return
	}

	withDefault := func(value int, fallback int) int {
		if value <= 0 {
			return fallback
		}
		return value
	}

	settingsFile := config.SettingsFile
	if settingsFile == "" {
		settingsFile = "natneg_relay.xml"
	}

	relay.Store(&relayState{
		fwd: &udpforward.Forwarder{
			Bind:     bind,
			Low:      uint16(low),
			Top:      uint16(high),
			MaxPairs: withDefault(config.MaxPairs, 2000),
		},
		publicIP:     publicIP.String(),
		settingsFile: settingsFile,
		maxPerPlayer: withDefault(config.MaxPairsPerPlayer, 8),
		maxPerIP:     withDefault(config.MaxPairsPerIP, 16),
		failed:       map[[2]uint32]time.Time{},
		perPlayer:    map[uint32]int{},
		perIP:        map[netip.Addr]int{},
	})

	logging.Notice("NATNEG", "Match relay is on, using UDP ports", aurora.Cyan(low), "to", aurora.Cyan(high),
		"and the settings in", aurora.Cyan(settingsFile))
}

// currentSettings returns the settings, reading the file again if it changed. A missing or broken file turns
// every game off.
func (r *relayState) currentSettings() *relaySettings {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if r.settings != nil && now.Sub(r.lastCheck) < relaySettingsEvery {
		return r.settings
	}
	r.lastCheck = now

	info, err := os.Stat(r.settingsFile)
	if err != nil {
		if r.settings == nil || r.settingsOK {
			logging.Warn("NATNEG", "Match relay settings file can't be read, so every match goes directly:", err)
		}
		r.settings, r.settingsOK, r.settingsStamp = &relaySettings{}, false, [2]int64{}
		return r.settings
	}

	stamp := [2]int64{info.ModTime().UnixNano(), info.Size()}
	if r.settings != nil && r.settingsOK && stamp == r.settingsStamp {
		return r.settings
	}

	r.settingsStamp, r.settingsOK = stamp, true
	data, err := os.ReadFile(r.settingsFile)
	var settings *relaySettings
	var warnings []string
	if err == nil {
		settings, warnings, err = parseRelaySettings(data)
	}
	if err != nil {
		logging.Error("NATNEG", "Match relay settings are not valid, so every match goes directly:", err)
		r.settings = &relaySettings{}
		return r.settings
	}

	for _, warning := range warnings {
		logging.Warn("NATNEG", "Match relay settings:", warning)
	}
	logging.Notice("NATNEG", "Match relay settings loaded:", aurora.Cyan(len(settings.modes)), "games,",
		aurora.Cyan(len(settings.testProfiles)), "test profiles, everyone:", aurora.Cyan(settings.everyone))
	r.settings = settings

	return r.settings
}

func failedKey(a uint32, b uint32) [2]uint32 {
	if a > b {
		a, b = b, a
	}

	return [2]uint32{a, b}
}

// rememberFailure notes that a pair of players just failed to connect directly. It goes by profile ID because a new
// try has a new cookie.
func (r *relayState) rememberFailure(a uint32, b uint32) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if len(r.failed) >= relayMaxFailed {
		for key, when := range r.failed {
			if now.Sub(when) > relayFailureMemory {
				delete(r.failed, key)
			}
		}
		if len(r.failed) >= relayMaxFailed {
			return
		}
	}
	r.failed[failedKey(a, b)] = now
}

func (r *relayState) recentlyFailed(a uint32, b uint32) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := failedKey(a, b)
	when, ok := r.failed[key]
	if ok && time.Since(when) > relayFailureMemory {
		delete(r.failed, key)
		return false
	}

	return ok
}

var errRelayLimit = errors.New("relay limit reached")

// open starts a forwarder for two logged-in players, within the limits per player and per public IP.
func (r *relayState) open(cookie uint32, ipA netip.Addr, ipB netip.Addr, playerA uint32, playerB uint32) (*udpforward.Pair, error) {
	players := []uint32{playerA, playerB}
	ips := []netip.Addr{ipA} // two consoles behind one IP count once
	if ipB != ipA {
		ips = append(ips, ipB)
	}

	r.mu.Lock()
	for _, player := range players {
		if r.perPlayer[player] >= r.maxPerPlayer {
			r.mu.Unlock()
			return nil, errRelayLimit
		}
	}
	for _, ip := range ips {
		if r.perIP[ip] >= r.maxPerIP {
			r.mu.Unlock()
			return nil, errRelayLimit
		}
	}
	for _, player := range players {
		r.perPlayer[player]++
	}
	for _, ip := range ips {
		r.perIP[ip]++
	}
	r.mu.Unlock()

	release := func() {
		r.mu.Lock()
		defer r.mu.Unlock()

		for _, player := range players {
			if r.perPlayer[player] <= 1 {
				delete(r.perPlayer, player)
			} else {
				r.perPlayer[player]--
			}
		}
		for _, ip := range ips {
			if r.perIP[ip] <= 1 {
				delete(r.perIP, ip)
			} else {
				r.perIP[ip]--
			}
		}
	}

	pair, err := r.fwd.Open(cookie, ipA, ipB)
	if err != nil {
		release()
		return nil, err
	}
	go func() {
		<-pair.Done()
		release()
	}()

	return pair, nil
}

// relayEntry is what a NATNEG session knows about one pair of its clients.
type relayEntry struct {
	game    string
	players [2]uint32
	addr    string           // address given to the consoles; empty when the pair goes directly
	pair    *udpforward.Pair // nil when the pair goes directly
}

func (e *relayEntry) alive() bool {
	if e.pair == nil {
		return true
	}
	select {
	case <-e.pair.Done():
		return false
	default:
		return true
	}
}

func relayKey(a byte, b byte) [2]byte {
	if a > b {
		a, b = b, a
	}

	return [2]byte{a, b}
}

// publicIPv4 takes the IP out of the "ip:port" of a client.
func publicIPv4(addr string) (netip.Addr, bool) {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil {
		return netip.Addr{}, false
	}
	ip := ap.Addr().Unmap()

	return ip, ip.Is4()
}

// relayEndpoint decides, when two clients are about to get NN_CONNECT, whether this pair goes through the relay. It
// returns the "ip:port" to give both consoles, or "" for a normal direct match. The caller holds session.mutex.
// Nothing here may log an IP address.
func (session *NATNEGSession) relayEndpoint(sender *NATNEGClient, destination *NATNEGClient) string {
	r := relay.Load()
	if r == nil {
		return ""
	}

	// The module name the handlers use has the console's address in it, so the relay logs under its own.
	moduleName := "NATNEG:" + fmt.Sprintf("%08x", session.Cookie)

	key := relayKey(sender.Index, destination.Index)
	if entry := session.relays[key]; entry != nil && entry.alive() {
		return entry.addr // a retry gets the same answer
	}

	game := strings.ToLower(sender.GameName)
	settings := r.currentSettings()
	mode := settings.modes[game]
	if mode != relayModeFallback && mode != relayModeAlways {
		return ""
	}

	ipA, okA := publicIPv4(sender.ServerIP)
	ipB, okB := publicIPv4(destination.ServerIP)
	if !okA || !okB {
		return ""
	}

	// Only two logged-in players that matchmaking brought together may use the relay.
	playerA, playerB, ok := lookupPair(sender.ServerIP, destination.ServerIP)
	if !ok {
		logging.Info(moduleName, "Not relaying: not two logged-in players in one group")
		return ""
	}
	if !settings.everyone && (!settings.testProfiles[playerA.ProfileID] || !settings.testProfiles[playerB.ProfileID]) {
		return ""
	}

	entry := &relayEntry{game: game, players: [2]uint32{playerA.ProfileID, playerB.ProfileID}}
	if session.relays == nil {
		session.relays = map[[2]byte]*relayEntry{}
	}
	session.relays[key] = entry

	if mode == relayModeFallback && !r.recentlyFailed(playerA.ProfileID, playerB.ProfileID) {
		return ""
	}

	pair, err := r.open(session.Cookie, ipA, ipB, playerA.ProfileID, playerB.ProfileID)
	if err != nil {
		logging.Warn(moduleName, "Not relaying:", err)
		return ""
	}

	entry.pair = pair
	entry.addr = net.JoinHostPort(r.publicIP, strconv.Itoa(int(pair.Port)))
	logging.Notice(moduleName, "Relaying clients", aurora.BrightCyan(sender.Index), "and", aurora.BrightCyan(destination.Index),
		"of", aurora.Cyan(game), "on port", aurora.Cyan(pair.Port))

	return entry.addr
}

// relayReport handles one console's NN_REPORT for the connection to peer: it logs the result for the game, relayed or
// direct, remembers a failed direct pair for fallback mode and frees the port of a failed relayed one.
// The caller holds session.mutex.
func (session *NATNEGSession) relayReport(index byte, peer byte, game string, result byte) {
	path := "direct"
	entry := session.relays[relayKey(index, peer)]
	if entry != nil && entry.pair != nil {
		path = "relay"
	}
	logging.Notice("NATNEG:"+fmt.Sprintf("%08x", session.Cookie), "Result for game", aurora.Cyan(strings.ToLower(game)),
		"path", aurora.Cyan(path), "result", aurora.Cyan(result))

	if entry == nil || result == 1 {
		return
	}

	if entry.pair != nil {
		entry.pair.Close()
		return
	}
	if r := relay.Load(); r != nil {
		r.rememberFailure(entry.players[0], entry.players[1])
	}
}
