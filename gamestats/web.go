package gamestats

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

func HandleWebRequest(w http.ResponseWriter, r *http.Request) {
	logging.Info("GSTATS", aurora.Yellow(r.Method), aurora.Cyan(r.URL), "via", aurora.Cyan(r.Host), "from", aurora.BrightCyan(r.RemoteAddr))
	moduleName := "GSTATS:" + r.RemoteAddr

	u, err := url.Parse(r.URL.String())
	if err != nil {
		replyHTTPError(w, http.StatusBadRequest, "400 Bad Request")
		return
	}

	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		replyHTTPError(w, http.StatusBadRequest, "400 Bad Request")
		return
	}

	path := u.Path
	path = strings.TrimPrefix(path, "/")

	gameName := path
	subPath := ""
	slashIndex := strings.Index(gameName, "/")
	if slashIndex != -1 {
		gameName = gameName[:slashIndex]
		subPath = path[slashIndex:]
	}

	game := common.GetGameInfoByName(gameName)
	if game == nil {
		replyHTTPError(w, http.StatusNotFound, "404 Not Found")
		return
	}

	var response []byte
	exact := false

	hash := query.Get("hash")
	token := calculateToken(r.URL, r.Host)

	if hash == "" {
		// No hash, just return token
		response = []byte(token)
	} else {
		// Check hash supplied by client
		hasher := sha1.New()
		hasher.Write([]byte(game.GameStatsKey))
		hasher.Write([]byte(token))
		expectedHash := hex.EncodeToString(hasher.Sum(nil))

		if hash != expectedHash {
			logging.Warn(moduleName, "Invalid hash")
		}

		switch subPath {
		case "/web/client/get2.asp":
			response, exact = handleGet2(game, query)

		default:
			logging.Warn(moduleName, "Unhandled path:", aurora.Cyan(subPath))
		}

		// Padding to appease DWC, unless the reply already follows the real server's format
		if !exact {
			response = append(response, make([]byte, 13)...)
		}

		if game.GameStatsVersion > 1 {
			// SHA-1 hash GamestatsKey + base64(data) + GameStatsKey
			hashData := game.GameStatsKey + base64.URLEncoding.EncodeToString([]byte(response)) + game.GameStatsKey
			hasher := sha1.New()
			hasher.Write([]byte(hashData))
			// Append the hash sum as a hex string
			response = append(response, []byte(hex.EncodeToString(hasher.Sum(nil)))...)
		}
	}

	logging.Info(moduleName, "Request headers:", aurora.Cyan(r.Header), "proto", aurora.Cyan(r.Proto), "reply", aurora.Cyan(len(response)), "bytes, hash given:", aurora.Cyan(hash != ""))

	w.Header().Set("Content-type", "text/html")
	w.Header().Set("Server", "Microsoft-IIS/6.0")
	w.Header().Add("Server", "GSTPRDSTATSWEB2")
	w.Header().Set("X-Powered-By", "ASP.NET")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.WriteHeader(200)
	_, err = w.Write(response)
	if err != nil {
		logging.Error("GSTATS", "Error writing response:", err)
	}
}

func calculateToken(u *url.URL, host string) string {
	newURL := *u
	newURL.RawQuery = url.Values{
		"pid": {u.Query().Get("pid")},
	}.Encode()

	hasher := sha256.New()
	hasher.Write([]byte(host + newURL.String()))
	hasher.Write([]byte(webSalt))
	return base64.URLEncoding.EncodeToString(hasher.Sum(nil))[:32]
}

// decodeWebData unscrambles the base64url "data" of get2/put2: a 4-byte checksum, then bytes XORed with an LCG
// stream seeded from the checksum. It returns nil if the game has no constants or the checksum does not match.
func decodeWebData(game *common.GameInfo, b64 string) []byte {
	c := game.GameStatsConstants
	if len(c) != 32 {
		return nil
	}
	var k [4]uint64
	for i := range k {
		v, err := strconv.ParseUint(c[i*8:i*8+8], 16, 32)
		if err != nil {
			return nil
		}
		k[i] = v
	}
	data, err := base64.URLEncoding.DecodeString(b64)
	if err != nil || len(data) < 4 {
		return nil
	}

	seed := uint64(binary.BigEndian.Uint32(data)^uint32(k[3])) & 0xFFFF
	seed |= seed << 16
	sum := uint64(0)
	for i := 4; i < len(data); i++ {
		seed = (seed*k[0] + k[1]) % k[2]
		data[i] ^= byte(seed >> 16)
		sum += uint64(data[i])
	}
	if uint32(sum)^uint32(k[3]) != binary.BigEndian.Uint32(data) {
		return nil
	}
	return data
}

// get2 request: checksum, pid, length, region, category, mode, mode data size, mode data.
// shortcut: no rankings are stored yet, so every get2 answers with zero rows.
func handleGet2(game *common.GameInfo, query url.Values) (reply []byte, exact bool) {
	mode, pid := uint32(1), uint32(0)
	if data := decodeWebData(game, query.Get("data")); len(data) >= 28 {
		pid = binary.LittleEndian.Uint32(data[4:])
		mode = binary.LittleEndian.Uint32(data[20:])
		exact = true
	}

	// Modes 2 to 5 ("nearby", "friends", ...) always lead with the player's own row, a blank one when
	// they have no score: order 1, pid, score 0, region 0xFFFFFFFF, updated 0, no data.
	rows := uint32(0)
	var own []byte
	if exact && mode >= 2 && mode <= 5 {
		rows = 1
		for _, v := range []uint32{1, pid, 0, 0xFFFFFFFF, 0, 0} {
			own = binary.LittleEndian.AppendUint32(own, v)
		}
	}

	data := binary.LittleEndian.AppendUint32([]byte{}, mode)
	data = binary.LittleEndian.AppendUint32(data, rows) // row count
	data = binary.LittleEndian.AppendUint32(data, 0)    // total rows, not counting the player's own
	return append(data, own...), exact
}

func replyHTTPError(w http.ResponseWriter, errorCode int, errorString string) {
	response := "<html>\n" +
		"<head><title>" + errorString + "</title></head>\n" +
		"<body>\n" +
		"<center><h1>" + errorString + "</h1></center>\n" +
		"<hr><center>" + serverName + "</center>\n" +
		"</body>\n" +
		"</html>\n"

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Connection", "close")
	w.WriteHeader(errorCode)
	_, err := w.Write([]byte(response))
	if err != nil {
		logging.Error("GSTATS", "Error writing response:", err)
	}
}
