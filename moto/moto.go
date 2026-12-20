// Package moto is RedLynx's BrServer for MotoHeroz (WiiWare, WAJE): https://gs1.motoheroz.com:7003/BrServer/.
//
// Requests are POSTs to BrService or BrBinaryService with everything in the query string:
// "?id2=<profile slot>&cs=<profile name>[&new=1]&token=<svcloc token>&cmd=N..." on first contact, then
// ";jsessionid=<sid>?id2=..&token=..&cmd=N..." once the game holds a 32-character sid. A score upload carries
// its ghost as the multipart field "bindata". Replies are "BIN" + raw data, or "JSO" + one JSON object
// {"sid":..,"tme":<server time>,"msgNN":<payload>} where NN is the game's request type; NN >= 21 makes the
// game fail the request. The game's JSON reader only takes unsigned integers, floats and plain strings.
package moto

import (
	"bytes"
	"compress/zlib"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const (
	typeGeneric  = 0  // cmd 19 (reply msg00)
	typeCard     = 4  // cmd 8: player card
	typeEvents   = 5  // cmd 3: event list
	typeBoard    = 6  // cmd 0/1/2: event leaderboard
	typeStart    = 9  // cmd 18: event started
	typeGlobal   = 10 // cmd 4/5/6: overall leaderboard
	typeSubmit   = 12 // cmd 11: score + ghost upload
	typeLevel    = 13 // BrBinaryService cmd 0: online level data
	typeGhost    = 14 // BrBinaryService cmd 1: ghost of a leaderboard entry
	typeRegister = 15 // cmd 13: create online name/password
	typeLogin    = 16 // cmd 14: log in with online name/password
	typeLogout   = 17 // cmd 15
	typeFail     = 99

	pageSize = 30 // the game keeps at most 30 leaderboard rows
)

var (
	store *Store
	err0  = errors.New("moto: database not started")
)

// Start connects to the server's PostgreSQL database; until then every request fails.
func Start(config common.Config) {
	d, err := database.OpenSQL(config)
	if err != nil {
		err0 = err
		return
	}
	store, err0 = Open(d)
}

func getStore() (*Store, error) { return store, err0 }

// sid is <user id><mac>, 16 hex digits each: the length (32) is what makes the game switch to jsessionid.
func sign(s *Store, userID uint64) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], userID)
	m := hmac.New(sha256.New, s.key)
	m.Write(b[:])
	return hex.EncodeToString(b[:]) + hex.EncodeToString(m.Sum(nil)[:8])
}

func verify(s *Store, sid string) (uint64, bool) {
	if len(sid) != 32 {
		return 0, false
	}
	id, err := strconv.ParseUint(sid[:16], 16, 64)
	return id, err == nil && hmac.Equal([]byte(sign(s, id)), []byte(strings.ToLower(sid)))
}

// ServiceToken is what NAS svcloc hands MotoHeroz; the game sends it back to BrServer as &token=.
func ServiceToken(userID uint64) string {
	s, err := getStore()
	if err != nil {
		logging.Error("MOTO", "Database:", err)
		return "NDS/SVCLOC/TOKEN"
	}
	return sign(s, userID)
}

type request struct {
	w    http.ResponseWriter
	r    *http.Request
	s    *Store
	sid  string
	p    *player
	q    func(string) string
	qint func(string) int64
}

func Handler(w http.ResponseWriter, r *http.Request) {
	s, err := getStore()
	if err != nil {
		logging.Error("MOTO", "Database:", err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, "", http.StatusRequestEntityTooLarge)
			return
		}
	} else if err := r.ParseForm(); err != nil {
		http.Error(w, "", http.StatusRequestEntityTooLarge)
		return
	}
	path, session, _ := strings.Cut(r.URL.Path, ";jsessionid=")
	q := r.Form.Get
	req := &request{w: w, r: r, s: s, q: q, qint: func(k string) int64 { n, _ := strconv.ParseInt(q(k), 10, 64); return n }}

	userID, ok := verify(s, session)
	if !ok {
		userID, ok = verify(s, q("token"))
	}
	if !ok {
		// shortcut: without a token from our svcloc the profile name is all there is to tell players apart.
		h := fnv.New64a()
		h.Write([]byte(q("cs")))
		userID = 1<<63 | h.Sum64()
		logging.Warn("MOTO", "No valid session or token from", r.RemoteAddr, "- keying the player by profile name")
	}
	slot := int(req.qint("id2"))
	if req.p, err = s.player(userID, slot, q("cs")); err != nil {
		logging.Error("MOTO", "Player lookup:", err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	req.sid = sign(s, userID)

	cmd := q("cmd")
	module := fmt.Sprintf("MOTO:%d", req.p.PLID)
	logging.Info(module, "cmd", aurora.Cyan(cmd), aurora.BrightBlack(r.URL.RawQuery))
	if strings.HasSuffix(path, "/BrBinaryService") {
		err = req.binary(cmd)
	} else {
		err = req.service(cmd)
	}
	if err != nil {
		logging.Error(module, "cmd", cmd, "failed:", err)
		req.reply(typeFail, 0)
	}
}

func (q *request) reply(msg int, payload any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]any{"sid": q.sid, "tme": time.Now().Unix(), fmt.Sprintf("msg%02d", msg): payload})
	q.w.Header().Set("Content-Type", "text/plain")
	_, _ = q.w.Write(append([]byte("JSO"), bytes.TrimSpace(b.Bytes())...))
}

func (q *request) bin(data []byte) {
	// An explicit length: Go chunks anything over 4 KiB otherwise, and the game hangs on its second level download.
	q.w.Header().Set("Content-Type", "application/octet-stream")
	q.w.Header().Set("Content-Length", strconv.Itoa(3+len(data)))
	_, _ = q.w.Write(append([]byte("BIN"), data...))
}

type obj = map[string]any

func entry(sc score, total int) obj {
	return obj{"rank": sc.Rank, "dbid": sc.SID, "plid": sc.PLID, "scor": max(sc.Score, 0),
		"pnts": points(sc.Rank, total), "call": clean(sc.Call)}
}

// clean keeps names inside what the game's JSON reader and font handle.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return -1
		}
		return r
	}, s)
}

// page returns up to pageSize rows from offset, or around the player's own row when around is set.
func page[T any](rows []T, offset int, around func(T) bool) []T {
	if around != nil {
		offset = 0
		for i, r := range rows {
			if around(r) {
				offset = max(i-pageSize/2, 0)
				break
			}
		}
	}
	offset = min(max(offset, 0), len(rows))
	return rows[offset:min(offset+pageSize, len(rows))]
}

func (q *request) stats() (obj, *standing, error) {
	all, err := q.s.standings()
	if err != nil {
		return nil, nil, err
	}
	for i := range all {
		if all[i].PLID == q.p.PLID {
			st := &all[i]
			return obj{"rank": st.Rank, "pnts": st.Points, "evnt": st.Events, "time": max(st.Time, 0)}, st, nil
		}
	}
	return obj{"rank": 0, "pnts": 0, "evnt": 0, "time": 0}, nil, nil
}

func (q *request) service(cmd string) error {
	switch cmd {
	case "3":
		return q.events()
	case "0", "1", "2":
		ev := int(q.qint("eid"))
		board, err := q.s.board(ev)
		if err != nil {
			return err
		}
		var around func(score) bool
		if cmd == "1" {
			around = func(sc score) bool { return sc.PLID == q.p.PLID }
		}
		out := []any{len(board)}
		for _, sc := range page(board, int(q.qint("offset")), around) {
			out = append(out, entry(sc, len(board)))
		}
		q.reply(typeBoard, out)
	case "4", "5", "6":
		all, err := q.s.standings()
		if err != nil {
			return err
		}
		var around func(standing) bool
		if cmd == "5" {
			around = func(st standing) bool { return st.PLID == q.p.PLID }
		}
		out := []any{len(all)}
		for _, st := range page(all, int(q.qint("offset")), around) {
			out = append(out, obj{"rank": st.Rank, "dbid": 0, "plid": st.PLID, "scor": st.Points, "pnts": st.Points, "call": clean(st.Call)})
		}
		q.reply(typeGlobal, out)
	case "11":
		return q.submit()
	case "18":
		q.reply(typeStart, obj{"strt": 1})
	case "8":
		p, err := q.s.playerByID(q.qint("pid"))
		if errors.Is(err, sql.ErrNoRows) {
			q.reply(typeFail, 0)
			return nil
		}
		if err != nil {
			return err
		}
		all, err := q.s.standings()
		if err != nil {
			return err
		}
		card := obj{"call": clean(p.Call), "time": 0, "iuse": 0, "upla": 0, "uwon": 0, "opla": 0, "owon": 0, "scor": 0}
		for _, st := range all {
			if st.PLID == p.PLID {
				card["time"], card["upla"], card["uwon"], card["scor"] = max(st.Time, 0), st.Events, st.Wins, st.Points
			}
		}
		// The game strips the outer brackets before reading the object.
		q.reply(typeCard, []any{card})
	case "13", "14":
		name, pass := clean(q.q("name")), q.q("passwd")
		typ := typeRegister
		if cmd == "14" {
			typ = typeLogin
		}
		var err error
		ok := name != "" && pass != "" && len(name) <= 32 && len(pass) <= 32
		if ok && cmd == "13" {
			if err = q.s.register(q.p.PLID, name, pass); errors.Is(err, errTaken) {
				ok, err = false, nil
			}
		} else if ok {
			ok, err = q.s.login(q.p.PLID, name, pass)
		}
		if err != nil {
			return err
		}
		if !ok {
			q.reply(typ, obj{"errr": 1})
			return nil
		}
		n, err := q.s.members(name)
		if err != nil {
			return err
		}
		q.reply(typ, obj{"errr": 0, "name": name, "pass": pass, "coun": n})
	case "15":
		if err := q.s.logout(q.p.PLID); err != nil {
			return err
		}
		q.reply(typeLogout, 0)
	case "19":
		q.reply(typeGeneric, 0)
	default:
		logging.Warn("MOTO", "Unknown cmd", cmd, q.r.URL.RawQuery)
		q.reply(typeFail, 0)
	}
	return nil
}

func (q *request) events() error {
	stats, _, err := q.stats()
	if err != nil {
		return err
	}
	acct := obj{"coun": 0}
	if q.p.Name.Valid {
		n, err := q.s.members(q.p.Name.String)
		if err != nil {
			return err
		}
		acct["name"], acct["pass"], acct["coun"] = q.p.Name.String, q.p.Pass.String, n
	}
	out := []any{acct, stats}
	now := time.Now()
	for _, ev := range eventsAt(now) {
		board, err := q.s.board(ev.ID)
		if err != nil {
			return err
		}
		rank, best := 0, int64(0)
		for _, sc := range board {
			if sc.PLID == q.p.PLID {
				rank, best = sc.Rank, max(sc.Score, 0)
			}
		}
		out = append(out, obj{"dbid": ev.ID, "trid": ev.Track, "type": 0, "wrld": ev.World, "styp": 0, "cars": 1,
			"ones": 0, "coin": 0, "evnt": ev.Place, "lati": ev.Lat, "long": ev.Lon,
			"expr": int(ev.Ends.Sub(now).Seconds()), "rank": rank, "scor": best})
	}
	q.reply(typeEvents, out)
	return nil
}

// running reports whether event eid is current or ended within the last hour (a race finished at the deadline).
func running(eid int) (event, bool) {
	now := time.Now()
	for _, t := range []time.Time{now, now.Add(-time.Hour)} {
		for _, ev := range eventsAt(t) {
			if ev.ID == eid {
				return ev, true
			}
		}
	}
	return event{}, false
}

func (q *request) submit() error {
	eid := int(q.qint("eid"))
	if _, ok := running(eid); !ok {
		logging.Warn("MOTO", "Score for event", eid, "which is not running")
		q.reply(typeFail, 0)
		return nil
	}
	ghost, err := q.formFile("bindata")
	if err != nil {
		return err
	}
	if !validGhost(ghost) {
		logging.Warn("MOTO", "Rejected ghost of", len(ghost), "bytes")
		ghost = nil
	}
	isNew, err := q.s.submit(eid, q.p.PLID, q.qint("sco"), q.qint("time"), q.qint("icol"), q.qint("iuse"), ghost)
	if err != nil {
		return err
	}
	board, err := q.s.board(eid)
	if err != nil {
		return err
	}
	stats, _, err := q.stats()
	if err != nil {
		return err
	}
	flag := 0
	if isNew {
		flag = 1
	}
	out := []any{flag, len(board), stats}
	for _, sc := range page(board, 0, func(sc score) bool { return sc.PLID == q.p.PLID }) {
		out = append(out, entry(sc, len(board)))
	}
	q.reply(typeSubmit, out)
	return nil
}

// formFile reads a multipart field whether NHTTP sent it as a file part or a plain value.
func (q *request) formFile(name string) ([]byte, error) {
	if f, _, err := q.r.FormFile(name); err == nil {
		defer f.Close()
		return io.ReadAll(io.LimitReader(f, 1<<20))
	}
	return []byte(q.r.FormValue(name)), nil
}

// validGhost checks the layout the game reads back: u32, u32, u16 count (1..0x7ff), u8, u8 (<= 0x15),
// then count 3-byte samples.
func validGhost(g []byte) bool {
	if len(g) < 12 {
		return false
	}
	n := int(binary.BigEndian.Uint16(g[8:]))
	return n > 0 && n < 0x800 && g[11] <= 0x15 && len(g) >= 12+3*n
}

func (q *request) binary(cmd string) error {
	switch cmd {
	case "0":
		// The game asks for the level of every event and loads it in place of the track's own
		// datapack/gen/tile/map/%04u.bin, so this is that file, extracted by tools/moto_maps.py. Without it the
		// game draws an empty level. Reply: u32 size (at most 256 KiB), 4 bytes the game hands its listeners
		// (the world first), zlib data.
		ev, ok := running(int(q.qint("eid")))
		if !ok {
			q.reply(typeFail, 0)
			return nil
		}
		raw, found := mapFile(ev.Track)
		if !found {
			logging.Warn("MOTO", "No extracted map for track", ev.Track, "- sending an empty level; run tools/moto_maps.py")
			raw = make([]byte, 4)
		}
		var z bytes.Buffer
		zw := zlib.NewWriter(&z)
		_, _ = zw.Write(raw)
		_ = zw.Close()
		out := binary.BigEndian.AppendUint32(nil, uint32(len(raw)))
		out = append(out, byte(ev.World), 0, 0, 0)
		q.bin(append(out, z.Bytes()...))
	case "1":
		g, err := q.s.ghost(q.qint("sid"))
		if errors.Is(err, sql.ErrNoRows) || (err == nil && len(g) == 0) {
			q.reply(typeFail, 0)
			return nil
		}
		if err != nil {
			return err
		}
		q.bin(g)
	default:
		logging.Warn("MOTO", "Unknown binary cmd", cmd, q.r.URL.RawQuery)
		q.reply(typeFail, 0)
	}
	return nil
}
