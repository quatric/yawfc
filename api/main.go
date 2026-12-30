package api

import (
	"net/http"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

var (
	db database.Connection

	apiSecret string
)

func StartServer(reload bool) {
	// Get config
	config := common.GetConfig()

	apiSecret = config.APISecret
	if apiSecret == "" || apiSecret == exampleAPISecret {
		logging.Warn("API", "apiSecret is empty or the example value; authenticated API endpoints are disabled")
	}

	// Start SQL
	db = database.Start(config)

	db.RegisterEvents(config, []string{
		"profile_kicked",
		"profile_banned",
		"profile_unbanned",
	})
}

func Shutdown() {
	db.Close()
}

func RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/api/groups", HandleGroups)
	mux.HandleFunc("/api/stats", HandleStats)
	mux.HandleFunc("/api/ban", HandleBan)
	mux.HandleFunc("/api/unban", HandleUnban)
	mux.HandleFunc("/api/kick", HandleKick)
	mux.HandleFunc("/api/ipban", HandleIPBan)
	mux.HandleFunc("/api/ipunban", HandleIPUnban)
	mux.HandleFunc("/api/ipbans", HandleIPBans)
	mux.HandleFunc("/api/baninfo", HandleBanInfo)
	mux.HandleFunc("/api/profile/adopt", HandleAdoptProfile)
	mux.HandleFunc("/api/levels", HandleLevels)
	mux.HandleFunc("/api/sitemap.xml", HandleSitemap)
	mux.HandleFunc("/api/level/data", HandleLevelData)
	mux.HandleFunc("/api/reports", HandleReports)
	mux.HandleFunc("/api/level/remove", HandleLevelRemove)
	mux.HandleFunc("/api/level/act", HandleLevelAct)
	mux.HandleFunc("/api/songs", HandleSongs)
	mux.HandleFunc("/api/song/remove", HandleSongRemove)
}
