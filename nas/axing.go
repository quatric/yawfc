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
// starts on each scheduled date (acww/schedule.go); the serial that makes the game accept it is kept in
// axing/state.json. The Japanese and Korean versions use another host and file layout and are not served.
var acwwPath = regexp.MustCompile(`^/axmail/(?:forest_(mail|bbs)_(USA)|EUR/forest_(mail|bbs)_(ENG|GER|FRA|SPN|ITA))\.bin$`)

var acwwMailbox = &acww.Mailbox{
	StatePath: "axing/state.json",
	OnNewLetter: func(l acww.Letter, serial uint16) {
		logging.Notice("ACWW", "Now distributing", aurora.Cyan(l.ItemName), "serial", aurora.Cyan(serial))
		logging.Event("acww_letter", map[string]any{"item": l.ItemName, "serial": serial})
	},
}

func handleAxing(w http.ResponseWriter, r *http.Request) {
	m := acwwPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		http.NotFound(w, r)
		return
	}
	data, err := acwwMailbox.File(m[1]+m[3] == "bbs", m[2]+m[4], time.Now())
	if err != nil {
		logging.Error("ACWW", "Failed to build", aurora.Cyan(r.URL.Path), err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}
