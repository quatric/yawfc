package api

import (
	"errors"
	"net/http"
	"wwfc/database"
	"wwfc/gpcm"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const (
	APIErrorInvalidFriendCode APIErrorString = "invalid_friend_code"
	APIErrorProfileNotFound   APIErrorString = "profile_not_found"
	APIErrorProfileHasData    APIErrorString = "profile_has_data"
	APIErrorProfileIDInUse    APIErrorString = "profile_id_in_use"
)

type AdoptProfileRequestSpec struct {
	AuthInfo
	ProfileID    uint32 `json:"pid"`        // the profile this server created for the save
	FriendCode   string `json:"friendcode"` // the friend code the game shows, or
	OldProfileID uint32 `json:"oldpid"`     // the profile ID in the save
}

// HandleAdoptProfile changes the ID of a profile made here to the one its save already holds from another server, for a
// DS game that stops with error 60000. See database.AdoptProfileID.
func HandleAdoptProfile(w http.ResponseWriter, r *http.Request) {
	var req AdoptProfileRequestSpec
	if err := parsePost(r, w, &req, RoleAdmin); err != nil {
		return
	}

	if req.ProfileID == 0 || (req.FriendCode == "") == (req.OldProfileID == 0) {
		replyError(w, http.StatusBadRequest, APIErrorInvalidProfileID)
		return
	}

	pid, checksumOK, err := db.AdoptProfileID(req.ProfileID, req.OldProfileID, req.FriendCode)
	switch {
	case err == nil:
	case errors.Is(err, database.ErrProfileNotFound):
		replyError(w, http.StatusNotFound, APIErrorProfileNotFound)
		return
	case errors.Is(err, database.ErrWrongFriendCode):
		replyError(w, http.StatusBadRequest, APIErrorInvalidFriendCode)
		return
	case errors.Is(err, database.ErrReservedProfileIDRange):
		replyError(w, http.StatusBadRequest, APIErrorInvalidProfileID)
		return
	case errors.Is(err, database.ErrProfileInUse):
		replyError(w, http.StatusConflict, APIErrorProfileHasData)
		return
	case errors.Is(err, database.ErrProfileIDInUse):
		replyError(w, http.StatusConflict, APIErrorProfileIDInUse)
		return
	default:
		logging.Error("API:admin", "Adopt profile:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}

	// A session still open under the old ID would write records for a profile that no longer exists.
	if pid != req.ProfileID {
		gpcm.KickPlayer(req.ProfileID, "network_error")
	}

	// A friend code whose check digits didn't match this game was still used (it may be from another server with a
	// different checksum), so the caller sees that here rather than being told it matched when it didn't.
	replyOK(w, map[string]any{"pid": pid, "checksum_ok": checksumOK})
	logging.Notice("API:admin", "Adopt profile:", aurora.Cyan(req.ProfileID), "is now", aurora.Cyan(pid))
}
