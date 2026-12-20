package nas

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"wwfc/common"
)

const mkcRankingRequest = `<?xml version="1.0"?><Envelope><Body><GetTopTenRankings><gameid>1687</gameid><regionid>0</regionid><courseid>8</courseid></GetTopTenRankings></Body></Envelope>`

// hostHandler is the handler handleRequest picks for host from the host table.
func hostHandler(host string) http.Handler {
	for regex, h := range hostMuxes {
		if regex.MatchString(host) {
			return h
		}
	}
	return nil
}

// mkcLocal swaps in recording RACE and SAKE muxes and a Mario Kart Wii pin ("" = served here). It returns what the
// local handlers saw, as "race <body>" and "sake <SOAPAction>".
func mkcLocal(t *testing.T, pin string) *[]string {
	t.Helper()
	oldRace, oldSake, oldPin := raceMux, sakeMux, mkcPin
	raceMux, sakeMux = http.NewServeMux(), http.NewServeMux()
	mkcPin = func() string { return pin }
	t.Cleanup(func() { raceMux, sakeMux, mkcPin = oldRace, oldSake, oldPin })

	got := new([]string)
	raceMux.HandleFunc("POST /RaceService/NintendoRacingService.asmx", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*got = append(*got, "race "+string(body))
		_, _ = io.WriteString(w, "local")
	})
	sakeMux.HandleFunc("POST /SakeStorageServer/StorageServer.asmx", func(w http.ResponseWriter, r *http.Request) {
		*got = append(*got, "sake "+r.Header.Get("SOAPAction"))
		w.WriteHeader(http.StatusOK)
	})
	return got
}

func mkcPost(t *testing.T, host, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", "http://"+host+path, strings.NewReader(body))
	r.Header.Set("SOAPAction", `"http://gamespy.net/RaceService/GetTopTenRankings"`)
	r.Header.Set("Content-Type", "text/xml")
	w := httptest.NewRecorder()
	h := hostHandler(host)
	if h == nil {
		t.Fatalf("no handler for host %q", host)
	}
	h.ServeHTTP(w, r)
	return w
}

func TestMarioKartChannelRoutes(t *testing.T) {
	got := mkcLocal(t, "")

	// The Channel's own routes reach the game's RACE and SAKE handlers.
	for _, host := range []string{"mkc.rc24.xyz", "mkc.rc24.xyz:80"} {
		if w := mkcPost(t, host, "/RaceService", mkcRankingRequest); w.Code != http.StatusOK || w.Body.String() != "local" {
			t.Errorf("%s /RaceService = %d %q, want the local handler", host, w.Code, w.Body.String())
		}
		if w := mkcPost(t, host, "/SakeIDService", "<x/>"); w.Code != http.StatusOK {
			t.Errorf("%s /SakeIDService = %d, want 200", host, w.Code)
		}
	}
	if len(*got) != 4 || !strings.HasPrefix((*got)[0], "race ") || !strings.HasPrefix((*got)[1], "sake ") {
		t.Errorf("handlers hit = %q", *got)
	}

	// Anything else on that host is an unknown request.
	if w := mkcPost(t, "mkc.rc24.xyz", "/Other", "<x/>"); w.Code != http.StatusNotFound {
		t.Errorf("POST /Other = %d, want 404", w.Code)
	}
	r := httptest.NewRequest("GET", "http://mkc.rc24.xyz/RaceService", nil)
	w := httptest.NewRecorder()
	hostHandler("mkc.rc24.xyz").ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Errorf("GET /RaceService = %d, want 404", w.Code)
	}

	// A lookalike host isn't the Channel's.
	for _, host := range []string{"evilmkc.rc24.xyz", "mkc.rc24.xyz.example.com"} {
		if h := hostHandler(host); h != nil {
			t.Errorf("lookalike host %q got a handler", host)
		}
	}
}

func TestMarioKartChannelRankingFromUpstream(t *testing.T) {
	var upHost, upPath, upAction, upBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		upHost, upPath, upAction, upBody = r.Host, r.URL.Path, r.Header.Get("SOAPAction"), string(b)
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		_, _ = io.WriteString(w, "<RankingDataResponse>ten</RankingDataResponse>")
	}))
	defer up.Close()

	got := mkcLocal(t, strings.TrimPrefix(up.URL, "http://"))
	w := mkcPost(t, "mkc.rc24.xyz", "/RaceService", mkcRankingRequest)

	if w.Code != http.StatusOK || w.Body.String() != "<RankingDataResponse>ten</RankingDataResponse>" {
		t.Fatalf("got %d %q, want the upstream's ranking", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/xml") {
		t.Errorf("Content-Type = %q", ct)
	}
	if upHost != mkcRaceHost || upPath != mkcRaceRoute {
		t.Errorf("upstream saw %s%s, want %s%s", upHost, upPath, mkcRaceHost, mkcRaceRoute)
	}
	if upAction != `"http://gamespy.net/RaceService/GetTopTenRankings"` || upBody != mkcRankingRequest {
		t.Errorf("upstream saw action %q body %q", upAction, upBody)
	}
	if len(*got) != 0 {
		t.Errorf("the local table answered too: %q", *got)
	}
}

func TestMarioKartChannelRankingFallsBackLocally(t *testing.T) {
	bad := map[string]http.HandlerFunc{
		"error status": func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"unauthorized": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusUnauthorized)
		},
		"not xml": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<html/>")
		},
	}
	for name, handler := range bad {
		t.Run(name, func(t *testing.T) {
			up := httptest.NewServer(handler)
			defer up.Close()

			got := mkcLocal(t, strings.TrimPrefix(up.URL, "http://"))
			w := mkcPost(t, "mkc.rc24.xyz", "/RaceService", mkcRankingRequest)
			if w.Body.String() != "local" || len(*got) != 1 || (*got)[0] != "race "+mkcRankingRequest {
				t.Errorf("got %q, local saw %q; want the local table, given the whole request", w.Body.String(), *got)
			}
		})
	}

	t.Run("nothing listening", func(t *testing.T) {
		got := mkcLocal(t, "127.0.0.1:1")
		w := mkcPost(t, "mkc.rc24.xyz", "/RaceService", mkcRankingRequest)
		if w.Body.String() != "local" || len(*got) != 1 {
			t.Errorf("got %q, local saw %q; want the local table", w.Body.String(), *got)
		}
	})
}

// mkcPinClient pins the address httptest gives its requests to upstream, until the test ends.
func mkcPinClient(t *testing.T, upstream string) {
	t.Helper()
	const ip = "192.0.2.1"
	common.SetClientUpstream(ip, upstream)
	t.Cleanup(func() { common.SetClientUpstream(ip, "") })
}

func TestMarioKartChannelSakeFollowsThePinnedLogin(t *testing.T) {
	var upHost, upPath, upAction, upBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		upHost, upPath, upAction, upBody = r.Host, r.URL.Path, r.Header.Get("SOAPAction"), string(b)
		w.Header().Set("Content-Type", "text/xml")
		_, _ = io.WriteString(w, "<GetMyRecordsResponse>wiimmfi</GetMyRecordsResponse>")
	}))
	defer up.Close()

	got := mkcLocal(t, "")
	mkcPinClient(t, strings.TrimPrefix(up.URL, "http://"))
	w := mkcPost(t, "mkc.rc24.xyz", "/SakeIDService", "<getmyrecords/>")

	if w.Code != http.StatusOK || w.Body.String() != "<GetMyRecordsResponse>wiimmfi</GetMyRecordsResponse>" {
		t.Fatalf("got %d %q, want the upstream's answer", w.Code, w.Body.String())
	}
	if upHost != mkcSakeHost || upPath != mkcSakeRoute {
		t.Errorf("upstream saw %s%s, want %s%s", upHost, upPath, mkcSakeHost, mkcSakeRoute)
	}
	if upAction != `"http://gamespy.net/RaceService/GetTopTenRankings"` || upBody != "<getmyrecords/>" {
		t.Errorf("upstream saw action %q body %q, want the request as sent", upAction, upBody)
	}
	if len(*got) != 0 {
		t.Errorf("answered here too: %q", *got)
	}
}

func TestMarioKartChannelSakeRelaysTheUpstreamsRefusal(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, "401")
	}))
	defer up.Close()

	got := mkcLocal(t, "")
	mkcPinClient(t, strings.TrimPrefix(up.URL, "http://"))
	w := mkcPost(t, "mkc.rc24.xyz", "/SakeIDService", "<x/>")

	if w.Code != http.StatusUnauthorized || w.Body.String() != "401" {
		t.Errorf("got %d %q, want the upstream's 401", w.Code, w.Body.String())
	}
	if len(*got) != 0 {
		t.Errorf("answered here too: %q", *got)
	}
}

func TestMarioKartChannelSakeNeverFallsBackForAPinnedClient(t *testing.T) {
	got := mkcLocal(t, "")
	mkcPinClient(t, "127.0.0.1:1") // nothing listening
	w := mkcPost(t, "mkc.rc24.xyz", "/SakeIDService", "<x/>")

	// This server did not issue the ticket, so its own table would only refuse it (error 60000).
	if w.Code != http.StatusBadGateway || len(*got) != 0 {
		t.Errorf("got %d, local saw %q; want 502 and nothing answered here", w.Code, *got)
	}
}

func TestMarioKartChannelRankingPrefersTheClientsOwnPin(t *testing.T) {
	var hits int
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "text/xml")
		_, _ = io.WriteString(w, "<ten/>")
	}))
	defer up.Close()

	got := mkcLocal(t, "127.0.0.1:1") // Mario Kart Wii's route is unreachable; the client's pin is not
	mkcPinClient(t, strings.TrimPrefix(up.URL, "http://"))
	w := mkcPost(t, "mkc.rc24.xyz", "/RaceService", mkcRankingRequest)

	if w.Body.String() != "<ten/>" || hits != 1 || len(*got) != 0 {
		t.Errorf("got %q after %d upstream hits, local saw %q; want the client's upstream to answer", w.Body.String(), hits, *got)
	}
}

func TestMarioKartChannelHostBypassesTheGeneralForwarder(t *testing.T) {
	mkcPinClient(t, "dns=192.0.2.53") // a console pinned to Wiimmfi: its other requests are forwarded
	for _, host := range []string{"mkc.rc24.xyz", "mkc.rc24.xyz:80"} {
		r := httptest.NewRequest("POST", "http://"+host+"/SakeIDService", strings.NewReader("<x/>"))
		if forwardRoutedGame(httptest.NewRecorder(), r) {
			t.Errorf("%s was forwarded as if it were a game's own host; resolving it upstream reaches RiiConnect24's dead server", host)
		}
	}
}
