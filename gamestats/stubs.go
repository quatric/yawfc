package gamestats

import "strings"

// Routes that games are known to call and that have no real handling here. They are answered like any other path
// (the placeholder reply), only logged by family, so that real traffic shows which ones are worth implementing.
// Mystery Dungeon's WiiWare requests and a configured Generation IV relay are served before they get this far.
var stubFamilies = map[string][]string{
	"Pokemon Generation IV": {
		"/battletower/download.asp", "/battletower/info.asp", "/battletower/roomnum.asp", "/battletower/upload.asp",
		"/common/setProfile.asp",
		"/worldexchange/delete.asp", "/worldexchange/exchange.asp", "/worldexchange/exchange_finish.asp",
		"/worldexchange/get.asp", "/worldexchange/info.asp", "/worldexchange/post.asp",
		"/worldexchange/post_finish.asp", "/worldexchange/result.asp", "/worldexchange/return.asp",
		"/worldexchange/search.asp",
		"/web/enc/lobby/checkProfile.asp", "/web/enc/lobby/getQuestionnaire.asp", "/web/enc/lobby/getSchedule.asp",
		"/web/enc/lobby/getVIP.asp", "/web/enc/lobby/submitQuestionnaire.asp",
	},
	"Pokemon Generation V": {
		"/web/battletower/download.asp", "/web/battletower/info.asp", "/web/battletower/roomnum.asp",
		"/web/battletower/upload.asp", "/web/common/setProfile.asp",
		"/web/worldexchange/delete.asp", "/web/worldexchange/exchange.asp", "/web/worldexchange/exchange_finish.asp",
		"/web/worldexchange/get.asp", "/web/worldexchange/info.asp", "/web/worldexchange/post.asp",
		"/web/worldexchange/post_finish.asp", "/web/worldexchange/result.asp", "/web/worldexchange/return.asp",
		"/web/worldexchange/search.asp",
	},
	// The admin routes are developer tools left in some builds. They must never do anything here.
	"Mystery Dungeon": {
		"/web/common/adminGetServerState.asp", "/web/common/adminInitAll.asp",
		"/web/common/adminMailAddrExpireDelete.asp", "/web/common/adminSetServerState.asp",
		"/web/common/adminUpdate.asp", "/web/common/setProfile.asp",
		"/web/rescue/rescueAdminExpireDelete.asp", "/web/rescue/rescueAdminInit.asp",
		"/web/rescue/rescueAdminSetRescueNo.asp", "/web/rescue/rescueCheck.asp", "/web/rescue/rescueComplete.asp",
		"/web/rescue/rescueEntry.asp", "/web/rescue/rescueExist.asp", "/web/rescue/rescueList.asp",
		"/web/rescue/rescueReceive.asp", "/web/rescue/rescueRegist.asp", "/web/rescue/rescueThanks.asp",
		"/web/team/teamAdminExpireDelete.asp", "/web/team/teamAdminInit.asp", "/web/team/teamAdminSetTeamNo.asp",
		"/web/team/teamEntry.asp", "/web/team/teamExist.asp", "/web/team/teamList.asp", "/web/team/teamRegist.asp",
	},
	"Super Smash Bros. Brawl": {
		"/web/custom/client/check.asp", "/web/custom/client/download.asp", "/web/custom/client/upload.asp",
		"/web/custom/client/wincount.asp", "/web/custom/test.asp",
	},
	"Pokemon Battle Revolution": {"/web/pbrcheck/check.asp"},
	"Tetris DS":                 {"/store.asp"},
}

// stubFamily names the family of a known route without real handling, or returns "" for an unknown path. Both Mystery
// Dungeon and Generation V have /web/common/setProfile.asp, so the game name decides there.
func stubFamily(gameName, subPath string) string {
	if subPath == "/web/common/setProfile.asp" {
		if strings.HasPrefix(gameName, "pokedung") || strings.HasPrefix(gameName, "pokedng") {
			return "Mystery Dungeon"
		}
		return "Pokemon Generation V"
	}
	for family, routes := range stubFamilies {
		for _, route := range routes {
			if route == subPath {
				return family
			}
		}
	}
	return ""
}
