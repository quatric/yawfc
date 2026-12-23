package nas

import (
	"net/http"
	"regexp"
	"time"
	"wwfc/acww"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// axing.nintendowifi.net: Animal Crossing: Wild World fetches its Nintendo letter and bulletin board notice
// from /axmail/forest_{mail,bbs}_USA.bin, or /axmail/EUR/forest_{mail,bbs}_<language>.bin in Europe. A new one
// The Japanese and Korean versions ask www.nintendo.co.jp for /ds/admj/oidydm/forest_{mail,bbs}_{JPN,KOR}.bin.
// A new one starts on each scheduled date (acww/schedule.go); the serial that makes the game accept it is
// kept in axing/state.json.
var acwwPaths = []struct {
	host *regexp.Regexp
	path *regexp.Regexp // captures "mail" or "bbs", and the language
}{
	{regexp.MustCompile(`^axing\.`), regexp.MustCompile(`^/axmail/forest_(mail|bbs)_(USA)\.bin$`)},
	{regexp.MustCompile(`^axing\.`), regexp.MustCompile(`^/axmail/EUR/forest_(mail|bbs)_(ENG|GER|FRA|SPN|ITA)\.bin$`)},
	{regexp.MustCompile(`^www\.`), regexp.MustCompile(`^/ds/admj/oidydm/forest_(mail|bbs)_(JPN|KOR)\.bin$`)},
}

var acwwMailbox = &acww.Mailbox{
	StatePath: "axing/state.json",
	OnNewLetter: func(l acww.Letter, serial uint16) {
		logging.Notice("ACWW", "Now distributing", aurora.Cyan(l.ItemName), "serial", aurora.Cyan(serial))
		logging.Event("acww_letter", map[string]any{"item": l.ItemName, "serial": serial})
	},
}

func handleAxing(w http.ResponseWriter, r *http.Request) {
	var m []string
	for _, p := range acwwPaths {
		if m == nil && p.host.MatchString(r.Host) {
			m = p.path.FindStringSubmatch(r.URL.Path)
		}
	}
	if m == nil {
		http.NotFound(w, r)
		return
	}
	data, err := acwwMailbox.File(m[1] == "bbs", m[2], time.Now())
	if err != nil {
		logging.Error("ACWW", "Failed to build", aurora.Cyan(r.URL.Path), err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}
