package main

// A port of handlers/httphandler.py (MODE_WII).

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"html"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

const (
	salt        = "zjzrhOVXZKLHNspYpGoR"
	checkMask   = 0x20556356
	baseGame    = "pokedngnwii"
	requestSize = 1000
	appTitle    = "RE:Wii"
	rewireLink  = "static/rewire_wii.html"
	formType    = "application/x-www-form-urlencoded"
)

var langToID = map[string]int64{"japanese": 0, "english": 1, "french": 2, "german": 3, "italian": 4, "spanish": 5}

var captureDir = "capture" // "" disables request/response captures

type tempChange struct {
	email    string
	scode    int64
	attempts int
}

var (
	tempMu         sync.Mutex
	tempChangeByID = map[int64]*tempChange{}
)

func conndigest(data []byte, out bool) string {
	h := sha1.New()
	h.Write([]byte(salt))
	h.Write(data)
	if out {
		h.Write([]byte(salt))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func staticFile(name string) []byte { return must(staticFS.ReadFile(name)) }

func writeBody(w http.ResponseWriter, ctype string, body []byte) {
	if ctype != "" {
		w.Header().Set("Content-Type", ctype)
	} else {
		w.Header()["Content-Type"] = nil // no sniffed type, like the original
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(200)
	_, _ = w.Write(body)
}

func serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Server", "LFL/0.1")
	defer func() {
		if e := recover(); e != nil {
			msg := fmt.Sprint(e)
			if a, ok := e.(abortError); ok {
				msg = a.msg
			}
			reportError(r, msg)
			panic(http.ErrAbortHandler)
		}
	}()
	switch r.Method {
	case "GET":
		doGET(w, r)
	case "POST":
		doPOST(w, r)
	default:
		w.WriteHeader(http.StatusNotImplemented)
	}
}

func requestPath(r *http.Request) (string, string) {
	p, q, _ := strings.Cut(r.RequestURI, "?")
	if i := strings.Index(p, "://"); i >= 0 { // absolute-form request target
		p = p[i+3:]
		if j := strings.IndexByte(p, '/'); j >= 0 {
			p = p[j:]
		} else {
			p = ""
		}
	}
	if i := strings.IndexByte(q, '#'); i >= 0 {
		q = q[:i]
	}
	return p, q
}

func doGET(w http.ResponseWriter, r *http.Request) {
	path, rawq := requestPath(r)
	switch path {
	case "/":
		var buf []byte
		if r.Host == "conntest.nintendowifi.net" {
			buf = bytes.ReplaceAll(staticFile("static/index.html"), []byte("{APP_TITLE}"), []byte(appTitle))
		} else {
			buf = renderIndexPage()
		}
		writeBody(w, "text/html", buf)
		return
	case "/internal/gpprofile":
		serveGPProfile(w, r, rawq)
		return
	case "/favicon.ico":
		writeBody(w, "image/x-icon", staticFile("static/favicon.ico"))
		return
	case "/rewire":
		writeBody(w, "text/html", bytes.ReplaceAll(rewirePage("black", "white", ""), []byte("{APP_TITLE}"), []byte(appTitle)))
		return
	case "/friend":
		writeBody(w, "text/html", bytes.ReplaceAll(staticFile("static/friend.html"), []byte("{APP_TITLE}"), []byte(appTitle)))
		return
	}

	sid := strings.Index(path[min(1, len(path)):], "/")
	if sid >= 0 {
		sid++
	}
	if sid == -1 || !strings.HasPrefix(path[sid:], "/web") {
		statusOnly(w, 404)
		return
	}
	hackname := path[1:sid]
	c := Conn{hackname, hackname != baseGame}
	newPath := path[sid+4:]
	query := parseQS(rawq)
	pid := must(pyInt(qget(query, "pid")))
	prf := c.First(Profile, KV{"pid", pid})
	if prf == nil {
		log.Print("PID Not Found")
		statusOnly(w, 401)
		return
	}
	if _, ok := query["hash"]; !ok {
		prf["currenthash"] = randToken(32)
		c.Update(Profile, []Rec{prf})
		writeBody(w, "", []byte(prf.S("currenthash")))
		return
	}
	if prf["currenthash"] == nil || conndigest([]byte(asciiDecode([]byte(prf.S("currenthash")))), false) != query["hash"][0] {
		log.Print("Hash Failed")
		statusOnly(w, 401)
		return
	}
	prf["currenthash"] = nil
	data := must(pyB64Decode(strings.NewReplacer("-", "+", "_", "/").Replace(qget(query, "data"))))
	var nc uint64
	for _, b := range sl(data, 4, len(data)) {
		nc += uint64(b)
	}
	if beU(sl(data, 0, 4)) != nc^checkMask {
		log.Print("Checksum Failed")
		statusOnly(w, 401)
		return
	}
	if uint64(pid) != leU(sl(data, 4, 8)) {
		log.Print("PID Failed")
		statusOnly(w, 401)
		return
	}
	if int64(len(data))-12 != int64(leU(sl(data, 8, 12))) {
		log.Print("Length Failed")
		statusOnly(w, 401)
		return
	}
	data = sl(data, 12, len(data))
	if beU(sl(data, 0, 4)) != uint64(pid) {
		log.Print("PID2 Failed")
		statusOnly(w, 401)
		return
	}
	sel := beU(sl(data, 4, 12))
	data = sl(data, 12, len(data))
	log.Printf("SELECT: %016X", sel)
	capture(newPath, "in", data)

	var langTarget *int64
	if truthy(prf["unified"]) {
		l := prf.I("lang")
		langTarget = &l
	}
	var buf []byte
	status := int64(0)
	u32 := func(n byte) []byte { return []byte{0, 0, 0, n} }
	switch newPath {
	case "/team/teamExist.asp", "/team/teamEntry.asp":
		if td := c.First(TeamData, KV{"tid", toInt64(sel)}); td != nil {
			buf = append(u32(1), sl(teamGetData(td, langTarget), 8, 1<<30)...)
		} else {
			buf = u32(0)
		}
	case "/team/teamList.asp":
		q := Query{Ordering: []string{"udate DESC"}, Limit: lim(toInt64(beU(sl(data, 0, 8))))}
		if beU(sl(data, 8, 12)) == 0 {
			q.Include = []KV{{"pid", friendIDs(c, prf.I("pid"))}}
		} else {
			q.Conds = []KV{{"private", int64(0)}}
			if sel&0x800000000 != 0 {
				q.Conds = append(q.Conds, KV{"rank", int64(sel & 0xFFFFFFFF)})
			}
		}
		tlist := c.Get(TeamData, q)
		buf = putBE(int64(len(tlist)), 8, false)
		for _, td := range tlist {
			buf = append(buf, teamGetData(td, langTarget)...)
		}
	case "/team/teamRegist.asp":
		c.Delete(TeamData, KV{"pid", prf["pid"]})
		td := TeamData.New()
		td["pid"] = prf["pid"]
		td["tid"] = prf.I("pid") * 111
		td["team"] = prf["team"]
		td["rank"] = int64(sel >> 32)
		td["lang"] = prf["lang"]
		td["pkmn"] = append([]byte{}, data...)
		td["private"] = int64(sel & 0xFFFFFFFF)
		buf = putBE(td.I("tid"), 8, false)
		c.Insert(Ins{TeamData, td})
	case "/rescue/rescueExist.asp", "/rescue/rescueEntry.asp":
		if rq := c.First(RescueRequest, KV{"rid", toInt64(sel)}, KV{"completed", int64(0)}); rq != nil {
			if newPath == "/rescue/rescueEntry.asp" {
				c.Increment(RescueRequest, []Rec{rq}, "requested")
				buf = append(u32(1), sl(rescueGetData(rq, langTarget, 0), 8, 1<<30)...)
			} else {
				buf = append(u32(1), sl(rescueGetData(rq, langTarget, 1), 8, 1<<30)...)
			}
		} else {
			buf = u32(0)
		}
	case "/rescue/rescueList.asp":
		method := beU(sl(data, 16, 20))
		q := Query{Ordering: []string{"udate DESC"}, Limit: lim(toInt64(beU(sl(data, 8, 16))))}
		if method == 2 {
			q.Ordering = []string{"requested ASC"}
		}
		if method == 0 {
			q.Include = []KV{{"pid", friendIDs(c, prf.I("pid"))}}
		} else {
			q.Conds = []KV{{"completed", int64(0)}, {"private", int64(0)}}
		}
		rlist := c.Get(RescueRequest, q)
		buf = putBE(int64(len(rlist)), 8, false)
		for _, rq := range rlist {
			buf = append(buf, sl(rescueGetData(rq, langTarget, 0), 0, requestSize)...)
		}
	case "/rescue/rescueRegist.asp":
		rq := RescueRequest.New()
		rq["code"] = int64(sel) // two's complement, as select - 2**64 when the top bit is set
		rq["pid"] = prf["pid"]
		seed := make([]byte, 0, 256)
		seed = append(seed, putBE(pid, 4, false)...)
		for range 252 {
			seed = append(seed, byte(randrange(256)))
		}
		sum := md5.Sum(seed)
		rid := new(big.Int).Mod(new(big.Int).SetBytes(sum[:]), big.NewInt(999999999999)).Int64() + 1
		rq["rid"], rq["uid"] = rid, rid
		rq["dungeon"] = int64(beU(sl(data, 16, 20)))
		rq["floor"] = int64(beU(sl(data, 20, 24)))
		rq["seed"] = int64(beU(sl(data, 24, 28)))
		rq["private"] = int64(beU(sl(data, 28, 32)))
		rq["team"], rq["game"], rq["lang"] = prf["team"], prf["game"], prf["lang"]
		rq["title"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 32, 68), true), "\x00", ""), prf.I("lang"))
		rq["message"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 68, 140), true), "\x00", ""), prf.I("lang"))
		buf = putBE(rid, 8, false)
		c.Insert(Ins{RescueRequest, rq})
		go notify(func() { sendRescueNotifications(c, prf, rq) })
	case "/rescue/rescueComplete.asp":
		rq := c.First(RescueRequest, KV{"rid", toInt64(sel)})
		if rq == nil {
			status = 1
			break
		}
		rq["completed"] = int64(1)
		if c.Update(RescueRequest, []Rec{rq}, KV{"completed", int64(0)}) == 0 {
			buf = u32(0)
			break
		}
		aok := RescueAOK.New()
		aok["rid"] = toInt64(sel)
		aok["code"] = rq["code"]
		aok["uresp"] = beS(sl(data, 0, 8))
		aok["item"] = append([]byte{}, sl(data, 24, 28)...)
		aok["pkmn"] = append([]byte{}, sl(data, 28, 92)...)
		aok["team"], aok["game"], aok["lang"], aok["rescuerpid"] = prf["team"], prf["game"], prf["lang"], prf["pid"]
		aok["title"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 92, 128), true), "\x00", ""), prf.I("lang"))
		aok["message"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 128, 200), true), "\x00", ""), prf.I("lang"))
		c.Insert(Ins{RescueAOK, aok})
		buf = u32(1)
		go notify(func() { sendAOKNotifications(c, prf, rq, aok) })
	case "/rescue/rescueCheck.asp":
		if aok := c.First(RescueAOK, KV{"rid", toInt64(sel)}); aok != nil {
			buf = append(u32(0x64), sl(aokGetData(aok, langTarget), 8, 1<<30)...)
		} else {
			buf = u32(0)
		}
	case "/rescue/rescueThanks.asp":
		aok := c.First(RescueAOK, KV{"rid", toInt64(sel)})
		if aok == nil {
			buf = u32(1)
			break
		}
		thk := RescueThanks.New()
		thk["rid"] = toInt64(sel)
		thk["item"] = append([]byte{}, sl(data, 0, 4)...)
		thk["title"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 4, 40), true), "\x00", ""), prf.I("lang"))
		thk["message"] = translate(strings.ReplaceAll(utf16Decode(sl(data, 40, 112), true), "\x00", ""), prf.I("lang"))
		c.Insert(Ins{RescueThanks, thk})
		buf = u32(0)
		go notify(func() { sendThankYouNotifications(c, prf, aok, thk) })
	case "/rescue/rescueReceive.asp":
		thk := c.First(RescueThanks, KV{"rid", toInt64(sel)})
		if thk == nil {
			buf = u32(0)
			break
		}
		thk["claimed"] = int64(1)
		if c.Update(RescueThanks, []Rec{thk}, KV{"claimed", int64(0)}) != 0 {
			buf = append(u32(1), sl(thanksGetData(thk), 8, 1<<30)...)
		} else {
			buf = u32(0)
		}
	case "/common/setProfile.asp":
		buf, status = setProfile(prf, pid, sel, data)
	default:
		c.Update(Profile, []Rec{prf})
		statusOnly(w, 204)
		return
	}
	buf = append(putBE(status, 4, false), buf...)
	buf = append(buf, conndigest([]byte(strings.NewReplacer("+", "-", "/", "_").Replace(base64.StdEncoding.EncodeToString(buf))), true)...)
	capture(newPath, "out", buf)
	c.Update(Profile, []Rec{prf})
	writeBody(w, "", buf)
}

func setProfile(prf Rec, pid int64, sel uint64, data []byte) ([]byte, int64) {
	tempMu.Lock()
	defer tempMu.Unlock()
	prf["lang"] = int64(sel & 0xFFFFFFFF)
	pflag := beU(sl(data, 0x38, 0x3C))
	prf["flags"] = int64(pflag & 0xE0000)
	prf["team"] = strings.ReplaceAll(utf16Decode(sl(data, 0x3C, 0x50), false), "\x00", "")
	ccode := int64(beU(sl(data, 0x50, 0x52)))
	email := strings.ReplaceAll(asciiDecode(sl(data, 0, 0x38)), "\x00", "")
	scode := int64(beU(sl(data, 0x52, 0x54)))
	zero, one := []byte{0, 0, 0, 0}, []byte{0, 0, 0, 1}
	tc := tempChangeByID[pid]
	switch {
	case scode == 0xFFFF:
		scode = int64(randrange(9999)) + 1
		fullCode := fmt.Sprintf("%03d-%04d", ccode, scode)
		log.Print("Code: " + fullCode)
		if sendSignupCode(email, fullCode) {
			tempChangeByID[pid] = &tempChange{email, scode, 0}
			return one, 0 // code sent
		}
		return zero, 0
	case scode == 0:
		prf["email"], prf["ccode"], prf["scode"] = "", int64(0), int64(0)
		delete(tempChangeByID, pid)
		return one, 0
	case tc != nil || pflag&1 != 0:
		if pflag&1 == 0 && (tc.email != email || tc.scode != scode) {
			tc.attempts++
			status := int64(0)
			if tc.attempts >= 3 {
				status = 1
				delete(tempChangeByID, pid)
			}
			return one, status
		}
		prf["email"], prf["ccode"], prf["scode"] = email, ccode, scode
		if pflag&1 == 0 {
			delete(tempChangeByID, pid)
		}
		return zero, 0
	}
	return one, 0
}

func friendIDs(c Conn, pid int64) []int64 {
	ids := []int64{pid}
	for _, b := range c.Get(BuddyList, Query{Conds: []KV{{"pid", pid}}, Mutual: [][2]string{{"pid", "buddy"}}}) {
		ids = append(ids, b.I("buddy"))
	}
	return ids
}

func capture(newPath, dir string, data []byte) {
	if captureDir == "" {
		return
	}
	name := strings.NewReplacer("/", "_", ".", "_").Replace(newPath) + "_" + now().UTC().Format("20060102150405") + "_" + dir + ".bin"
	if err := os.WriteFile(captureDir+"/"+name, data, 0o644); err != nil {
		abort(err.Error())
	}
}

func qget(q map[string][]string, k string) string {
	v, ok := q[k]
	if !ok {
		abort("KeyError: " + k)
	}
	return v[0]
}

// parseForm is CustomHandler.parse_form: DWC base64 fields; words stay bytes, devname and
// ingamesn are UTF-16BE, everything else ASCII.
const maxBodySize = 1 << 20

func parseForm(r *http.Request) map[string][]byte {
	n := must(pyInt(r.Header.Get("Content-Length")))
	if n < 0 || n > maxBodySize {
		panic(fmt.Errorf("request body too large: %d", n))
	}
	body := must(io.ReadAll(io.LimitReader(r.Body, n)))
	out := map[string][]byte{}
	for k, v := range parseQS(asciiDecode(body)) {
		s := must(pyB64Decode(strings.NewReplacer("-", "+", "_", "/", "*", "=").Replace(v[0])))
		switch k {
		case "words":
		case "devname", "ingamesn":
			s = []byte(utf16Decode(s, true))
		default:
			s = []byte(asciiDecode(s))
		}
		out[k] = s
	}
	return out
}

type formKV struct{ k, v string }

func sendForm(w http.ResponseWriter, kv ...formKV) {
	var parts []string
	for _, p := range kv {
		parts = append(parts, p.k+"="+dwcB64([]byte(p.v)))
	}
	writeBody(w, formType, []byte(strings.Join(parts, "&")))
}

func fget(data map[string][]byte, k string) string {
	v, ok := data[k]
	if !ok {
		abort("KeyError: " + k)
	}
	return string(v)
}

func fgetDefault(data map[string][]byte, k, def string) string {
	if v, ok := data[k]; ok {
		return string(v)
	}
	return def
}

func doPOST(w http.ResponseWriter, r *http.Request) {
	path, _ := requestPath(r)
	ctype := r.Header.Get("Content-Type")
	switch {
	case path == "/pr":
		if ctype != formType {
			statusOnly(w, 404)
			return
		}
		data := parseForm(r)
		words := decodeCodec(fget(data, "wenc"), []byte(fget(data, "words")))
		sendForm(w, formKV{"returncd", "000"}, formKV{"prwords", strings.Repeat("0", strings.Count(words, "\t")+1)})
	case path == "/ac":
		if ctype != formType {
			statusOnly(w, 404)
			return
		}
		data := parseForm(r)
		switch action := fget(data, "action"); {
		case action == "acctcreate" || action == "login":
			nasLogin(w, data, action)
		case strings.ToLower(action) == "svcloc":
			sendForm(w, formKV{"returncd", "007"}, formKV{"svchost", "pokedngnwii.pokewii.net"},
				formKV{"statusdata", "Y"}, formKV{"servicetoken", "MyTokenWondermail"})
		default:
			statusOnly(w, 404)
		}
	case path == "/download":
		if ctype != formType {
			statusOnly(w, 404)
			return
		}
		download(w, parseForm(r))
	case path == "/rewire":
		writeBody(w, "text/html", rewirePost(r, ctype))
	default:
		statusOnly(w, 404)
	}
}

func nasLogin(w http.ResponseWriter, data map[string][]byte, action string) {
	c := Conn{}
	gbsr := ""
	if action != "acctcreate" {
		gbsr = fget(data, "gsbrcd")
	}
	randomID := itoa(int64(randrange(0x80000000000))) // evaluated even when userid is sent
	userid := must(pyInt(fgetDefault(data, "userid", randomID)))
	gamecd := fget(data, "gamecd")
	var gprofile, profile Rec
	if gp := c.First(GlobalProfile, KV{"gbsr", gbsr}, KV{"userid", userid}); gp != nil {
		if gbsr == "" && c.First(GlobalProfile, KV{"userid", userid}) != nil {
			abort(fmt.Sprintf("userid '%d' already exists!", userid))
		}
		gprofile = gp
		profile = c.First(Profile, KV{"pid", gprofile["profileid"]})
		if profile == nil {
			abort("IndexError: list index out of range")
		}
	} else {
		if c.First(GlobalProfile, KV{"gbsr", ""}, KV{"userid", userid}) != nil {
			c.Delete(GlobalProfile, KV{"gbsr", ""}, KV{"userid", userid})
		}
		seed := itoa(userid)
		if v, ok := data["userid"]; ok {
			seed = gbsr + string(v)
		}
		sum := md5.Sum([]byte(asciiDecode([]byte(seed))))
		uid := int64(beU(sum[12:16]) & 0x7FFFFFFF)
		for c.First(ProfileChange, KV{"pid", uid}) != nil || c.First(Profile, KV{"pid", uid}) != nil {
			uid = (uid + 1) & 0x7FFFFFFF
		}
		gprofile = GlobalProfile.New()
		gprofile["gbsr"], gprofile["game"], gprofile["userid"] = gbsr, gamecd, userid
		gprofile["uniquenick"], gprofile["profileid"] = gbsr, uid
		profile = Profile.New()
		profile["pid"] = uid
		c.Insert(Ins{GlobalProfile, gprofile}, Ins{Profile, profile})
	}
	devname, team := fgetDefault(data, "devname", "-"), fgetDefault(data, "ingamesn", "-")
	if profile["devname"] != any(devname) || profile["team"] != any(team) {
		profile["devname"], profile["team"] = devname, team
		if pf := c.First(ProfileChange, KV{"devname", devname}, KV{"team", team}); pf != nil {
			c.Delete(ProfileChange, KV{"pid", pf["pid"]})
			c.Delete(Profile, KV{"pid", profile["pid"]})
			if gsbr, ok := gprofile["gbsr"].(string); ok && gsbr != "" {
				c.Delete(GlobalProfile, KV{"gbsr", gsbr}, KV{"userid", gprofile["userid"]})
			} else {
				c.Delete(GlobalProfile, KV{"profileid", gprofile["profileid"]})
			}
			gprofile["profileid"], profile["pid"] = pf["pid"], pf["pid"]
			c.Insert(Ins{GlobalProfile, gprofile}, Ins{Profile, profile})
		}
	}
	switch gamecd {
	case "C2SE", "C2SP", "C2SJ":
		profile["game"] = int64(gameSky)
	case "YFYE", "YFYP", "YFYJ":
		profile["game"] = int64(gameDarkness)
	case "YFTE", "YFTP", "YFTJ":
		profile["game"] = int64(gameTime)
	case "WPAE", "WPAP", "WPAJ":
		profile["game"] = int64(gameArashi)
	case "WPFE", "WPFP", "WPFJ":
		profile["game"] = int64(gameHonoo)
	case "WPHE", "WPHP", "WPHJ":
		profile["game"] = int64(gameHikari)
	default:
		profile["game"] = int64(0)
	}
	gprofile["token"] = gbsr + randToken(48)
	gprofile["challenge"] = randToken(8)
	c.Update(GlobalProfile, []Rec{gprofile})
	c.Update(Profile, []Rec{profile})
	res := []formKV{{"returncd", "001"}, {"token", gprofile.S("token")}, {"locator", "myserver.com"},
		{"challenge", gprofile.S("challenge")}, {"datetime", now().UTC().Format("20060102150405")}}
	if action == "acctcreate" {
		res = append(res, formKV{"userid", pyStr(gprofile["userid"])})
	}
	sendForm(w, res...)
}

func download(w http.ResponseWriter, data map[string][]byte) {
	wgame := Conn{}.First(WMGameList, KV{"passwd", fget(data, "passwd")})
	var repllang *int64
	if a, ok := data["attr1"]; ok {
		if id, ok := langToID[string(a)]; ok {
			repllang = &id
		}
	}
	if wgame == nil {
		statusOnly(w, 404)
		return
	}
	action := fget(data, "action")
	if action != "count" && action != "list" && action != "contents" {
		statusOnly(w, 404)
		return
	}
	c := Conn{wgame.S("prefix"), wgame.S("prefix") != baseGame}
	version := wgame["version"]
	var buf []byte
	switch action {
	case "count":
		wmlist := c.Get(WMPassList, Query{Conds: []KV{{"version", version}}})
		buf = []byte(itoa(int64(len(wmlist) * len(strings.Split(wgame.S("lang"), ",")))))
	case "list":
		wmlist := c.Get(WMPassList, Query{Conds: []KV{{"version", version}}})
		var langs []int64
		if repllang != nil {
			langs = []int64{*repllang}
		} else {
			for _, l := range strings.Split(wgame.S("lang"), ",") {
				langs = append(langs, must(pyInt(l)))
			}
		}
		for _, wm := range wmlist {
			for _, l := range langs {
				prefix := wm.S("prefix")
				if prefix != "" {
					prefix += "_"
				}
				buf = append(buf, asciiDecode([]byte(prefix+itoa(l+wm.I("wid")*10)+"\t\t\t\t\t"+itoa(int64(len(wm.B("data"))+32))+"\r\n"))...)
			}
		}
	case "contents":
		parts := strings.Split(fget(data, "contents"), "_")
		fileid := must(pyInt(parts[len(parts)-1]))
		element := []byte{}
		if wm := c.Get(WMPassList, Query{Conds: []KV{{"wid", floorDiv(fileid, 10)}}}); len(wm) > 0 {
			element = wm[0].B("data")
		}
		sky := version == any(int64(gameSky))
		magic, ver, sum := int64(0x50443257), int64(0x07070419), int64(calcsumSimple(element))
		if sky {
			magic, ver, sum = 0x50443357, 0x08261522, int64(crc32.ChecksumIEEE(element))
		}
		buf = append(buf, putBE(magic, 4, false)...)
		buf = append(buf, putBE(ver, 4, false)...)
		buf = append(buf, putBE(sum, 4, false)...)
		buf = append(buf, putBE(fileid-floorDiv(fileid, 10)*10, 4, false)...)
		buf = append(buf, make([]byte, 16)...)
		buf = append(buf, element...)
	}
	writeBody(w, "", buf)
}

func floorDiv(a, b int64) int64 {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

// rewirePage fills the three %s slots of the rewire template.
func rewirePage(fg, bg, msg string) []byte {
	return []byte(fmt.Sprintf(string(staticFile(rewireLink)), fg, bg, msg))
}

func rewirePost(r *http.Request, ctype string) (page []byte) {
	fill := func(fg, bg, msg string) []byte {
		return bytes.ReplaceAll(rewirePage(fg, bg, msg), []byte("{APP_TITLE}"), []byte(appTitle))
	}
	if ctype != formType {
		return fill("black", "white", "")
	}
	defer func() {
		if e := recover(); e != nil {
			page = fill("white", "red", "Invalid form data")
		}
	}()
	c := Conn{}
	n := must(pyInt(r.Header.Get("Content-Length")))
	if n < 0 || n > maxBodySize {
		return fill("white", "red", "Invalid form data")
	}
	denc := parseQS(asciiDecode(must(io.ReadAll(io.LimitReader(r.Body, n)))))
	if denc["devname"] == nil || denc["team"] == nil || denc["code"] == nil {
		return fill("white", "red", "Invalid form data")
	}
	devname, team, code := denc["devname"][0], denc["team"][0], denc["code"][0]
	rc := []rune(code)
	if len(rc) != 14 || rc[4] != '-' || rc[9] != '-' {
		return fill("white", "red", "Invalid Friend Code format")
	}
	fc := must(pyInt(strings.ReplaceAll(code, "-", ""))) & 0xFFFFFFFF
	if c.First(Profile, KV{"devname", devname}, KV{"team", team}) != nil {
		return fill("white", "red", "You must choose another Team Name.")
	}
	if len(c.Get(Profile, Query{Conds: []KV{{"pid", fc}}})) > 0 {
		return fill("white", "red", "This Friend Code is already used by someone else.")
	}
	pf := ProfileChange.New()
	pf["pid"], pf["team"], pf["devname"] = fc, team, devname
	c.Insert(Ins{ProfileChange, pf})
	return fill("black", "lightblue", fmt.Sprintf(`Successfully registered "%s" "%s" "%s"!`, htmlEscape(devname), htmlEscape(team), htmlEscape(code)))
}

func renderIndexPage() []byte {
	c := Conn{}
	gameNames := map[int64]string{gameTime: "Time", gameDarkness: "Darkness", gameSky: "Sky", gameArashi: "Tempest", gameHonoo: "Wildfire", gameHikari: "Radiance"}
	open := c.Get(RescueRequest, Query{Conds: []KV{{"completed", int64(0)}, {"private", int64(0)}}, Ordering: []string{"udate DESC"}, Limit: lim(200)})
	rescueTmpl := string(staticFile("static/templates/rescue.html"))
	var cards []string
	for _, rq := range open {
		game := "INVALID"
		if g, ok := rq["game"].(int64); ok && gameNames[g] != "" {
			game = gameNames[g]
		}
		title, message := rq["title"], rq["message"]
		if !truthy(title) {
			title = "SOS Mail from " + pyStr(rq["team"])
		}
		if !truthy(message) {
			message = "We were defeated! Please help!"
		}
		cards = append(cards, pyFormat(rescueTmpl, map[string]string{
			"title":   html.EscapeString(makePretty(pyStr(title), rq.I("lang"))),
			"dungeon": html.EscapeString(formatFloor(c, rq.I("dungeon"), rq.I("floor"))),
			"code":    html.EscapeString(formatRescueCode(rq.I("rid"))),
			"team":    html.EscapeString(pyStr(rq["team"])),
			"game":    html.EscapeString(game),
			"message": html.EscapeString(makePretty(pyStr(message), rq.I("lang"))),
		}))
	}
	return []byte(pyFormat(string(staticFile("static/templates/main.html")), map[string]string{
		"APP_TITLE":            appTitle,
		"preamble_description": string(staticFile("static/templates/preamble_wii.html")),
		"server_addr":          serverAddr,
		"profile_count":        itoa(c.Count(Profile)),
		"sos_mail_count":       itoa(c.Count(RescueRequest)),
		"aok_mail_count":       itoa(c.Count(RescueAOK)),
		"thank_you_mail_count": itoa(c.Count(RescueThanks)),
		"wonder_mail_count":    itoa(c.Count(WMPassList)),
		"trade_team_count":     itoa(c.Count(TeamData)),
		"open_rescues_count":   itoa(int64(len(open))),
		"rescue_cards":         strings.Join(cards, "\n"),
		"rewire_link":          `<li><a href="/rewire">Profile migration tool</a></li>`,
	}))
}
