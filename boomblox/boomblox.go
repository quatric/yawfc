// Package boomblox is the level server of Boom Blox Bash Party (Wii, RYB*): https://bbxserver.ea.com/game/...
//
// The game's online mode is level sharing: publish a level, search (quick, free text, creator, friend codes, id),
// download, play, rate and report. Replies are plain "key=value&key=value" text; searches reply with the level ids
// each followed by " \n\r\t". No request after /game/usersession/begin names the player, so the server tells
// consoles apart by their address, as EA's did: one console on an IP is that IP's player, several are told
// apart by source port (each request is a new connection and ports are handed out in sequence).
//
// This is a Go port of geigerowl's bbxserver (https://github.com/geigerowl/bbxserver, GPL-3.0), which worked out the
// protocol; the SQL, the search rules and the reply formats follow it.
package boomblox

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
	_ "modernc.org/sqlite"
)

const (
	maxData       = 100000 // the original server's download buffer; bigger levels are refused
	maxPageSize   = 50
	maxFriends    = 20
	portTolerance = 50
	staleAfter    = 20 * time.Minute
	reportLimit   = 3 // distinct reports that hide a level from searches
)

var (
	DBPath = "boomblox/boomblox.db"

	once   sync.Once
	db     *sql.DB
	dbErr  error
	connMu sync.Mutex
	conns  []conn // shortcut: in memory only, a restart makes consoles begin a session again
)

type conn struct {
	player int64
	ip     string
	port   int
	seen   time.Time
}

const schema = `
create table if not exists levels (
	levelid integer primary key autoincrement,
	name text, desc text, gamestyle integer, creationtype integer, min integer, max integer, theme integer,
	bcount integer, ccount integer, ruleson integer, remixof integer, publishtime integer,
	creatorid integer references players (playerid),
	rating integer default 0, downloads integer default 0, ratings integer default 0, reports integer default 0,
	played integer default 0, saved integer default 0, downloaded integer default 0,
	data blob, datahash text unique);
create table if not exists players (
	playerid integer primary key autoincrement,
	mac text, wiiid integer, alias text, banned integer default 0, lastupload integer default 0, language text);
create table if not exists ratings (
	playerid integer references players (playerid), levelid integer references levels (levelid),
	rating integer default 0, reported integer default 0);
`

func getDB() (*sql.DB, error) {
	once.Do(func() {
		if dbErr = os.MkdirAll(filepath.Dir(DBPath), 0o755); dbErr != nil {
			return
		}
		if db, dbErr = sql.Open("sqlite", "file:"+DBPath+"?_pragma=busy_timeout(5000)"); dbErr != nil {
			return
		}
		db.SetMaxOpenConns(1)
		_, dbErr = db.Exec(schema)
	})
	return db, dbErr
}

// player finds the console behind a request from its address (0 when no session was begun).
func player(r *http.Request) int64 {
	ip, portStr, _ := net.SplitHostPort(r.RemoteAddr)
	port, _ := strconv.Atoi(portStr)
	connMu.Lock()
	defer connMu.Unlock()
	live := conns[:0]
	for _, c := range conns {
		if time.Since(c.seen) < staleAfter {
			live = append(live, c)
		}
	}
	conns = live
	var same []int
	for i, c := range conns {
		if c.ip == ip {
			same = append(same, i)
		}
	}
	for _, i := range same {
		if len(same) == 1 || abs(conns[i].port-port) <= portTolerance {
			conns[i].seen, conns[i].port = time.Now(), port
			return conns[i].player
		}
	}
	return 0
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func endSession(r *http.Request) {
	if id := player(r); id != 0 {
		connMu.Lock()
		defer connMu.Unlock()
		for i, c := range conns {
			if c.player == id {
				conns = append(conns[:i], conns[i+1:]...)
				return
			}
		}
	}
}

// Handler serves every bbxserver.ea.com request.
func Handler(w http.ResponseWriter, r *http.Request) {
	d, err := getDB()
	if err != nil {
		logging.Error("BOOMBLOX", "Database:", err)
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	_ = r.ParseForm()
	q := r.Form.Get
	qint := func(k string) int64 { n, _ := strconv.ParseInt(q(k), 10, 64); return n }
	text := func(s string) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(s))
	}
	fail := func(err error) {
		logging.Error("BOOMBLOX", r.URL.Path, "failed:", err)
		http.Error(w, "", http.StatusInternalServerError)
	}
	path := strings.TrimPrefix(r.URL.Path, "/game/")
	logging.Info("BOOMBLOX", aurora.Cyan(path), aurora.BrightBlack(r.URL.RawQuery))

	if path == "usersession/begin" {
		mac, wiiid := q("mac"), qint("wiiid")
		var id int64
		err := d.QueryRow(`select playerid from players where mac = ? and wiiid = ?`, mac, wiiid).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			var res sql.Result
			if res, err = d.Exec(`insert into players (mac, wiiid, language) values (?, ?, ?)`, mac, wiiid, q("language")); err == nil {
				id, err = res.LastInsertId()
			}
		}
		if err != nil {
			fail(err)
			return
		}
		connMu.Lock()
		ip, portStr, _ := net.SplitHostPort(r.RemoteAddr)
		port, _ := strconv.Atoi(portStr)
		for i, c := range conns {
			if c.player == id {
				conns = append(conns[:i], conns[i+1:]...)
				break
			}
		}
		conns = append(conns, conn{id, ip, port, time.Now()})
		connMu.Unlock()
		text("status=ok")
		return
	}
	if path == "usersession/end" {
		endSession(r)
		text("status=ok")
		return
	}

	me := player(r)
	if me == 0 {
		logging.Warn("BOOMBLOX", "No session for", aurora.Cyan(r.RemoteAddr))
		http.Error(w, "", http.StatusUnauthorized)
		return
	}
	page, size := max(qint("page"), 0), min(max(qint("pagesize"), 1), maxPageSize)
	ids := func(rows *sql.Rows, err error) {
		if err != nil {
			fail(err)
			return
		}
		defer rows.Close()
		var b strings.Builder
		for rows.Next() {
			var id int64
			_ = rows.Scan(&id)
			fmt.Fprintf(&b, "%d \n\r\t", id)
		}
		text(b.String())
	}
	const shown = ` and levelid not in (select levelid from ratings where reported = 1 group by levelid having count(*) >= ` + "3" + `)`

	switch path {
	case "user/claim_alias":
		alias := q("alias")
		if len(alias) > 14 {
			alias = alias[:14]
		}
		var cur sql.NullString
		if err := d.QueryRow(`select alias from players where playerid = ?`, me).Scan(&cur); err != nil {
			fail(err)
			return
		}
		status := "ok"
		switch {
		case cur.String != "" && cur.String != alias:
			status = "quota" // one alias per console
		case cur.String == "":
			var n int
			_ = d.QueryRow(`select count(*) from players where alias = ?`, alias).Scan(&n)
			if n > 0 {
				status = "taken"
			} else if _, err := d.Exec(`update players set alias = ? where playerid = ?`, alias, me); err != nil {
				fail(err)
				return
			}
		}
		text("status=" + status)

	case "level/publish":
		data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(q("data"), " ", "+")) // a form turns '+' into ' '
		if err != nil || len(data) == 0 || len(data) > maxData {
			logging.Warn("BOOMBLOX", "Refusing level of", len(data), "bytes:", err)
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		res, err := d.Exec(`insert into levels (name, desc, gamestyle, creationtype, min, max, theme, bcount, ccount,
			ruleson, remixof, publishtime, creatorid, data, datahash) values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			clip(q("name"), 16), clip(q("desc"), 100), qint("gamestyle"), qint("creationtype"), qint("min"), qint("max"),
			qint("theme"), qint("bcount"), qint("ccount"), q("ruleson") == "true", qint("remixof"), time.Now().Unix(), me,
			data, q("datahash"))
		var id int64 = -1 // the same datahash again: the game's confirm call then answers "dupe"
		if err == nil {
			id, _ = res.LastInsertId()
		} else {
			logging.Warn("BOOMBLOX", "Level not stored:", err)
		}
		if _, err := d.Exec(`update players set lastupload = ? where playerid = ?`, id, me); err != nil {
			fail(err)
			return
		}
		text("status=ok")

	case "level/confirm":
		var id int64
		if err := d.QueryRow(`select lastupload from players where playerid = ?`, me).Scan(&id); err != nil {
			fail(err)
			return
		}
		if id > 0 {
			text(fmt.Sprintf("status=ok&id=%d", id))
		} else {
			text("status=dupe")
		}

	case "level/freesearchpick":
		ids(d.Query(`select levelid from levels where name like ?`+shown+` limit ?, ?`, "%"+q("text")+"%", page*size, size))

	case "level/quickpick", "level/gamestylepick":
		where := "max = 1 and gamestyle != 300" // single player; the other modes follow from the player count
		switch q("gamemode") {
		case "co":
			where = "max = 2 and gamestyle != 300"
		case "vs":
			where = "max = 4 and gamestyle != 300"
		case "fs":
			where = "gamestyle = 300"
		}
		args := []any{}
		if gs := qint("gamestyle"); gs != 0 && q("gamemode") != "fs" && path == "level/gamestylepick" {
			where += " and gamestyle = ?"
			args = append(args, gs)
		}
		if q("ww") != "true" { // not worldwide: only levels by players of the same language
			where += " and (select language from players where playerid = creatorid) = (select language from players where playerid = ?)"
			args = append(args, me)
		}
		order := "random()"
		switch q("metric") {
		case "published":
			order = "publishtime desc"
		case "rated":
			order = "rating desc, ratings desc"
		case "downloaded": // the menu's "most popular" is by plays
			order = "played desc"
		}
		ids(d.Query(`select levelid from levels where `+where+shown+` order by `+order+` limit ?, ?`, append(args, page*size, size)...))

	case "level/creatorpick":
		ids(d.Query(`select levelid from levels where creatorid = (select creatorid from levels where levelid = ?)`+shown+
			` limit ?, ?`, qint("referenceid"), page*size, size))

	case "level/specificpick":
		ids(d.Query(`select levelid from levels where levelid = ?`, qint("specificid")))

	case "level/friendpick":
		var args []any
		for _, f := range strings.Fields(q("fcodes")) {
			n, err := strconv.ParseInt(f, 10, 64)
			if err != nil || len(args) == maxFriends {
				break
			}
			args = append(args, n)
		}
		if len(args) == 0 {
			text("")
			return
		}
		ids(d.Query(`select levelid from levels where creatorid in (select playerid from players where wiiid in (?`+
			strings.Repeat(",?", len(args)-1)+`))`+shown+` limit ?, ?`, append(args, page*size, size)...))

	case "level/download":
		var (
			l                level
			creator, remixer sql.NullString
			published        int64
			mine             int64
		)
		err := d.QueryRow(`select l.levelid, l.name, l.rating, l.downloads, l.ratings, l.played, l.saved, l.downloaded,
			l.publishtime, l.data, c.alias, coalesce(rm.alias, c.alias),
			coalesce((select rating from ratings where playerid = ? and levelid = l.levelid), 0)
			from levels l left join players c on c.playerid = l.creatorid
			left join players rm on rm.playerid = (select creatorid from levels where levelid = l.remixof)
			where l.levelid = ?`, me, qint("id")).Scan(&l.id, &l.name, &l.rating, &l.downloads, &l.ratings, &l.played, &l.saved,
			&l.downloaded, &published, &l.data, &creator, &remixer, &mine)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "", http.StatusNotFound)
			return
		} else if err != nil {
			fail(err)
			return
		}
		t := time.Unix(published, 0).UTC()
		text(fmt.Sprintf("id=%d&creator=%s&remixer=%s&rating=%d&my_rating=%d&downloads=%d&ratings=%d&played=%d&saved=%d&downloaded=%d"+
			"&year=%d&mon=%d&mday=%d&yday=%d&wday=%d&hour=%d&min=%d&name=%s&data=%s",
			l.id, creator.String, remixer.String, l.rating, mine, l.downloads, l.ratings, l.played, l.saved, l.downloaded,
			t.Year(), int(t.Month()), t.Day(), t.YearDay(), int(t.Weekday()), t.Hour(), t.Minute(), l.name,
			base64.StdEncoding.EncodeToString(l.data)))
		_, _ = d.Exec(`update levels set downloaded = downloaded + 1 where levelid = ?`, l.id)

	case "level/play":
		_, _ = d.Exec(`update levels set played = played + 1 where levelid = ?`, qint("id"))
		text("status=ok")

	case "level/rate":
		id, rating := qint("id"), qint("rating")
		if rating > 0 && rating < 6 {
			_, _ = d.Exec(`delete from ratings where playerid = ? and levelid = ?`, me, id)
			_, _ = d.Exec(`insert into ratings (playerid, levelid, rating) values (?, ?, ?)`, me, id, rating)
			var n int
			var avg sql.NullFloat64
			_ = d.QueryRow(`select count(*), avg(rating) from ratings where rating != 0 and levelid = ?`, id).Scan(&n, &avg)
			_, _ = d.Exec(`update levels set rating = ?, ratings = ? where levelid = ?`, int(math.RoundToEven(avg.Float64)), n, id)
		}
		text("status=ok")

	case "level/ban": // "report" in the game's menu
		id := qint("id")
		_, _ = d.Exec(`delete from ratings where playerid = ? and levelid = ?`, me, id)
		_, _ = d.Exec(`insert into ratings (playerid, levelid, reported) values (?, ?, 1)`, me, id)
		text("status=ok")

	default:
		logging.Warn("BOOMBLOX", "Unknown request", aurora.Cyan(r.URL.Path))
		http.NotFound(w, r)
	}
}

type level struct {
	id                                                    int64
	name                                                  string
	rating, downloads, ratings, played, saved, downloaded int64
	data                                                  []byte
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
