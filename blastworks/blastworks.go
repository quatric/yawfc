// Package blastworks is the depot of Blast Works: Build, Trade, Destroy (Wii, RBR*), https://blastworksdepot.com/.
//
// The game keeps Budcat's depot server for sharing edit data: the console POSTs it and then mails the link to a
// friend (a Wii Message Board message), who downloads it. Both are plain HTTPS requests made with NHTTP, not
// WiiConnect24 tasks:
//
//	POST /post                       form fields id (the console's 16-digit decimal code), type, token (optional),
//	                                 data (the edit data) and thumbnail (optional)
//	GET  /download?wii=<id>&token=<t>  the stored data, as received
//
// A body of exactly "BWD Token Error" or "BWD Failed" is the game's failure reply (HTTP status stays 200); anything
// else with a 2xx status is success. The game turns '+', '/' and '=' of the token into '.', '-' and '*' in the
// download link, so tokens are stored in that form. What the data is, is the game's business: it is kept verbatim.
package blastworks

import (
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const (
	maxBody = 8 << 20 // the whole upload; edit data is far smaller

	replyTokenError = "BWD Token Error"
	replyFailed     = "BWD Failed"
)

// depotStore is the part of database.Connection used here.
type depotStore interface {
	PutBlastWorks(u database.BlastWorksUpload) error
	GetBlastWorks(wii, token string) (database.BlastWorksUpload, error)
}

var store depotStore

var (
	wiiRe      = regexp.MustCompile(`^[0-9]{1,20}$`)
	tokenFix   = strings.NewReplacer("+", ".", "/", "-", "=", "*")
	kindUnsafe = regexp.MustCompile(`[^A-Za-z0-9_.-]`)
)

// Start connects to the database; without it every request fails the way the game expects.
func Start(config common.Config) {
	db := database.Start(config)
	store = &db
}

// Token puts a token in the form the download link uses (and so the form it is stored in).
func Token(t string) string { return tokenFix.Replace(strings.TrimSpace(t)) }

// Handler serves blastworksdepot.com.
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	switch r.URL.Path {
	case "/post":
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		post(w, r)
	case "/download":
		download(w, r)
	default:
		http.NotFound(w, r)
	}
}

func reply(w http.ResponseWriter, s string) {
	_, _ = io.WriteString(w, s) // no newline: the game compares the whole body
}

func post(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseMultipartForm(1 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		logging.Warn("BLASTWORKS", "Bad upload:", aurora.Cyan(err.Error()))
		reply(w, replyFailed)
		return
	}
	wii := r.FormValue("id")
	data := r.FormValue("data")
	if !wiiRe.MatchString(wii) || data == "" || store == nil {
		reply(w, replyFailed)
		return
	}
	u := database.BlastWorksUpload{
		Wii:   wii,
		Token: Token(r.FormValue("token")),
		Kind:  kindUnsafe.ReplaceAllString(r.FormValue("type"), "_"),
		Data:  []byte(data),
	}
	if t := r.FormValue("thumbnail"); t != "" {
		u.Thumbnail = []byte(t)
	}
	if err := store.PutBlastWorks(u); err != nil {
		logging.Error("BLASTWORKS", "Storing an upload failed:", err)
		reply(w, replyFailed)
		return
	}
	logging.Info("BLASTWORKS", "Stored", aurora.BrightCyan(len(u.Data)), "bytes from", aurora.Cyan(wii))
	reply(w, "OK")
}

func download(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	wii, token := q.Get("wii"), Token(q.Get("token"))
	if !wiiRe.MatchString(wii) {
		reply(w, replyTokenError)
		return
	}
	if store == nil {
		reply(w, replyFailed)
		return
	}
	u, err := store.GetBlastWorks(wii, token)
	switch {
	case errors.Is(err, database.ErrBlastWorksNotFound):
		reply(w, replyFailed)
	case err != nil:
		logging.Error("BLASTWORKS", "Reading an upload failed:", err)
		reply(w, replyFailed)
	default:
		_, _ = w.Write(u.Data)
	}
}
