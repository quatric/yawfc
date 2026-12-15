package nas

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"wwfc/common"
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

// The client's TLS connection follows the host it logged in to; an RMC login must keep recording the Nintendo name
// (a wiimmfi.de name makes the TLS get piped to Wiimmfi, which refuses a Wii's SSLv3 hello with error 20100).
func TestRMCLoginNotesOriginalHost(t *testing.T) {
	// GetConfig reads config.xml from the working directory; give it an empty one (no routes, no fallback DNS).
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.xml"), []byte("<config></config>"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	body := "gamecd=" + common.Base64DwcEncoding.EncodeToString([]byte("RMCJ"))
	r := httptest.NewRequest(http.MethodPost, "http://naswii.nintendowifi.net/ac", strings.NewReader(body))
	r.RemoteAddr = "203.0.113.50:4000"
	r.Host = "naswii.nintendowifi.net"
	forwardRoutedGame(httptest.NewRecorder(), r)
	if got := common.ClientHost("203.0.113.50"); got != "naswii.nintendowifi.net" {
		t.Errorf("recorded login host = %q, want naswii.nintendowifi.net", got)
	}
	if r.Host != "naswii.wiimmfi.de" {
		t.Errorf("request Host = %q, want naswii.wiimmfi.de", r.Host)
	}
}
