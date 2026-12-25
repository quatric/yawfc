package api

import (
	"net/http"
	"strconv"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const (
	APIErrorInvalidGame   APIErrorString = "invalid_game"
	APIErrorInvalidLevel  APIErrorString = "invalid_level"
	APIErrorLevelNotFound APIErrorString = "level_not_found"
	APIErrorQueryFailed   APIErrorString = "query_failed"
	APIErrorInvalidToken  APIErrorString = "invalid_token"
)

// The three Mario vs. Donkey Kong games, by the slug the site uses, mapped to their game names.
var mvdkGames = map[string]string{
	"march-of-the-minis": "mmvdkds",
	"mini-land-mayhem":   "playgroundds",
	"minis-march-again":  "mvsdk25ds",
}

func mvdkGameID(slug string) (int, bool) {
	name, ok := mvdkGames[slug]
	if !ok {
		return 0, false
	}
	return common.GetGameIDOrPanic(name), true
}

// HandleLevels lists a game's public levels: GET /api/levels?game=<slug>&sort=newest|top&limit=24&offset=0
func HandleLevels(w http.ResponseWriter, r *http.Request) {
	query, err := parseGet(r, w, RoleNone)
	if err != nil {
		return
	}

	gameID, ok := mvdkGameID(query.Get("game"))
	if !ok {
		replyError(w, http.StatusBadRequest, APIErrorInvalidGame)
		return
	}
	sort := query.Get("sort")
	if sort != "newest" && sort != "top" {
		sort = "newest"
	}
	limit, offset := 24, 0
	if v, err := strconv.Atoi(query.Get("limit")); err == nil && v >= 1 && v <= 100 {
		limit = v
	}
	if v, err := strconv.Atoi(query.Get("offset")); err == nil && v >= 0 {
		offset = v
	}

	levels, err := db.ListSakeLevels(gameID, sort, limit, offset)
	if err != nil {
		logging.Error("API", "Listing levels:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	replyOK(w, map[string]any{"game": query.Get("game"), "levels": levels})
}

// HandleLevelData returns one public level's file, for playing it in the browser: GET /api/level/data?game=<slug>&id=<id>
func HandleLevelData(w http.ResponseWriter, r *http.Request) {
	query, err := parseGet(r, w, RoleNone)
	if err != nil {
		return
	}

	gameID, ok := mvdkGameID(query.Get("game"))
	if !ok {
		replyError(w, http.StatusBadRequest, APIErrorInvalidGame)
		return
	}
	id, err := strconv.ParseInt(query.Get("id"), 10, 32)
	if err != nil || id <= 0 {
		replyError(w, http.StatusBadRequest, APIErrorInvalidLevel)
		return
	}

	data, err := db.SakeLevelData(gameID, int32(id))
	if err != nil {
		logging.Error("API", "Reading level:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	if data == nil {
		replyError(w, http.StatusNotFound, APIErrorLevelNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}

type ReportsRequestSpec struct {
	AuthInfo
}

// HandleReports lists the reported levels of all three games, most reported first.
func HandleReports(w http.ResponseWriter, r *http.Request) {
	req := ReportsRequestSpec{}
	if err := parsePost(r, w, &req, RoleModerator); err != nil {
		return
	}

	ids := []int{}
	slugOf := map[int]string{}
	for slug := range mvdkGames {
		id, _ := mvdkGameID(slug)
		ids = append(ids, id)
		slugOf[id] = slug
	}

	reports, err := db.ListSakeReports(ids)
	if err != nil {
		logging.Error("API", "Listing reports:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	out := make([]map[string]any, 0, len(reports))
	for _, rep := range reports {
		out = append(out, map[string]any{
			"game": slugOf[rep.GameID], "level_id": rep.LevelID, "reports": rep.Reports, "reporters": rep.Reporters,
			"first": rep.First, "last": rep.Last, "exists": rep.Exists, "name": rep.Name, "author": rep.Author,
		})
	}
	replyOK(w, map[string]any{"reports": out})
}

type LevelRemoveRequestSpec struct {
	AuthInfo
	Game      string `json:"game"`
	Level     int32  `json:"level"`
	Moderator string `json:"moderator"`
}

// HandleLevelRemove deletes one level with its ratings and reports, or just the leftover reports of a level that is already gone.
func HandleLevelRemove(w http.ResponseWriter, r *http.Request) {
	req := LevelRemoveRequestSpec{}
	if err := parsePost(r, w, &req, RoleModerator); err != nil {
		return
	}

	gameID, ok := mvdkGameID(req.Game)
	if !ok {
		replyError(w, http.StatusBadRequest, APIErrorInvalidGame)
		return
	}
	if req.Level <= 0 {
		replyError(w, http.StatusBadRequest, APIErrorInvalidLevel)
		return
	}
	moderator := req.Moderator
	if moderator == "" {
		moderator = "admin"
	}

	removed, err := db.RemoveSakeLevel(gameID, req.Level)
	if err != nil {
		logging.Error("API", "Removing level:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	if !removed {
		replyError(w, http.StatusNotFound, APIErrorLevelNotFound)
		return
	}

	logging.Notice("API:"+moderator, "Removed level", aurora.Cyan(req.Level), "from", aurora.BrightCyan(req.Game))
	replyOK(w, nil)
}

type LevelActRequestSpec struct {
	AuthInfo
	Action string `json:"action"` // "remove" or "dismiss"
	Game   string `json:"game"`   // the game's server name, as in the report link
	Level  int32  `json:"level"`
	Token  string `json:"token"`
}

// HandleLevelAct acts on a reported level for whoever holds the signed link from the report's Discord message:
// "remove" deletes the level, "dismiss" clears its reports.
func HandleLevelAct(w http.ResponseWriter, r *http.Request) {
	req := LevelActRequestSpec{}
	if err := parsePost(r, w, &req, RoleNone); err != nil {
		return
	}

	known := req.Game == jwtbGame
	for _, name := range mvdkGames {
		known = known || name == req.Game
	}
	if !known || (req.Action != "remove" && req.Action != "dismiss") || req.Level <= 0 {
		replyError(w, http.StatusBadRequest, APIErrorInvalidLevel)
		return
	}
	if !common.MvdkActionTokenValid(apiSecret, req.Action, req.Game, req.Level, req.Token) {
		replyError(w, http.StatusUnauthorized, APIErrorInvalidToken)
		return
	}

	gameID := common.GetGameIDOrPanic(req.Game)
	var err error
	if req.Game == jwtbGame {
		// Songs have no reports to dismiss; the link only removes one.
		if req.Action == "remove" {
			_, err = db.RemoveSakeSong(gameID, req.Level)
		}
	} else if req.Action == "remove" {
		_, err = db.RemoveSakeLevel(gameID, req.Level)
	} else {
		_, err = db.DismissSakeReports(gameID, req.Level)
	}
	if err != nil {
		logging.Error("API", "Acting on reported level:", err)
		replyError(w, http.StatusInternalServerError, APIErrorQueryFailed)
		return
	}
	logging.Notice("API:report-link", aurora.Cyan(req.Action), "level", aurora.Cyan(req.Level), "of", aurora.BrightCyan(req.Game))
	replyOK(w, nil)
}
