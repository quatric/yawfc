package api

import (
	"net"
	"net/http"
	"wwfc/database"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const APIErrorInvalidIP APIErrorString = "invalid_ip"

type IPBanRequestSpec struct {
	AuthInfo
	GameID string `json:"gameid"`
	IP     string `json:"ip"`
}

func parseIPBan(w http.ResponseWriter, r *http.Request) (IPBanRequestSpec, bool) {
	var req IPBanRequestSpec
	if err := parsePost(r, w, &req, RoleModerator); err != nil {
		return req, false
	}
	req.GameID = database.NormalizeIPBanGame(req.GameID)
	if req.GameID == "" || !isAlnum(req.GameID) {
		replyError(w, http.StatusBadRequest, APIErrorInvalidGame)
		return req, false
	}
	if net.ParseIP(req.IP) == nil {
		replyError(w, http.StatusBadRequest, APIErrorInvalidIP)
		return req, false
	}
	return req, true
}

func isAlnum(s string) bool {
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// HandleIPBan bans an IP address from a game (region letter ignored).
func HandleIPBan(w http.ResponseWriter, r *http.Request) {
	req, ok := parseIPBan(w, r)
	if !ok {
		return
	}
	if !db.AddIPBan(req.GameID, req.IP) {
		replyError(w, http.StatusInternalServerError, APIErrorBanFailed)
		return
	}
	replyOK(w, nil)
	logging.Notice("API:admin", "IP ban:", aurora.Cyan(req.GameID), aurora.Cyan(req.IP))
}

func HandleIPUnban(w http.ResponseWriter, r *http.Request) {
	req, ok := parseIPBan(w, r)
	if !ok {
		return
	}
	if !db.RemoveIPBan(req.GameID, req.IP) {
		replyError(w, http.StatusInternalServerError, APIErrorUnbanFailed)
		return
	}
	replyOK(w, nil)
	logging.Notice("API:admin", "IP unban:", aurora.Cyan(req.GameID), aurora.Cyan(req.IP))
}

func HandleIPBans(w http.ResponseWriter, r *http.Request) {
	var req ReportsRequestSpec
	if err := parsePost(r, w, &req, RoleModerator); err != nil {
		return
	}
	bans, ok := db.ListIPBans()
	if !ok {
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	replyOK(w, bans)
}
