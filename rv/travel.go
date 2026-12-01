package rv

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/logging"
)

// Raving Rabbids: Travel in Time (SR4E41). It asks onlineconfigservice.ubi.com for "SandboxUrlWII", logs in to
// that Rendez-Vous server as "DummyNintendo@quazal.com" with LoginEx, passing its NAS svcloc token as the
// NintendoToken custom data, and derives its Kerberos key from its DWC user id printed with %llu. Its PRUDP access
// key is the NetZ guest password.
const (
	TravelAuthPort   = 21170
	TravelSecurePort = 21171
	TravelAccessKey  = NetZGuestPassword
)

var onlineConfigURL string

type onlineConfigEntry struct {
	Name   string
	Values []string
}

// HandleOnlineConfig serves GET /OnlineConfigService.svc/GetOnlineConfig[Nintendo]?onlineConfigID=..&target=client.
func HandleOnlineConfig(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "/OnlineConfigService.svc/GetOnlineConfig") || onlineConfigURL == "" {
		http.NotFound(w, r)
		return
	}
	logging.Info("RV", "Online config for", r.URL.Query().Get("onlineConfigID"), "from", r.RemoteAddr)
	w.Header().Set("Content-Type", "application/json")
	// The game finds values by searching for `"Name":"` and `","Values":[`, so keep encoding/json's compact form.
	_ = json.NewEncoder(w).Encode([]onlineConfigEntry{{Name: "SandboxUrlWII", Values: []string{onlineConfigURL}}})
}

// TravelServiceToken is the NAS svcloc token for Travel in Time; the game hands it back in LoginEx.
func TravelServiceToken(userID uint64, gamecd []byte) string {
	t := common.NASAuthToken{UserID: userID}
	copy(t.GameCode[:], gamecd)
	return t.Marshal()
}

// nintendoLogin reads LoginEx's AnyDataHolder (class name, two lengths, then NintendoToken.m_strToken).
func nintendoLogin(user string, custom *R) (string, string, bool) {
	class := custom.Str()
	custom.U32()
	custom.U32()
	token := custom.Str()
	var t common.NASAuthToken
	if custom.Err != nil || class != "NintendoToken" || t.Unmarshal(token) != nil {
		return "", "", false
	}
	id := strconv.FormatUint(t.UserID, 10)
	return "wii:" + id, id, true
}
