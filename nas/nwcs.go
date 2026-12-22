package nas

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
	"wwfc/logging"
	"wwfc/wpf"

	"github.com/logrusorgru/aurora/v3"
)

// nwcs.wapp.wii.com/wpf/: the monthly event and Message Board letters of the PMD: Adventure Squad games (wpf/).
// The signing keys are not part of the repository; they are read from wpf-keys/. Caddy sends only /wpf/ here.
var wpfServer = &wpf.Server{KeyDir: "wpf-keys"}

func handleNWCS(w http.ResponseWriter, r *http.Request) {
	name, ok := strings.CutPrefix(r.URL.Path, "/wpf/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	data, modified, err := wpfServer.File(name, time.Now())
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		logging.Error("WPF", "Failed to build", aurora.Cyan(name), err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, name, modified, bytes.NewReader(data))
}
