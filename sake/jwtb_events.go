package sake

import (
	"net/url"
	"strconv"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
)

// EventJWTBSongPosted is sent when a player uploads a Jam with the Band song; a Discord webhook in config.xml can
// subscribe to it.
const EventJWTBSongPosted = "jwtb_song_posted"

// jwtbSiteURL is where the song site lives; its /act/ page takes the removal link in the Discord message.
const jwtbSiteURL = "https://jwtb.yawfc.com"

// reportJWTBSong fires the event for a song a player just uploaded. The song name and creator are decoded to plain text.
func reportJWTBSong(gameInfo common.GameInfo, tableID string, recordID int32, fields map[string]database.SakeField) {
	if !isBandBros(gameInfo.Name) || tableID != "bbdx_scores" {
		return
	}
	name := BandBrosDecode(fields["song_name"].Value)
	data := map[string]any{"game": "Jam with the Band", "song": name, "song id": recordID, "embed_color": 0xE8A317,
		"on the site": jwtbSiteURL + "/songs/" + strconv.Itoa(int(recordID)) + "/"}
	if c := BandBrosDecode(fields["creator_name"].Value); c != "" {
		data["creator"] = c
	}
	if secret := common.GetConfig().APISecret; secret != "" {
		q := url.Values{"a": {"remove"}, "g": {gameInfo.Name}, "l": {strconv.Itoa(int(recordID))}, "n": {name},
			"t": {common.MvdkActionToken(secret, "remove", gameInfo.Name, recordID)}}
		data["remove the song"] = jwtbSiteURL + "/act/#" + q.Encode()
	}
	logging.Event(EventJWTBSongPosted, data)
}
