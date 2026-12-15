package nas

import (
	"net/http"
	"testing"
)

func TestRewriteRMCHost(t *testing.T) {
	for _, tc := range []struct {
		gamecd, host, want string
	}{
		{"RMCJ", "naswii.nintendowifi.net", "naswii.wiimmfi.de"},
		{"RMCE", "naswii.nintendowifi.net:80", "naswii.wiimmfi.de:80"},
		{"RMCP", "NASWII.nintendowifi.net", "naswii.wiimmfi.de"},
		{"RMCJ", "naswii.wiimmfi.de", "naswii.wiimmfi.de"},
		{"RMCJ", "nas.nintendowifi.net", "nas.nintendowifi.net"},
		{"RMCJ", "naswii.nintendowifi.net.evil.com", "naswii.nintendowifi.net.evil.com"},
		{"RSBE", "naswii.nintendowifi.net", "naswii.nintendowifi.net"},
		{"", "naswii.nintendowifi.net", "naswii.nintendowifi.net"},
	} {
		r := &http.Request{Host: tc.host}
		rewriteRMCHost(r, tc.gamecd)
		if r.Host != tc.want {
			t.Errorf("gamecd %q host %q: got %q, want %q", tc.gamecd, tc.host, r.Host, tc.want)
		}
	}
}
