// Package wus answers the Wii's "who has this game" service, wus.wapp.wii.com. A WiiConnect24 game tells it that the
// console has the game (/notify) and asks which of its friends do (/inquiry), and then offers only those friends.
// Wii Music, WarioWare D.I.Y. Showcase, Animal Crossing and Wii no Ma use it.
//
// Every friend is reported to have the game. A wrong "no" would be the costly answer: Wii Music asks only once a day, so
// it would hide that friend until the next day.
package wus

import (
	"io"
	"net/http"
	"strings"

	"wwfc/logging"
)

const (
	notifyDone  = "001"
	inquiryDone = "011"
	maxFriends  = 100 // the size of the Wii's address book
)

// Handler serves both addresses. The games accept an answer only with its exact X-RESULT and one digit per friend asked about.
func Handler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	result, answer := notifyDone, ""
	switch r.URL.Path {
	case "/notify":
	case "/inquiry":
		friends := strings.Count(r.FormValue("chkno"), ",") + 1
		if friends > maxFriends {
			http.Error(w, "too many friends", http.StatusBadRequest)
			return
		}
		result, answer = inquiryDone, strings.Repeat("1", friends)
	default:
		http.NotFound(w, r)
		return
	}
	if game := r.Header.Get("X-GAMECD"); len(game) == 4 {
		logging.Info("WUS", r.URL.Path, "from", game+", friends asked about:", len(answer))
	}
	w.Header().Set("X-RESULT", result)
	w.Header().Set("X-WUS-Host", "rc24.xyz")
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	_, _ = io.WriteString(w, answer)
}
