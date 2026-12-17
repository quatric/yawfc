package common

import "testing"

func TestFallbackPin(t *testing.T) {
	local := []string{"AMQ", "WAJ"}
	for _, tc := range []struct{ dns, gamecd, want string }{
		{"", "RMCE", ""},                   // no fallback configured: serve here
		{"1.2.3.4", "AMQE", ""},            // local game
		{"1.2.3.4", "WAJP", ""},            // local game, other region
		{"1.2.3.4", "RMCE", "dns=1.2.3.4"}, // unlisted game falls back
		{"1.2.3.4", "", ""},                // no game code: never forwarded
	} {
		if got := fallbackPin(tc.dns, local, tc.gamecd); got != tc.want {
			t.Errorf("fallbackPin(%q, %q) = %q, want %q", tc.dns, tc.gamecd, got, tc.want)
		}
	}
}

func TestFallbackPinForDS(t *testing.T) {
	cmutex.Lock()
	saved, savedLoaded := config, configLoaded
	cmutex.Unlock()
	defer func() {
		cmutex.Lock()
		config, configLoaded = saved, savedLoaded
		cmutex.Unlock()
	}()

	set := func(dns, dsDNS string) {
		cmutex.Lock()
		config, configLoaded = Config{FallbackDNS: dns, FallbackDNSDS: dsDNS, LocalGames: []string{"AMQ"}}, true
		cmutex.Unlock()
	}

	set("1.1.1.1", "2.2.2.2")
	if got := FallbackPinFor("AMCE", true); got != "dns=2.2.2.2" {
		t.Errorf("DS with a DS fallback = %q", got)
	}
	if got := FallbackPinFor("RMCE", false); got != "dns=1.1.1.1" {
		t.Errorf("Wii with a DS fallback = %q", got)
	}
	if got := FallbackPin("RMCE"); got != "dns=1.1.1.1" {
		t.Errorf("FallbackPin = %q", got)
	}
	if got := FallbackPinFor("AMQE", true); got != "" {
		t.Errorf("a local DS game was forwarded: %q", got)
	}
	set("1.1.1.1", "")
	if got := FallbackPinFor("AMCE", true); got != "dns=1.1.1.1" {
		t.Errorf("DS without a DS fallback = %q", got)
	}
	set("", "2.2.2.2")
	if got := FallbackPinFor("AMCE", true); got != "" {
		t.Errorf("DS with no fallback at all = %q", got)
	}

	// A DS handed to the DS fallback has its TLS terminated here, like one handed to the Wii fallback.
	if got := TLSPassthroughHost("dns=2.2.2.2", "nas.nintendowifi.net", "1.1.1.1", "2.2.2.2"); got != "" {
		t.Errorf("DS TLS was piped through: %q", got)
	}
}
