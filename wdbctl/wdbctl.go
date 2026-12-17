// Package wdbctl is the control server of the Nintendo Zone Wireless Distribution Box DS card
// (nwdsrvwdbctl.nintendo.co.jp, retail demo kiosk card "DSDLSERVICE", game code AAFA).
//
// The card is not a game: a DS running it sits in a shop, keeps itself on Wi-Fi and, on a schedule, asks this server
// what to do over HTTPS (SSLv3, so the DS TLS exploit path of the NAS serves it, whatever the Host). The protocol below was
// read from the card's ARM9 code, not from a real server, so only the "nothing to change" answers are known:
//
//	GET /ds/service/<name>.cgi?dsmac=<12 hex>&...        Host: nwdsrvwdbctl.nintendo.co.jp
//
// The answer is carried by the headers and the body together. The card reads a header named NI2RESPONSE (a value
// that starts with "NG-" is an error it shows on screen, anything else is fine), requires an HTTP status below 400 and,
// for most requests, a non-empty body of at most 512 bytes:
//
//	report.cgi        ?dsmac&ssid&wep&channel&encflag     the Wi-Fi access point it uses       body "OK-APREPORT"
//	ap_beacon.cgi     ?dsmac&hash                         its beacon configuration             body: 376 bytes, below
//	                                                      (hash is 32 zeros until the server sends one)
//	index.cgi         ?page=contentscheck&dsmac&apmac&apnum&token   first call of the status step    NI2RESPONSE "OK-STATUS"
//	status.cgi        ?dsmac&status                       when to come back                    body: int16 LE, minutes
//	log.cgi           ?dsmac&apmac&apnum&token&log        download counters (only when any)    body "OK-LOG"
//	channelcheck.cgi  ?...&token&channelstatus            Wi-Fi channel to move to             body: ASCII channel number, "0" for none
//	browsercheck.cgi  ?...&token&browserhash&ggid         new DS Browser content?              body "OK-BROWSERUPDATE" for none
//	beaconcheck.cgi   ?...&token&pokemonhash              new Pokémon beacon?                  body "OK-POKEMONUPDATE" for none
//
// The 376 bytes of ap_beacon.cgi are copied by the card to its configuration block: from offset 0 the host name every
// later request goes to (the card builds "https://<host>/ds/service/..." from it, so it is empty, and the card idle,
// until the first ap_beacon.cgi answer), an int16 at 0x100 (minutes until the next ap_beacon.cgi), a count at 0x105 (the
// card panics at 8 or more) and from 0x108 the data its own Wi-Fi beacon is made from. This server sends the host,
// the interval and zeros: no distribution is configured, which keeps the card running and polling. What the real server
// put in the rest is unknown.
package wdbctl

import (
	"encoding/binary"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"wwfc/logging"
)

// HostRe matches the one name the card's code contains. The card's own configuration block names the host for
// everything after report.cgi and ap_beacon.cgi, so Host is the same name there.
var HostRe = regexp.MustCompile(`^nwdsrvwdbctl\.nintendo\.co\.jp(:\d+)?$`)

const (
	// Host is what the beacon configuration tells the card to send its requests to.
	Host = "nwdsrvwdbctl.nintendo.co.jp"

	// IntervalMinutes is how long the card waits before asking again, in the status and the beacon answers.
	IntervalMinutes = 60

	beaconSize     = 376
	beaconInterval = 0x100 // int16 LE: minutes until the next ap_beacon.cgi
	noHash         = "00000000000000000000000000000000"
)

// responseHeader is spelled exactly as the card writes it; net/http would turn Set("NI2RESPONSE") into "Ni2response".
const responseHeader = "NI2RESPONSE"

// BeaconConfig is the 376-byte answer of ap_beacon.cgi.
func BeaconConfig() []byte {
	b := make([]byte, beaconSize)
	copy(b, Host)
	binary.LittleEndian.PutUint16(b[beaconInterval:], IntervalMinutes)
	return b
}

// StatusBody is the 2-byte answer of status.cgi: the minutes until the card asks again.
func StatusBody() []byte {
	return binary.LittleEndian.AppendUint16(nil, IntervalMinutes)
}

type reply struct {
	response    string // NI2RESPONSE
	body        []byte
	contentType string
}

func text(response, body string) reply { return reply{response, []byte(body), "text/plain"} }

// Handler serves /ds/service/*.cgi.
func Handler(w http.ResponseWriter, r *http.Request) {
	name, ok := strings.CutPrefix(r.URL.Path, "/ds/service/")
	if r.Method != http.MethodGet || !ok {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()

	var rep reply
	switch name {
	case "report.cgi":
		rep = text("OK-APREPORT", "OK-APREPORT")
	case "ap_beacon.cgi":
		// The card never stores a hash this server did not give it, so it asks with zeros and gets the configuration
		// each time. A hash is only ever met if a later version hands one out.
		if h := q.Get("hash"); h != "" && h != noHash {
			rep = text("OK-APBEACONUPDATE", "OK-APBEACONUPDATE")
		} else {
			rep = reply{"OK-APBEACONUPDATE", BeaconConfig(), "application/octet-stream"}
		}
	case "index.cgi":
		if q.Get("page") != "contentscheck" {
			http.NotFound(w, r)
			return
		}
		rep = text("OK-STATUS", "OK-STATUS")
	case "status.cgi":
		rep = reply{"OK-STATUS", StatusBody(), "application/octet-stream"}
	case "log.cgi":
		rep = text("OK-LOG", "OK-LOG")
	case "channelcheck.cgi":
		rep = text("OK-CHANNEL", "0")
	case "browsercheck.cgi":
		rep = text("OK-BROWSERCHECK", "OK-BROWSERUPDATE")
	case "beaconcheck.cgi":
		rep = text("OK-BEACONCHECK", "OK-POKEMONUPDATE")
	default:
		logging.Warn("WDBCTL", "Unknown request", r.URL.Path, "from", r.RemoteAddr)
		http.NotFound(w, r)
		return
	}

	logging.Info("WDBCTL", name, "dsmac", q.Get("dsmac"), "from", r.RemoteAddr)

	h := w.Header()
	h[responseHeader] = []string{rep.response}
	h.Set("Content-Type", rep.contentType)
	h.Set("Content-Length", strconv.Itoa(len(rep.body)))
	_, _ = w.Write(rep.body)
}
