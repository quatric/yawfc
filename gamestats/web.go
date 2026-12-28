package gamestats

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/database"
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

	if r.Method == http.MethodPost {
		// upload.asp sends pid, hash, data and region in a form body
		if body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)); err == nil {
			if form, err := url.ParseQuery(string(body)); err == nil {
				for k, v := range form {
					query[k] = v
				}
			}
		}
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
			replyHTTPError(w, http.StatusForbidden, "403 Forbidden")
			return
		}

		switch subPath {
		case "/web/client/get.asp", "/web/client/get2.asp", "/web/client/put.asp", "/web/client/put2.asp", "/web/client/calc.asp", "/web/client/calc2.asp":
			response, exact = handleRanking(game, subPath, query)
			if !exact {
				// No key constants for this game (or a bad request): an empty "top" answer.
				logging.Warn(moduleName, "Could not decode", aurora.Cyan(subPath), "request")
				response = packRankingRows(1, 0, nil)
			}

		case "/upload.asp", "/download.asp":
			// Raw blobs, no padding or hash (as GamestatsHTTP answers them)
			if !handleStorage(w, game, subPath, query) {
				replyHTTPError(w, http.StatusNotFound, "404 Not Found")
			}
			return

		default:
			if family := stubFamily(gameName, subPath); family != "" {
				logging.Warn(moduleName, "Not implemented:", aurora.Cyan(family), aurora.Cyan(subPath))
			} else {
				logging.Warn(moduleName, "Unhandled path:", aurora.Cyan(subPath))
			}
		}

		// Padding to appease DWC, unless the reply already follows the real server's format
		if !exact {
			response = append(response, make([]byte, 13)...)
		}

		if exact || game.GameStatsVersion > 1 {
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

// webRequest is a decoded get/put request. get.asp and put.asp lack the packet length field of get2/put2.
type webRequest struct {
	pid, region, category uint32
	mode                  uint32 // put: the score
	extra                 []byte // get: mode data, put: player data
}

func parseWebRequest(data []byte, withLength bool) (webRequest, bool) {
	off := 8
	if withLength {
		off = 12
	}
	if len(data) < off+16 {
		return webRequest{}, false
	}
	u := func(i int) uint32 { return binary.LittleEndian.Uint32(data[i:]) }
	r := webRequest{pid: u(4), region: u(off), category: u(off + 4), mode: u(off + 8)}
	size := int(u(off + 12))
	if size < 0 || off+16+size > len(data) {
		return webRequest{}, false
	}
	r.extra = data[off+16 : off+16+size]
	return r, true
}

// parseGetMode reads a get request's mode data: row filter, row limit, age limit in minutes, and up to 64 friend pids.
func parseGetMode(m []byte) (q database.RankingQuery) {
	u := func(i int) uint32 { return binary.LittleEndian.Uint32(m[i:]) }
	q.Limit = 10
	if len(m) >= 4 {
		q.Ascending = u(0) == 0
	}
	if len(m) >= 8 {
		q.Limit = u(4)
	}
	if len(m) >= 12 {
		q.UpdatedMinutes = u(8)
	}
	if len(m) >= 268 {
		for i := 0; i < 64; i++ {
			if f := u(12 + i*4); f != 0 {
				q.Friends = append(q.Friends, f)
			}
		}
	}
	return
}

func packRankingRows(mode, total uint32, rows []database.RankingRow) []byte {
	out := binary.LittleEndian.AppendUint32(nil, mode)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(rows)))
	out = binary.LittleEndian.AppendUint32(out, total)
	for _, r := range rows {
		pad := (4 - len(r.Data)%4) % 4
		for _, v := range []uint32{r.Order, r.Pid, r.Score, r.Region, r.Updated, uint32(len(r.Data) + pad)} {
			out = binary.LittleEndian.AppendUint32(out, v)
		}
		out = append(out, r.Data...)
		out = append(out, make([]byte, pad)...)
	}
	return out
}

// handleRanking serves get/put requests of the web ranking. It returns false if the request cannot be decoded.
func handleRanking(game *common.GameInfo, subPath string, query url.Values) ([]byte, bool) {
	data := decodeWebData(game, query.Get("data"))
	if data == nil {
		return nil, false
	}
	switch subPath {
	case "/web/client/put.asp", "/web/client/put2.asp":
		req, ok := parseWebRequest(data, subPath == "/web/client/put2.asp")
		if !ok {
			return nil, false
		}
		if err := db.PutRanking(game.Name, req.pid, req.region, req.category, req.mode, req.extra); err != nil {
			logging.Error("GSTATS", "Failed to store ranking:", err)
			return nil, false
		}
		return []byte("done"), true

	case "/web/client/calc.asp", "/web/client/calc2.asp":
		// Advance Wars: Days of Ruin (calc) and its Japanese version, Famicom Wars DS (calc2). Only a trace for now:
		// after the checksum come 4 words (calc) or 12 bytes (calc2), and "done" is the reply of a put (the library only
		// rejects replies starting with "error:").
		logging.Info("GSTATS", subPath, game.Name, "words", wordsOf(data[4:]))
		return []byte("done"), true

	case "/web/client/get.asp", "/web/client/get2.asp":
		req, ok := parseWebRequest(data, subPath == "/web/client/get2.asp")
		if !ok {
			return nil, false
		}
		// Personal Trainer: Cooking's "Wi-Fi popular dish ranking" is three lists the original server computed (cooking.go).
		if game.Name == "sekainodokods" && req.category == cookingDishRankingCategory {
			rows, err := cookingRankingRows(req.region)
			if err != nil {
				logging.Error("GSTATS", "Failed to compute the dish ranking:", err)
				return nil, false
			}
			return packRankingRows(req.mode, uint32(len(rows)), rows), true
		}
		q := parseGetMode(req.extra)
		q.Pid, q.Region, q.Category, q.Mode = req.pid, req.region, req.category, req.mode
		total, rows, err := db.GetRanking(game.Name, q)
		if err != nil {
			logging.Error("GSTATS", "Failed to read ranking:", err)
			return nil, false
		}
		if game.Name == "mdamiiwalkds" && q.Mode == 1 && (q.Category == walkingTotalsCategory || q.Category == walkingArrivalsCategory) {
			if rows, err = walkingRows(game.Name, q.Region, q.Category); err != nil {
				logging.Error("GSTATS", "Failed to compute the walking journey:", err)
				return nil, false
			}
			total = uint32(len(rows))
		}
		return packRankingRows(req.mode, total, rows), true
	}
	return nil, false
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

// wordsOf lists the little-endian 32-bit words of b.
func wordsOf(b []byte) []uint32 {
	var w []uint32
	for ; len(b) >= 4; b = b[4:] {
		w = append(w, binary.LittleEndian.Uint32(b))
	}
	return w
}

// handleStorage serves upload.asp (store the player's blob) and download.asp (another player's blob, picked at
// random). Returns false when there is nothing to send.
func handleStorage(w http.ResponseWriter, game *common.GameInfo, subPath string, query url.Values) bool {
	pid, err1 := strconv.ParseUint(query.Get("pid"), 10, 32)
	region, err2 := strconv.ParseUint(query.Get("region"), 10, 32)
	if err1 != nil || err2 != nil {
		return false
	}
	var reply []byte
	if subPath == "/upload.asp" {
		if err := db.PutStorage(game.Name, uint32(pid), uint32(region), []byte(query.Get("data"))); err != nil {
			logging.Error("GSTATS", "Failed to store upload:", err)
			return false
		}
	} else {
		data, err := db.RandomStorage(game.Name, uint32(pid), uint32(region))
		if err != nil {
			logging.Error("GSTATS", "Failed to read storage:", err)
		}
		if data == nil {
			return false
		}
		reply = data
	}
	w.Header().Set("Content-type", "text/html")
	w.Header().Set("Server", "Microsoft-IIS/6.0")
	w.Header().Add("Server", "GSTPRDSTATSWEB2")
	w.Header().Set("X-Powered-By", "ASP.NET")
	w.Header().Set("Content-Length", strconv.Itoa(len(reply)))
	w.WriteHeader(200)
	_, _ = w.Write(reply)
	return true
}
