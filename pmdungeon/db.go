package pmdungeon

// A port of structure/database.py and structure/models.py: records are column maps, and each
// model lists its columns (in the original attribute order), primary key and defaults.

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/stdlib"
)

type Model struct {
	Name     string
	Key      []string
	Fields   []string
	Defaults []any
	Unified  bool // shared by every hack (UNIFIED_TABLES)
}

type Rec map[string]any

const (
	gameTime = iota
	gameDarkness
	gameSky
	gameArashi
	gameHonoo
	gameHikari
)

const (
	dirDown = 0
	dirUp   = 1
)

func model(name string, unified bool, key []string, kv ...any) *Model {
	m := &Model{Name: name, Key: key, Unified: unified}
	for i := 0; i < len(kv); i += 2 {
		m.Fields = append(m.Fields, kv[i].(string))
		m.Defaults = append(m.Defaults, kv[i+1])
	}
	return m
}

func i64(n int) int64 { return int64(n) }

var (
	GlobalProfile = model("globalprofile", true, []string{"gbsr", "userid"},
		"token", nil, "challenge", nil, "gbsr", "", "game", "", "userid", i64(0), "profileid", i64(0),
		"nick", nil, "uniquenick", nil, "email", nil, "firstname", nil, "lastname", nil, "icquin", nil,
		"homepage", nil, "zipcode", nil, "countrycode", nil, "lon", nil, "lat", nil, "loc", nil,
		"birthday", nil, "sex", nil, "pmask", nil, "aim", nil, "pic", nil, "occ", nil, "ind", nil,
		"mar", nil, "chc", nil, "i1", nil, "o1", nil, "conn", nil, "sig", "d41d8cd98f00b204e9800998ecf8427e")
	Profile = model("profile", true, []string{"pid"},
		"currenthash", nil, "pid", i64(0), "game", i64(0), "lang", i64(8), "email", "", "flags", i64(0),
		"team", "", "devname", "", "ccode", i64(0), "scode", i64(0), "unified", i64(1))
	TeamData = model("teamdata", false, []string{"pid"},
		"pid", i64(0), "tid", i64(0), "rank", i64(0), "lang", i64(8), "team", "", "pkmn", make([]byte, 256), "private", i64(0))
	RescueRequest = model("rescuerequest", false, []string{"rid"},
		"pid", i64(0), "rid", i64(0), "uid", i64(0), "code", i64(0), "seed", i64(0), "dungeon", i64(0),
		"floor", i64(0), "game", i64(gameSky), "lang", i64(8), "team", "", "title", "", "message", "",
		"completed", i64(0), "requested", i64(0), "private", i64(0))
	RescueAOK = model("rescueaok", false, []string{"rid"},
		"rid", i64(0), "uresp", i64(0), "code", i64(0), "item", make([]byte, 4), "pkmn", make([]byte, 64),
		"game", i64(gameSky), "lang", i64(8), "team", "", "title", "", "message", "", "rescuerpid", i64(0))
	RescueThanks = model("rescuethanks", false, []string{"rid"},
		"rid", i64(0), "code", i64(0), "item", make([]byte, 4), "title", "", "message", "", "claimed", i64(0))
	BuddyList     = model("buddylist", true, []string{"pid", "buddy"}, "pid", i64(0), "buddy", i64(0))
	WMGameList    = model("wmgamelist", true, []string{"passwd"}, "passwd", "", "prefix", "", "lang", "", "version", i64(gameSky))
	WMPassList    = model("wmpasslist", false, []string{"wid"}, "wid", i64(0), "data", make([]byte, 17), "version", i64(gameSky), "prefix", "")
	DungeonData   = model("dungeondata", false, []string{"did"}, "did", i64(0), "name", "", "direction", i64(dirDown))
	ProfileChange = model("profilechange", true, []string{"pid"}, "pid", i64(0), "team", "", "devname", "")
)

func (m *Model) New() Rec {
	r := Rec{}
	for i, f := range m.Fields {
		if b, ok := m.Defaults[i].([]byte); ok {
			r[f] = append([]byte{}, b...)
		} else {
			r[f] = m.Defaults[i]
		}
	}
	return r
}

// Typed accessors: a value of the wrong type is a TypeError in Python, so the request aborts.
func (r Rec) I(k string) int64 {
	if v, ok := r[k].(int64); ok {
		return v
	}
	abort(fmt.Sprintf("%s: expected int, got %T", k, r[k]))
	return 0
}

func (r Rec) S(k string) string {
	if v, ok := r[k].(string); ok {
		return v
	}
	abort(fmt.Sprintf("%s: expected str, got %T", k, r[k]))
	return ""
}

func (r Rec) B(k string) []byte {
	if v, ok := r[k].([]byte); ok {
		return v
	}
	abort(fmt.Sprintf("%s: expected bytes, got %T", k, r[k]))
	return nil
}

// truthy is Python's bool(v) for the column values we use.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case int64:
		return x != 0
	case string:
		return x != ""
	case []byte:
		return len(x) != 0
	case float64:
		return x != 0
	}
	return true
}

var db *sql.DB

// openDB connects to PostgreSQL; the tables live in their own "pmdungeon" schema.
func openDB(url string) error {
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return err
	}
	cfg.RuntimeParams["search_path"] = "pmdungeon"
	db = stdlib.OpenDB(*cfg)
	return db.Ping()
}

// rebind turns the ?-placeholders the queries are written with into PostgreSQL's $1, $2, ...
func rebind(q string) string {
	var b strings.Builder
	n := 0
	for _, c := range q {
		if c == '?' {
			n++
			b.WriteString("$" + strconv.Itoa(n))
		} else {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// Conn is Connection(subname): tables that are not unified get a "<hack>_" prefix.
type Conn struct {
	sub string
	set bool // Connection("") still prefixes "_", only None does not
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func (c Conn) table(m *Model) string {
	if !c.set || m.Unified {
		return m.Name
	}
	if !safeName.MatchString(c.sub) {
		abort("no such table: " + c.sub + "_" + m.Name)
	}
	return c.sub + "_" + m.Name
}

type KV struct {
	K string
	V any
}

// changes runs fn in one transaction and returns the number of rows it changed, standing in for
// total_changes() on Python's per-call connection.
func changes(fn func(tx *sql.Tx) int64) int64 {
	tx := must(db.Begin())
	defer tx.Rollback()
	n := fn(tx)
	if err := tx.Commit(); err != nil {
		abort(err.Error())
	}
	return n
}

func exec(tx *sql.Tx, q string, args ...any) int64 {
	res := must(tx.Exec(rebind(q), args...))
	n, _ := res.RowsAffected()
	return n
}

func (c Conn) Update(m *Model, recs []Rec, conds ...KV) int64 {
	return changes(func(tx *sql.Tx) int64 {
		var n int64
		for _, r := range recs {
			var set, where []string
			var args []any
			for _, f := range m.Fields {
				set = append(set, f+"=?")
				args = append(args, r[f])
			}
			set = append(set, "udate=?")
			args = append(args, now().Unix())
			for _, k := range m.Key {
				where = append(where, k+"=?")
				args = append(args, r[k])
			}
			for _, kv := range conds {
				where = append(where, kv.K+"=?")
				args = append(args, kv.V)
			}
			n += exec(tx, "UPDATE "+c.table(m)+" SET "+strings.Join(set, ",")+" WHERE "+strings.Join(where, " AND "), args...)
		}
		return n
	})
}

func (c Conn) Increment(m *Model, recs []Rec, counter string) int64 {
	return changes(func(tx *sql.Tx) int64 {
		var n int64
		for _, r := range recs {
			var where []string
			var args []any
			for _, k := range m.Key {
				where = append(where, k+"=?")
				args = append(args, r[k])
			}
			n += exec(tx, "UPDATE "+c.table(m)+" SET "+counter+"="+counter+"+1 WHERE "+strings.Join(where, " AND "), args...)
		}
		return n
	})
}

type Ins struct {
	M *Model
	R Rec
}

func (c Conn) Insert(items ...Ins) int64 {
	return changes(func(tx *sql.Tx) int64 {
		var n int64
		for _, it := range items {
			cols := append(append([]string{}, it.M.Fields...), "udate")
			args := make([]any, 0, len(cols))
			for _, f := range it.M.Fields {
				args = append(args, it.R[f])
			}
			args = append(args, now().Unix())
			n += exec(tx, "INSERT INTO "+c.table(it.M)+" ("+strings.Join(cols, ",")+") VALUES (?"+strings.Repeat(",?", len(cols)-1)+")", args...)
		}
		return n
	})
}

func (c Conn) Delete(m *Model, conds ...KV) int64 {
	return changes(func(tx *sql.Tx) int64 {
		q, args := "DELETE FROM "+c.table(m), []any{}
		if len(conds) > 0 {
			var where []string
			for _, kv := range conds {
				where = append(where, kv.K+"=?")
				args = append(args, kv.V)
			}
			q += " WHERE " + strings.Join(where, " AND ")
		}
		return exec(tx, q, args...)
	})
}

type Query struct {
	Conds    []KV
	Ordering []string
	Limit    *int64
	Include  []KV // value: []int64
	Mutual   [][2]string
}

func lim(n int64) *int64 { return &n }

func (c Conn) Get(m *Model, q Query) []Rec {
	t := c.table(m)
	sqlq, pf := "SELECT * FROM "+t, ""
	if q.Mutual != nil {
		pf = "l."
		var on []string
		for _, mu := range q.Mutual {
			on = append(on, fmt.Sprintf("l.%s=r.%s AND l.%s=r.%s", mu[0], mu[1], mu[1], mu[0]))
		}
		sqlq = "SELECT l.* FROM " + t + " l INNER JOIN " + t + " r ON " + strings.Join(on, " AND ")
	}
	var where []string
	var args []any
	for _, kv := range q.Conds {
		where = append(where, pf+kv.K+"=?")
		args = append(args, kv.V)
	}
	for _, kv := range q.Include {
		var vs []string
		for _, v := range kv.V.([]int64) {
			vs = append(vs, fmt.Sprint(v))
		}
		if len(vs) == 0 {
			where = append(where, "1=0")
			continue
		}
		where = append(where, pf+kv.K+" IN ("+strings.Join(vs, ",")+")")
	}
	if len(where) > 0 {
		sqlq += " WHERE " + strings.Join(where, " AND ")
	}
	if q.Ordering != nil {
		// Break ties by key: PostgreSQL otherwise returns rows that share a timestamp in no particular order.
		sqlq += " ORDER BY " + strings.Join(append(q.Ordering, m.Key...), ",")
	}
	if q.Limit != nil {
		sqlq += fmt.Sprintf(" LIMIT %d", *q.Limit)
	}
	rows := must(db.Query(rebind(sqlq), args...))
	defer rows.Close()
	cols := must(rows.Columns())
	var out []Rec
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			abort(err.Error())
		}
		r := m.New()
		for i, col := range cols {
			if _, ok := r[col]; ok {
				r[col] = vals[i]
			}
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		abort(err.Error())
	}
	return out
}

func (c Conn) Count(m *Model) int64 {
	var n int64
	if err := db.QueryRow("SELECT COUNT(*) FROM " + c.table(m)).Scan(&n); err != nil {
		abort(err.Error())
	}
	return n
}

func (c Conn) First(m *Model, conds ...KV) Rec {
	if l := c.Get(m, Query{Conds: conds, Limit: lim(1)}); len(l) > 0 {
		return l[0]
	}
	return nil
}
