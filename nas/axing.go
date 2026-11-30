package nas

import (
	"net/http"
	"strings"
	"time"
	"wwfc/acww"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// axing.nintendowifi.net: Animal Crossing: Wild World fetches /axmail/forest_mail_USA.bin for its
// Nintendo letter. A new letter starts on each scheduled date (acww/schedule.go); the serial that
// makes the game accept it is kept in axing/state.json.
var acwwMailbox = &acww.Mailbox{
	StatePath: "axing/state.json",
	OnNewLetter: func(l acww.Letter, serial uint16) {
		logging.Notice("ACWW", "Now distributing", aurora.Cyan(l.ItemName), "serial", aurora.Cyan(serial))
		logging.Event("acww_letter", map[string]any{"item": l.ItemName, "serial": serial})
	},
}

func handleAxing(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "forest_mail") {
		http.NotFound(w, r)
		return
	}
	data, err := acwwMailbox.Letter(time.Now())
	if err != nil {
		logging.Error("ACWW", "Failed to build letter:", err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}
