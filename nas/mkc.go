package nas

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// The Mario Kart Channel, as RiiConnect24 patched it, talks to mkc.rc24.xyz, whose server is gone. DNS and l4front now
// send that host here. It speaks the game's own GameSpy SOAP (same game ID 1687, same actions and tables), but at routes
// of its own instead of the game's *.race.gs and *.sake.gs paths:
//
//	POST /RaceService   -> RACE (GetTopTenRankings)
//	POST /SakeIDService -> SAKE storage (GetMyRecords on FriendInfo)
//
// Both are handed to the game's handlers under their usual paths. The rankings, though, are Mario Kart Wii's, and where
// they live is wherever Mario Kart Wii itself is sent (its <gameRoutes> entry, else the <fallbackDNS>): the top 10 is
// fetched from there, and answered from our own table only when Mario Kart Wii is served here or that fetch fails. SAKE
// stays local, since its login ticket is one this server issued and no other revival would accept it.
const (
	mkcRacePath = "/RaceService"
	mkcSakePath = "/SakeIDService"

	mkcRaceHost  = "mariokartwii.race.gs.nintendowifi.net" // the upstream's RACE host for the game, which it picks by name
	mkcRaceRoute = "/RaceService/NintendoRacingService.asmx"
)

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
			r.URL.Path = "/SakeStorageServer/StorageServer.asmx"
			sakeMux.ServeHTTP(w, r)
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

	if pin := mkcPin(); pin != "" && proxyMarioKartChannelRace(w, r, pin, body) {
		return
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	r.URL.Path = mkcRaceRoute
	raceMux.ServeHTTP(w, r)
}

// proxyMarioKartChannelRace answers a ranking request from the upstream's RACE server and reports whether it did. Any
// failure (no address, no answer, a non-XML or non-200 reply) returns false before anything is written, so the caller
// can answer from the local table instead.
func proxyMarioKartChannelRace(w http.ResponseWriter, r *http.Request, pin string, body []byte) bool {
	moduleName := getModuleName(r)

	upstream := common.UpstreamFor(pin, mkcRaceHost)
	if upstream == "" {
		logging.Warn(moduleName, "Could not resolve", aurora.Cyan(mkcRaceHost), "for the Mario Kart Channel")
		return false
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "http://"+upstream+mkcRaceRoute, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Host = mkcRaceHost
	for _, h := range []string{"Content-Type", "SOAPAction", "User-Agent"} {
		if v := r.Header.Get(h); v != "" {
			req.Header.Set(h, v)
		}
	}

	resp, err := mkcClient.Do(req)
	if err != nil {
		logging.Warn(moduleName, "Mario Kart Channel ranking from", aurora.Cyan(upstream), "failed:", err)
		return false
	}
	defer resp.Body.Close()

	reply, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	contentType := resp.Header.Get("Content-Type")
	if err != nil || resp.StatusCode != http.StatusOK || !strings.Contains(contentType, "xml") {
		logging.Warn(moduleName, "Mario Kart Channel ranking from", aurora.Cyan(upstream), "answered", aurora.Cyan(resp.Status), "; answering here")
		return false
	}

	logging.Info(moduleName, "Mario Kart Channel ranking answered by", aurora.Cyan(upstream))
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(reply)))
	_, _ = w.Write(reply)
	return true
}
