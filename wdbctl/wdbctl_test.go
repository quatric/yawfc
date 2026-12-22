package wdbctl

import (
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func get(t *testing.T, target string) *http.Response {
	t.Helper()
	r := httptest.NewRequest("GET", "https://"+Host+target, nil)
	w := httptest.NewRecorder()
	Handler(w, r)
	return w.Result()
}

func TestAnswers(t *testing.T) {
	const mac = "dsmac=A06C0602C46C"
	for _, tc := range []struct {
		target, response, body string
	}{
		{"/ds/service/report.cgi?" + mac + "&ssid=x&wep=00&channel=1&encflag=0", "OK-APREPORT", "OK-APREPORT"},
		{"/ds/service/index.cgi?page=contentscheck&" + mac + "&token=t", "OK-STATUS", "OK-STATUS"},
		{"/ds/service/log.cgi?" + mac + "&log=x", "OK-LOG", "OK-LOG"},
		{"/ds/service/channelcheck.cgi?" + mac + "&channelstatus=0", "OK-CHANNEL", "0"},
		{"/ds/service/browsercheck.cgi?" + mac + "&browserhash=&ggid=", "OK-BROWSERCHECK", "OK-BROWSERUPDATE"},
		{"/ds/service/beaconcheck.cgi?" + mac + "&pokemonhash=", "OK-BEACONCHECK", "OK-POKEMONUPDATE"},
		{"/ds/service/ap_beacon.cgi?" + mac + "&hash=" + "abcdef0123456789abcdef0123456789", "OK-APBEACONUPDATE", "OK-APBEACONUPDATE"},
	} {
		res := get(t, tc.target)
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != 200 || string(body) != tc.body {
			t.Errorf("%s: %d %q, want 200 %q", tc.target, res.StatusCode, body, tc.body)
		}
		// The card looks the header up by exactly this name.
		if v := res.Header[responseHeader]; len(v) != 1 || v[0] != tc.response { //nolint:staticcheck // not canonical on purpose
			t.Errorf("%s: %s %q, want %q", tc.target, responseHeader, v, tc.response)
		}
		if res.Header.Get("Content-Length") != strconv.Itoa(len(tc.body)) {
			t.Errorf("%s: Content-Length %q", tc.target, res.Header.Get("Content-Length"))
		}
		// An "NG-" value is an error to the card, and its buffer holds 512 bytes.
		if len(tc.response) >= 3 && tc.response[:3] == "NG-" || len(body) == 0 || len(body) > 512 {
			t.Errorf("%s: unusable answer %q %q", tc.target, tc.response, body)
		}
	}
}

func TestBeaconConfig(t *testing.T) {
	for _, hash := range []string{"", "&hash=" + noHash} {
		res := get(t, "/ds/service/ap_beacon.cgi?dsmac=A06C0602C46C"+hash)
		b, _ := io.ReadAll(res.Body)
		if len(b) != 376 {
			t.Fatalf("hash %q: %d bytes, want 376", hash, len(b))
		}
		if got := string(b[:len(Host)]); got != Host || b[len(Host)] != 0 {
			t.Errorf("host field %q", b[:40])
		}
		if m := binary.LittleEndian.Uint16(b[0x100:]); m != IntervalMinutes {
			t.Errorf("interval %d", m)
		}
		if b[0x105] >= 8 {
			t.Errorf("count %d would panic the card", b[0x105])
		}
	}
}

func TestStatusInterval(t *testing.T) {
	b, _ := io.ReadAll(get(t, "/ds/service/status.cgi?dsmac=A06C0602C46C&status=200").Body)
	if len(b) != 2 || int16(binary.LittleEndian.Uint16(b)) != IntervalMinutes {
		t.Errorf("status body %x", b)
	}
}

func TestNotFound(t *testing.T) {
	for _, target := range []string{"/", "/ds/service/", "/ds/service/other.cgi", "/ds/service/index.cgi", "/ds/service/index.cgi?page=x"} {
		if res := get(t, target); res.StatusCode != 404 {
			t.Errorf("%s: %d", target, res.StatusCode)
		}
	}
	w := httptest.NewRecorder()
	Handler(w, httptest.NewRequest("POST", "https://"+Host+"/ds/service/report.cgi", nil))
	if w.Code != 404 {
		t.Errorf("POST: %d", w.Code)
	}
}

func TestHostRe(t *testing.T) {
	for host, want := range map[string]bool{
		"nwdsrvwdbctl.nintendo.co.jp":      true,
		"nwdsrvwdbctl.nintendo.co.jp:443":  true,
		"nintendo.co.jp":                   false,
		"xnwdsrvwdbctl.nintendo.co.jp":     false,
		"nwdsrvwdbctl.nintendo.co.jp.evil": false,
	} {
		if HostRe.MatchString(host) != want {
			t.Errorf("%s: want %v", host, want)
		}
	}
}
