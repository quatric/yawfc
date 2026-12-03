package sake

import (
	"net/url"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

// Events for the Mario vs. Donkey Kong games, which a Discord webhook in config.xml can subscribe to:
// "mvdk_level_posted" when a level is shared and "mvdk_level_reported" when one is reported.
const (
	EventMvDKLevelPosted   = "mvdk_level_posted"
	EventMvDKLevelReported = "mvdk_level_reported"
)

// mvdkSiteURL is where the level site, and its /act/ page for the links in report messages, lives.
const mvdkSiteURL = "https://mvdk.yawfc.com"

var mvdkTitles = map[string]string{
	"mmvdkds":      "March of the Minis",
	"playgroundds": "Mini-Land Mayhem!",
	"mvsdk25ds":    "Minis March Again!",
}

// The stripe on the Discord message, one color per game, the same red, blue and yellow as the level site.
var mvdkColors = map[string]int{
	"mmvdkds":      0xD32F1E,
	"playgroundds": 0x2149A8,
	"mvsdk25ds":    0xF4C20D,
}

// reportMvDKRecord fires the events for a record a player just created. Level names are shown as the game sent them.
func reportMvDKRecord(gameInfo common.GameInfo, tableID string, recordID int32, fields map[string]database.SakeField) {
	title, ok := mvdkTitles[gameInfo.Name]
	if !ok {
		return
	}
	switch tableID {
	case "tblMapInfo":
		if v := fields["private"].Value; v == "1" || v == "true" {
			return
		}
		data := map[string]any{"game": title, "level": fields["map_name"].Value, "level id": recordID, "embed_color": mvdkColors[gameInfo.Name]}
		if a := fields["author_name"].Value; a != "" {
			data["author"] = a
		}
		logging.Event(EventMvDKLevelPosted, data)
	case "tblOffensiveMap":
		levelID, err := strconv.ParseInt(strings.TrimSpace(fields["offensiveid"].Value), 10, 32)
		if err != nil {
			return
		}
		name, author := db.SakeLevelInfo(gameInfo.GameID, int32(levelID))
		data := map[string]any{"game": title, "level id": levelID, "level": name, "embed_color": mvdkColors[gameInfo.Name]}
		if secret := common.GetConfig().APISecret; secret != "" {
			link := func(action string) string {
				q := url.Values{"a": {action}, "g": {gameInfo.Name}, "l": {strconv.FormatInt(levelID, 10)}, "n": {name},
					"t": {common.MvdkActionToken(secret, action, gameInfo.Name, int32(levelID))}}
				return mvdkSiteURL + "/act/#" + q.Encode()
			}
			data["remove the level"] = link("remove")
			data["dismiss the report"] = link("dismiss")
		}
		if author != "" {
			data["author"] = author
		}
		logging.Event(EventMvDKLevelReported, data)
	}
}
