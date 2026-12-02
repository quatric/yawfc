package moto

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
create table if not exists meta (k text primary key, v blob);
create table if not exists players (
	plid integer primary key autoincrement,
	userid integer not null, slot integer not null,
	call text not null default '', name text unique, pass text,
	unique (userid, slot));
create table if not exists scores (
	sid integer primary key autoincrement,
	eid integer not null, plid integer not null,
	score integer not null, time integer not null, icol integer not null, iuse integer not null,
	ghost blob, created integer not null,
	unique (eid, plid));
create table if not exists leagues (name text primary key, pass text not null);
create index if not exists scores_eid on scores (eid, score desc);
`

type Store struct {
	db  *sql.DB
	key []byte
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	// A league is a name and password that several players join. Earlier versions kept one account per name.
	if _, err := db.Exec(`alter table players add column league text`); err == nil {
		_, err = db.Exec(`insert or ignore into leagues select name, pass from players where name is not null;
			update players set league = name`)
		if err != nil {
			return nil, err
		}
	}
	s := &Store{db: db}
	// The session key survives restarts so service tokens and session ids stay valid.
	err = db.QueryRow(`select v from meta where k = 'key'`).Scan(&s.key)
	if errors.Is(err, sql.ErrNoRows) {
		s.key = make([]byte, 32)
		_, _ = rand.Read(s.key)
		_, err = db.Exec(`insert into meta (k, v) values ('key', ?)`, s.key)
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

type player struct {
	PLID       int64
	Call       string
	Name, Pass sql.NullString
}

// player returns (creating it if needed) the player for one save profile slot of one console account.
func (s *Store) player(userID uint64, slot int, call string) (*player, error) {
	_, err := s.db.Exec(`insert into players (userid, slot, call) values (?, ?, ?)
		on conflict (userid, slot) do update set call = case when excluded.call != '' then excluded.call else call end`,
		int64(userID), slot, call)
	if err != nil {
		return nil, err
	}
	p := &player{}
	err = s.db.QueryRow(`select p.plid, p.call, p.league, l.pass from players p left join leagues l on l.name = p.league where p.userid = ? and p.slot = ?`, int64(userID), slot).
		Scan(&p.PLID, &p.Call, &p.Name, &p.Pass)
	return p, err
}

func (s *Store) playerByID(plid int64) (*player, error) {
	p := &player{}
	err := s.db.QueryRow(`select p.plid, p.call, p.league, l.pass from players p left join leagues l on l.name = p.league where p.plid = ?`, plid).Scan(&p.PLID, &p.Call, &p.Name, &p.Pass)
	return p, err
}

var errTaken = errors.New("name taken")

// register creates the league (cmd 13) and puts the player in it. A league that exists is joined if the password
// matches, so asking twice is harmless.
func (s *Store) register(plid int64, name, pass string) error {
	var stored string
	err := s.db.QueryRow(`select pass from leagues where name = ?`, name).Scan(&stored)
	if err == nil && stored != pass {
		return errTaken
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if _, err = s.db.Exec(`insert or ignore into leagues (name, pass) values (?, ?)`, name, pass); err != nil {
		return err
	}
	_, err = s.db.Exec(`update players set league = ? where plid = ?`, name, plid)
	return err
}

// login joins an existing league (cmd 14); a wrong name or password reports false.
func (s *Store) login(plid int64, name, pass string) (bool, error) {
	res, err := s.db.Exec(`update players set league = ? where plid = ? and exists
		(select 1 from leagues where name = ? and pass = ?)`, name, plid, name, pass)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) logout(plid int64) error {
	_, err := s.db.Exec(`update players set league = null where plid = ?`, plid)
	return err
}

// members counts the players in a league.
func (s *Store) members(name string) (n int, err error) {
	err = s.db.QueryRow(`select count(*) from players where league = ?`, name).Scan(&n)
	return
}

type score struct {
	SID, PLID   int64
	Call        string
	Score, Time int64
	Rank        int
}

// submit keeps the player's best score for the event (higher is better). It reports whether it is a new best.
func (s *Store) submit(eid int, plid int64, sc, tm, icol, iuse int64, ghost []byte) (bool, error) {
	var old int64
	err := s.db.QueryRow(`select score from scores where eid = ? and plid = ?`, eid, plid).Scan(&old)
	if err == nil && old >= sc {
		return false, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	_, err = s.db.Exec(`insert into scores (eid, plid, score, time, icol, iuse, ghost, created) values (?, ?, ?, ?, ?, ?, ?, ?)
		on conflict (eid, plid) do update set score = excluded.score, time = excluded.time, icol = excluded.icol,
		iuse = excluded.iuse, ghost = excluded.ghost, created = excluded.created`,
		eid, plid, sc, tm, icol, iuse, ghost, time.Now().Unix())
	return err == nil, err
}

// board returns an event's scores, best first, with ranks (equal scores share a rank).
func (s *Store) board(eid int) ([]score, error) {
	rows, err := s.db.Query(`select s.sid, s.plid, p.call, s.score, s.time from scores s join players p using (plid)
		where s.eid = ? order by s.score desc, s.sid`, eid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []score
	for rows.Next() {
		var sc score
		if err := rows.Scan(&sc.SID, &sc.PLID, &sc.Call, &sc.Score, &sc.Time); err != nil {
			return nil, err
		}
		sc.Rank = len(out) + 1
		if len(out) > 0 && out[len(out)-1].Score == sc.Score {
			sc.Rank = out[len(out)-1].Rank
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *Store) ghost(sid int64) ([]byte, error) {
	var g []byte
	err := s.db.QueryRow(`select ghost from scores where sid = ?`, sid).Scan(&g)
	return g, err
}

// points: each event result is worth 100 for first down to a share for last.
func points(rank, total int) int64 {
	return int64(1 + 99*(total-rank)/max(total, 1))
}

type standing struct {
	PLID         int64
	Call         string
	Points, Time int64
	Events, Rank int
	Wins         int
}

// standings totals every player's points over all events, best first.
// shortcut: recomputed from every score on each request, keep running totals if the table gets large.
func (s *Store) standings() ([]standing, error) {
	rows, err := s.db.Query(`select s.eid, s.plid, p.call, s.score, s.time from scores s join players p using (plid)
		order by s.eid, s.score desc, s.sid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type row struct {
		eid         int
		plid        int64
		call        string
		score, time int64
	}
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.eid, &r.plid, &r.call, &r.score, &r.time); err != nil {
			return nil, err
		}
		all = append(all, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	by := map[int64]*standing{}
	for i := 0; i < len(all); {
		j := i
		for j < len(all) && all[j].eid == all[i].eid {
			j++
		}
		rank := 0
		for k := i; k < j; k++ {
			if k == i || all[k].score != all[k-1].score {
				rank = k - i + 1
			}
			st := by[all[k].plid]
			if st == nil {
				st = &standing{PLID: all[k].plid, Call: all[k].call}
				by[all[k].plid] = st
			}
			st.Points += points(rank, j-i)
			st.Time += all[k].time
			st.Events++
			if rank == 1 {
				st.Wins++
			}
		}
		i = j
	}
	out := make([]standing, 0, len(by))
	for _, st := range by {
		out = append(out, *st)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Points != out[b].Points {
			return out[a].Points > out[b].Points
		}
		return out[a].PLID < out[b].PLID
	})
	for i := range out {
		out[i].Rank = i + 1
		if i > 0 && out[i].Points == out[i-1].Points {
			out[i].Rank = out[i-1].Rank
		}
	}
	return out, nil
}
