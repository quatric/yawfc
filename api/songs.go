package api

import (
	"net/http"
	"strconv"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
	"wwfc/sake"

	"github.com/logrusorgru/aurora/v3"
)

// The Jam with the Band game the song site lists.
const jwtbGame = "bandbrosEUds"

// RenumberedSong is the new ID of a song that used to be under oldID.
func RenumberedSong(oldID int32) (int32, bool) {
	return db.RenumberedSakeID(common.GetGameIDOrPanic(jwtbGame), "bbdx_scores", oldID)
}

// ListSongs lists the songs with their names and creators decoded to plain text.
func ListSongs(sort string, limit, offset int) ([]database.SakeSong, error) {
	songs, err := db.ListSakeSongs(common.GetGameIDOrPanic(jwtbGame), sort, limit, offset)
	for i := range songs {
		songs[i].Name = sake.BandBrosDecode(songs[i].Name)
		songs[i].Creator = sake.BandBrosDecode(songs[i].Creator)
	}
	return songs, err
}

// RemoveSong deletes a player's song with its ratings; it reports false if there was none.
func RemoveSong(id int32) (bool, error) {
	return db.RemoveSakeSong(common.GetGameIDOrPanic(jwtbGame), id)
}

// HandleSongs lists the songs: GET /api/songs?sort=newest|top&limit=24&offset=0. Names are decoded to plain text.
func HandleSongs(w http.ResponseWriter, r *http.Request) {
	query, err := parseGet(r, w, RoleNone)
	if err != nil {
		return
	}
	sort := query.Get("sort")
	if sort != "newest" && sort != "top" {
		sort = "newest"
	}
	limit, offset := 24, 0
	if v, err := strconv.Atoi(query.Get("limit")); err == nil && v >= 1 && v <= 500 {
		limit = v
	}
	if v, err := strconv.Atoi(query.Get("offset")); err == nil && v >= 0 {
		offset = v
	}

	songs, err := ListSongs(sort, limit, offset)
	if err != nil {
		logging.Error("API", "Listing songs:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	replyOK(w, map[string]any{"songs": songs})
}

type SongRemoveRequestSpec struct {
	AuthInfo
	Song      int32  `json:"song"`
	Moderator string `json:"moderator"`
}

// HandleSongRemove deletes one player's song with its ratings. Nintendo's own songs cannot be removed.
func HandleSongRemove(w http.ResponseWriter, r *http.Request) {
	req := SongRemoveRequestSpec{}
	if err := parsePost(r, w, &req, RoleModerator); err != nil {
		return
	}
	if req.Song <= 0 {
		replyError(w, http.StatusBadRequest, APIErrorInvalidLevel)
		return
	}
	moderator := req.Moderator
	if moderator == "" {
		moderator = "admin"
	}
	removed, err := RemoveSong(req.Song)
	if err != nil {
		logging.Error("API", "Removing song:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	if !removed {
		replyError(w, http.StatusNotFound, APIErrorLevelNotFound)
		return
	}
	logging.Notice("API:"+moderator, "Removed song", aurora.Cyan(req.Song))
	replyOK(w, nil)
}
