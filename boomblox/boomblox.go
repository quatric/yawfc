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
	"strconv"
	"strings"
	"sync"
	"time"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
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
	db     *sql.DB // PostgreSQL, the same database as the rest of the server
	errDB  = errors.New("boomblox: database not started")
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
create table if not exists boomblox_players (
	playerid bigserial primary key,
	mac text, wiiid bigint, alias text, banned bigint default 0, lastupload bigint default 0, language text);
create table if not exists boomblox_levels (
	levelid bigserial primary key,
	name text, descr text, gamestyle bigint, creationtype bigint, minp bigint, maxp bigint, theme bigint,
	bcount bigint, ccount bigint, ruleson boolean, remixof bigint, publishtime bigint,
	creatorid bigint references boomblox_players (playerid),
	rating bigint default 0, downloads bigint default 0, ratings bigint default 0, reports bigint default 0,
	played bigint default 0, saved bigint default 0, downloaded bigint default 0,
	data bytea, datahash text unique);
create table if not exists boomblox_ratings (
	playerid bigint references boomblox_players (playerid), levelid bigint references boomblox_levels (levelid),
	rating bigint default 0, reported bigint default 0,
	unique (playerid, levelid));
`

// Start connects to the server's PostgreSQL database; until then every request fails.
func Start(config common.Config) {
	d, err := database.OpenSQL(config)
	if err != nil {
		errDB = err
		return
	}
	_ = setDB(d)
}

func setDB(d *sql.DB) error {
	db = d
	_, err := d.Exec(schema)
	errDB = err
	return err
}

func getDB() (*sql.DB, error) { return db, errDB }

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
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "", http.StatusRequestEntityTooLarge)
		return
	}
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
		// A number without its checksum is not kept; the console is still told apart by its MAC address.
		if !common.ValidWiiNumber(uint64(wiiid)) {
			logging.Warn("BOOMBLOX", "Invalid Wii number from", r.RemoteAddr)
			wiiid = 0
		}
		var id int64
		err := d.QueryRow(`select playerid from boomblox_players where mac = $1 and wiiid = $2`, mac, wiiid).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			err = d.QueryRow(`insert into boomblox_players (mac, wiiid, language) values ($1, $2, $3) returning playerid`,
				mac, wiiid, q("language")).Scan(&id)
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
			if err := rows.Scan(&id); err != nil {
				fail(err)
				return
			}
			fmt.Fprintf(&b, "%d \n\r\t", id)
		}
		if err := rows.Err(); err != nil {
			fail(err)
			return
		}
		text(b.String())
	}
	const shown = ` and levelid not in (select levelid from boomblox_ratings where reported = 1 group by levelid having count(*) >= 3)`

	switch path {
	case "user/claim_alias":
		alias := clip(q("alias"), 14)
		var cur sql.NullString
		if err := d.QueryRow(`select alias from boomblox_players where playerid = $1`, me).Scan(&cur); err != nil {
			fail(err)
			return
		}
		status := "ok"
		switch {
		case cur.String != "" && cur.String != alias:
			status = "quota" // one alias per console
		case cur.String == "":
			var n int
			_ = d.QueryRow(`select count(*) from boomblox_players where alias = $1`, alias).Scan(&n)
			if n > 0 {
				status = "taken"
			} else if _, err := d.Exec(`update boomblox_players set alias = $1 where playerid = $2`, alias, me); err != nil {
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
		var id int64
		err = d.QueryRow(`insert into boomblox_levels (name, descr, gamestyle, creationtype, minp, maxp, theme, bcount, ccount,
	ruleson, remixof, publishtime, creatorid, data, datahash) values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
	returning levelid`,
			clip(q("name"), 16), clip(q("desc"), 100), qint("gamestyle"), qint("creationtype"), qint("min"), qint("max"),
			qint("theme"), qint("bcount"), qint("ccount"), q("ruleson") == "true", qint("remixof"), time.Now().Unix(), me,
			data, q("datahash")).Scan(&id)
		if err != nil {
			if strings.Contains(err.Error(), "23505") || strings.Contains(err.Error(), "duplicate key") {
				id = -1 // the same datahash again: the game's confirm call then answers "dupe"
				logging.Warn("BOOMBLOX", "Level not stored:", err)
			} else {
				fail(err)
				return
			}
		}
		if _, err := d.Exec(`update boomblox_players set lastupload = $1 where playerid = $2`, id, me); err != nil {
			fail(err)
			return
		}
		text("status=ok")

	case "level/confirm":
		var id int64
		if err := d.QueryRow(`select lastupload from boomblox_players where playerid = $1`, me).Scan(&id); err != nil {
			fail(err)
			return
		}
		if id > 0 {
			text(fmt.Sprintf("status=ok&id=%d", id))
		} else {
			text("status=dupe")
		}

	case "level/freesearchpick":
		ids(d.Query(`select levelid from boomblox_levels where name like $1`+shown+` order by levelid limit $2 offset $3`, "%"+q("text")+"%", size, page*size))

	case "level/quickpick", "level/gamestylepick":
		where := "maxp = 1 and gamestyle != 300" // single player; the other modes follow from the player count
		switch q("gamemode") {
		case "co":
			where = "maxp = 2 and gamestyle != 300"
		case "vs":
			where = "maxp = 4 and gamestyle != 300"
		case "fs":
			where = "gamestyle = 300"
		}
		args := []any{}
		arg := func(v any) string { args = append(args, v); return "$" + strconv.Itoa(len(args)) }
		if gs := qint("gamestyle"); gs != 0 && q("gamemode") != "fs" && path == "level/gamestylepick" {
			where += " and gamestyle = " + arg(gs)
		}
		if q("ww") != "true" { // not worldwide: only levels by players of the same language
			where += " and (select language from boomblox_players where playerid = creatorid) = (select language from boomblox_players where playerid = " + arg(me) + ")"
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
		query := `select levelid from boomblox_levels where ` + where + shown + ` order by ` + order + ` limit ` + arg(size) + ` offset ` + arg(page*size)
		ids(d.Query(query, args...))

	case "level/creatorpick":
		ids(d.Query(`select levelid from boomblox_levels where creatorid = (select creatorid from boomblox_levels where levelid = $1)`+shown+
			` order by levelid limit $2 offset $3`, qint("referenceid"), size, page*size))

	case "level/specificpick":
		ids(d.Query(`select levelid from boomblox_levels where levelid = $1`, qint("specificid")))

	case "level/friendpick":
		var args []any
		for _, f := range strings.Fields(q("fcodes")) {
			n, err := strconv.ParseInt(f, 10, 64)
			if err != nil || len(args) == maxFriends {
				break
			}
			if common.ValidWiiNumber(uint64(n)) {
				args = append(args, n)
			}
		}
		if len(args) == 0 {
			text("")
			return
		}
		marks := make([]string, len(args))
		for i := range marks {
			marks[i] = "$" + strconv.Itoa(i+1)
		}
		n := len(args)
		ids(d.Query(`select levelid from boomblox_levels where creatorid in (select playerid from boomblox_players where wiiid in (`+
			strings.Join(marks, ",")+`))`+shown+` order by levelid limit $`+strconv.Itoa(n+1)+` offset $`+strconv.Itoa(n+2), append(args, size, page*size)...))

	case "level/download":
		var (
			l                level
			creator, remixer sql.NullString
			published        int64
			mine             int64
		)
		err := d.QueryRow(`select l.levelid, l.name, l.rating, l.downloads, l.ratings, l.played, l.saved, l.downloaded,
			l.publishtime, l.data, c.alias, coalesce(rm.alias, c.alias),
			coalesce((select rating from boomblox_ratings where playerid = $1 and levelid = l.levelid limit 1), 0)
from boomblox_levels l left join boomblox_players c on c.playerid = l.creatorid
left join boomblox_players rm on rm.playerid = (select creatorid from boomblox_levels where levelid = l.remixof)
where l.levelid = $2`, me, qint("id")).Scan(&l.id, &l.name, &l.rating, &l.downloads, &l.ratings, &l.played, &l.saved,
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
		_, _ = d.Exec(`update boomblox_levels set downloaded = downloaded + 1 where levelid = $1`, l.id)

	case "level/play":
		_, _ = d.Exec(`update boomblox_levels set played = played + 1 where levelid = $1`, qint("id"))
		text("status=ok")

	case "level/rate":
		id, rating := qint("id"), qint("rating")
		if rating > 0 && rating < 6 {
			tx, err := d.Begin()
			if err != nil {
				fail(err)
				return
			}
			defer tx.Rollback()
			if _, err := tx.Exec(`insert into boomblox_ratings (playerid, levelid, rating, reported) values ($1, $2, $3, 0)
				on conflict (playerid, levelid) do update set rating = excluded.rating, reported = 0`, me, id, rating); err != nil {
				fail(err)
				return
			}
			var n int
			var avg sql.NullFloat64
			if err := tx.QueryRow(`select count(*), avg(rating)::float8 from boomblox_ratings where rating != 0 and levelid = $1`, id).Scan(&n, &avg); err != nil {
				fail(err)
				return
			}
			if _, err := tx.Exec(`update boomblox_levels set rating = $1, ratings = $2 where levelid = $3`, int(math.RoundToEven(avg.Float64)), n, id); err != nil {
				fail(err)
				return
			}
			if err := tx.Commit(); err != nil {
				fail(err)
				return
			}
		}
		text("status=ok")

	case "level/ban": // "report" in the game's menu
		id := qint("id")
		_, _ = d.Exec(`insert into boomblox_ratings (playerid, levelid, rating, reported) values ($1, $2, 0, 1)
			on conflict (playerid, levelid) do update set rating = 0, reported = 1`, me, id)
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
