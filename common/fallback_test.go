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
