package nas

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"wwfc/common"
)

// A console whose Mario Kart Wii login was answered here (Wiimmfi asked for the game to be patched, so it is unpinned)
// still downloads maindl from the race host. That used to be a 404, which the Mario Kart Channel reports as error 10312.
func TestMainDLForUnpinnedClientGoesToMarioKartWiiUpstream(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "upstream "+r.Host+r.URL.Path)
	})

	const ip = "203.0.113.77"
	common.SetClientUpstream(ip, "")

	const host = "mariokartwii.race.gs.nintendowifi.net"
	r := httptest.NewRequest("GET", "http://"+host+"/raceservice/maindl_us_en.ashx", nil)
	r.Host = host
	r.RemoteAddr = ip + ":1234"
	w := httptest.NewRecorder()
	if !forwardRoutedGame(w, r) || w.Body.String() != "upstream "+host+"/raceservice/maindl_us_en.ashx" {
		t.Fatalf("maindl for an unpinned client was not forwarded: %q", w.Body.String())
	}
	if got := common.ClientUpstream(ip); got != "" {
		t.Errorf("the client was pinned to %q by a maindl download; it must stay unpinned", got)
	}

	// Anything else the same client asks the race host for is still answered here.
	r2 := httptest.NewRequest("POST", "http://"+host+"/RaceService/NintendoRacingService.asmx", strings.NewReader("x"))
	r2.Host = host
	r2.RemoteAddr = ip + ":1235"
	if forwardRoutedGame(httptest.NewRecorder(), r2) {
		t.Error("a race service request other than maindl was forwarded for an unpinned client")
	}
}

// With nowhere to send Mario Kart Wii (it is served here), maindl is left to this server as before.
func TestMainDLWithoutUpstreamStaysLocal(t *testing.T) {
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) {}) // loads the config; mkcPin is then overridden
	oldPin := mkcPin
	mkcPin = func() string { return "" }
	t.Cleanup(func() { mkcPin = oldPin })

	const host = "mariokartwii.race.gs.nintendowifi.net"
	r := httptest.NewRequest("GET", "http://"+host+"/raceservice/maindl_us_en.ashx", nil)
	r.Host = host
	r.RemoteAddr = "203.0.113.78:1234"
	if forwardRoutedGame(httptest.NewRecorder(), r) {
		t.Fatal("maindl was forwarded although Mario Kart Wii has no upstream")
	}
}
