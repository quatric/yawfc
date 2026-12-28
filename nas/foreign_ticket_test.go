//go:build integration

package nas

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wwfc/common"
)

func ticketBody(ticket string) string {
	return "<ns1:GetMyRecords><ns1:loginTicket>" + ticket + "</ns1:loginTicket></ns1:GetMyRecords>"
}

func TestHasForeignTicket(t *testing.T) {
	ours := common.GPCMLoginTicket{ProfileID: 1000000001}.Marshal("mariokartwii")
	for _, tc := range []struct {
		body string
		want bool
	}{
		{ticketBody("AAAAAAAAAAAAAAAAAAAAAA__"), true},
		{ticketBody(ours), false},
		{"<getmyrecords/>", false},
	} {
		if got := hasForeignTicket([]byte(tc.body)); got != tc.want {
			t.Errorf("hasForeignTicket(%q) = %v, want %v", tc.body, got, tc.want)
		}
	}
}

// A console whose pin is gone keeps its upstream's ticket, so its SAKE requests must still go there.
func TestMarioKartSakeWithoutPinFollowsTheTicket(t *testing.T) {
	body := ticketBody("AAAAAAAAAAAAAAAAAAAAAA__")
	var seen []string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Host+" "+string(b))
		w.Header().Set("Content-Type", "text/xml")
		_, _ = io.WriteString(w, "<upstream/>")
	}))
	defer up.Close()

	got := mkcLocal(t, strings.TrimPrefix(up.URL, "http://"))
	if w := mkcPost(t, "mkc.rc24.xyz", "/SakeIDService", body); w.Body.String() != "<upstream/>" {
		t.Errorf("Channel: got %d %q, want the upstream's answer", w.Code, w.Body.String())
	}

	start := time.Now()
	r := httptest.NewRequest("POST", "http://"+mkcSakeHost+mkcSakeRoute, strings.NewReader(body))
	w := httptest.NewRecorder()
	if !forwardRoutedGame(w, r) || w.Body.String() != "<upstream/>" {
		t.Errorf("game: not forwarded (%d %q after %s)", w.Code, w.Body.String(), time.Since(start))
	}

	want := []string{mkcSakeHost + " " + body, mkcSakeHost + " " + body}
	if strings.Join(seen, "|") != strings.Join(want, "|") {
		t.Errorf("upstream saw %q, want %q", seen, want)
	}
	if len(*got) != 0 {
		t.Errorf("answered here too: %q", *got)
	}
}

func TestMarioKartChannelSakeKeepsOurTicketHereDespiteAPin(t *testing.T) {
	got := mkcLocal(t, "127.0.0.1:1")
	mkcPinClient(t, "127.0.0.1:1") // nothing listening
	body := ticketBody(common.GPCMLoginTicket{ProfileID: 1000000001}.Marshal("mariokartwii"))
	if w := mkcPost(t, "mkc.rc24.xyz", "/SakeIDService", body); w.Code != http.StatusOK || len(*got) != 1 {
		t.Errorf("got %d, local handler saw %q, want the request answered here", w.Code, *got)
	}
}
