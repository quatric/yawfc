package nas

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// mkcHostRe matches the Channel's revived host, with or without a port.
var mkcHostRe = regexp.MustCompile(`^mkc\.rc24\.xyz(:\d+)?$`)

// The Mario Kart Channel, as RiiConnect24 patched it, talks to mkc.rc24.xyz, whose server is gone. DNS and l4front now
// send that host here. It speaks the game's own GameSpy SOAP (same game ID 1687, same actions and tables), but at routes
// of its own instead of the game's *.race.gs and *.sake.gs paths:
//
//	POST /RaceService   -> RACE (GetTopTenRankings)
//	POST /SakeIDService -> SAKE storage (GetMyRecords on FriendInfo)
//
// Both are handed to the game's handlers under their usual paths. The rankings, though, are Mario Kart Wii's, and where
// they live is wherever Mario Kart Wii itself is sent (its <gameRoutes> entry, else the <fallbackDNS>): the top 10 is
// fetched from there, and answered from our own table only when Mario Kart Wii is served here or that fetch fails.
//
// SAKE follows the console's login: a ticket is only good at the server that issued it. A console pinned to an upstream
// (its Mario Kart Wii login went to Wiimmfi, say) has its SAKE request sent to that upstream's Mario Kart Wii SAKE host;
// only a console whose login was answered here is answered here. Such a console's requests must not take the general
// forwarding path, which would resolve mkc.rc24.xyz through the upstream's DNS and reach RiiConnect24's dead server.
const (
	mkcRacePath = "/RaceService"
	mkcSakePath = "/SakeIDService"

	mkcRaceHost  = "mariokartwii.race.gs.nintendowifi.net" // the upstream's RACE host for the game, which it picks by name
	mkcRaceRoute = "/RaceService/NintendoRacingService.asmx"
	mkcSakeHost  = "mariokartwii.sake.gs.nintendowifi.net" // and its SAKE host
	mkcSakeRoute = "/SakeStorageServer/StorageServer.asmx"
)

// isMarioKartChannelHost reports whether host (optionally with a port) is the Channel's revived host.
func isMarioKartChannelHost(host string) bool { return mkcHostRe.MatchString(host) }

// mkcPin is where Mario Kart Wii's traffic is sent, or "" when this server serves it. A variable so a test can set it.
var mkcPin = func() string {
	if route := common.RouteForGameCode("RMC"); route != nil {
		return route.Pin()
	}
	return common.FallbackPin("RMC")
}

var mkcClient = &http.Client{Timeout: 8 * time.Second}

func handleMarioKartChannel(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		switch r.URL.Path {
		case mkcRacePath:
			handleMarioKartChannelRace(w, r)
			return
		case mkcSakePath:
			handleMarioKartChannelSake(w, r)
			return
		}
	}

	handleUnknown(w, r)
}

func handleMarioKartChannelRace(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		replyHTTPError(w, http.StatusBadRequest, "400 Bad Request")
		return
	}

	pin := common.ClientUpstream(common.HostOf(r.RemoteAddr))
	if pin == "" {
		pin = mkcPin()
	}
	if pin != "" && proxyMarioKartChannel(w, r, pin, mkcRaceHost, mkcRaceRoute, "ranking", body, true) {
		return
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	r.URL.Path = mkcRaceRoute
	raceMux.ServeHTTP(w, r)
}

var loginTicketRe = regexp.MustCompile(`<(?:\w+:)?loginTicket(?:\s[^>]*)?>([^<]*)<`)

// ticketOrigin reports who issued the login ticket in a SAKE request: this server (an expired ticket included),
// another one, or neither when the request carries none.
func ticketOrigin(body []byte) (ours, foreign bool) {
	m := loginTicketRe.FindSubmatch(body)
	if m == nil {
		return false, false
	}
	ticket := common.GPCMLoginTicket{}
	err := ticket.Unmarshal(string(m[1]), "mariokartwii")
	ours = err == nil || errors.Is(err, common.ErrTokenExpired)
	return ours, !ours
}

func hasForeignTicket(body []byte) bool {
	_, foreign := ticketOrigin(body)
	return foreign
}

// handleMarioKartChannelSake answers a friend-record request from the server that issued the console's login ticket,
// since any other refuses it (LoginTicketInvalid, which the Channel shows as error 60000). Without a ticket to go by,
// the console's pin decides.
func handleMarioKartChannelSake(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		replyHTTPError(w, http.StatusBadRequest, "400 Bad Request")
		return
	}

	ours, foreign := ticketOrigin(body)
	pin := common.ClientUpstream(common.HostOf(r.RemoteAddr))
	switch {
	case ours:
		// The pin belongs to the address, so another game or console may have set it; our ticket is only good here.
		pin = ""
	case pin == "" && foreign:
		// Pins run out and are lost on restart, but the ticket outlives them.
		pin = mkcPin()
	}
	if pin != "" {
		if !proxyMarioKartChannel(w, r, pin, mkcSakeHost, mkcSakeRoute, "friend records", body, false) {
			replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
		}
		return
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	r.URL.Path = mkcSakeRoute
	sakeMux.ServeHTTP(w, r)
}

// proxyMarioKartChannel answers a request (what names it in the log) from the upstream's host/route and reports whether
// it did. Any failure (no address, no answer) returns false before anything is written, so the caller can answer another
// way. With strict, a non-XML or non-200 reply counts as a failure too; without it the reply is relayed as it is, status
// included, which is what a server that issued the ticket says about it (Wiimmfi answers a ticket it refuses with 401).
func proxyMarioKartChannel(w http.ResponseWriter, r *http.Request, pin, host, route, what string, body []byte, strict bool) bool {
	moduleName := getModuleName(r)

	upstream := common.UpstreamFor(pin, host)
	if upstream == "" {
		logging.Warn(moduleName, "Could not resolve", aurora.Cyan(host), "for the Mario Kart Channel")
		return false
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://"+upstream+route, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Host = host
	for _, h := range []string{"Content-Type", "SOAPAction", "User-Agent"} {
		if v := r.Header.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}

	resp, err := mkcClient.Do(req)
	if err != nil {
		logging.Warn(moduleName, "Mario Kart Channel", what, "from", aurora.Cyan(upstream), "failed:", err)
		return false
	}
	defer resp.Body.Close()

	reply, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	contentType := resp.Header.Get("Content-Type")
	if err != nil || (strict && (resp.StatusCode != http.StatusOK || !strings.Contains(contentType, "xml"))) {
		logging.Warn(moduleName, "Mario Kart Channel", what, "from", aurora.Cyan(upstream), "answered", aurora.Cyan(resp.Status))
		return false
	}

	logging.Info(moduleName, "Mario Kart Channel", what, "answered by", aurora.Cyan(upstream))
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(reply)))
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(reply)
	return true
}
