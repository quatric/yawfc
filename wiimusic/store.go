package wiimusic

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Store keeps the songs and the Wiis the site is friends with.
type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS wiimusic_songs (
	id serial PRIMARY KEY,
	hash char(64) NOT NULL UNIQUE,
	received timestamptz NOT NULL DEFAULT now(),
	sender char(16) NOT NULL,
	region char(1) NOT NULL,
	hidden boolean NOT NULL DEFAULT false,
	note text NOT NULL DEFAULT '',
	announced boolean NOT NULL DEFAULT false,
	clip bytea NOT NULL
);
ALTER TABLE wiimusic_songs ADD COLUMN IF NOT EXISTS post text NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS wiimusic_friends (
	number char(16) PRIMARY KEY,
	region char(1) NOT NULL DEFAULT 'E',
	requested timestamptz,
	seen timestamptz
);`

func openStore(db *sql.DB) (*Store, error) {
	_, err := db.Exec(schema)
	return &Store{db}, err
}

// Entry is a stored song ready to show.
type Entry struct {
	*clip
	ID       int
	Received time.Time
	Region   byte
	Hidden   bool
	Note     string
	Post     string // the ID of its Discord post
	File     []byte // the Yaz1 file
}

func (e *Entry) Path() string { return fmt.Sprintf("/songs/%d/", e.ID) }

// Players lists who plays, for descriptions.
func (e *Entry) Players() string {
	var l []string
	for _, p := range e.Parts {
		l = append(l, p.Player+" ("+p.Name+")")
	}
	return strings.Join(l, ", ")
}

func (e *Entry) Summary() string {
	return fmt.Sprintf("%s by %s, recorded at %s in Wii Music. Players: %s.", e.Song.Title, e.Band, e.Stage, e.Players())
}

func (s *Store) query(where string, args ...any) ([]*Entry, error) {
	rows, err := s.db.Query("SELECT id, received, region, hidden, note, post, clip FROM wiimusic_songs "+where, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []*Entry
	for rows.Next() {
		e := &Entry{}
		var region string
		if err := rows.Scan(&e.ID, &e.Received, &region, &e.Hidden, &e.Note, &e.Post, &e.File); err != nil {
			return nil, err
		}
		e.Region = region[0]
		d, err := unyaz(e.File)
		if err != nil {
			return nil, fmt.Errorf("song %d: %w", e.ID, err)
		}
		if e.clip, err = parseClip(d); err != nil {
			return nil, fmt.Errorf("song %d: %w", e.ID, err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Add stores a clip. It returns 0 for one the site already has.
func (s *Store) Add(c *clip, file []byte, sender string, region byte) (id int, err error) {
	err = s.db.QueryRow(`INSERT INTO wiimusic_songs (hash, sender, region, clip) VALUES ($1, $2, $3, $4)
		ON CONFLICT (hash) DO NOTHING RETURNING id`, c.hash, sender, string(region), file).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

func (s *Store) Hide(id int, hidden bool) error {
	_, err := s.db.Exec("UPDATE wiimusic_songs SET hidden = $2 WHERE id = $1", id, hidden)
	return err
}

func (s *Store) announced(id int, post string) error {
	_, err := s.db.Exec("UPDATE wiimusic_songs SET announced = true, post = $2 WHERE id = $1", id, post)
	return err
}

// Region is the region letter of a friend's game, and whether the site knows that Wii.
func (s *Store) Region(number string) (byte, bool) {
	var r string
	if s.db.QueryRow("SELECT region FROM wiimusic_friends WHERE number = $1", number).Scan(&r) != nil {
		return 'E', false
	}
	return r[0], true
}

func (s *Store) requested(number string) error {
	_, err := s.db.Exec(`INSERT INTO wiimusic_friends (number, requested) VALUES ($1, now())
		ON CONFLICT (number) DO UPDATE SET requested = now()`, number)
	return err
}

func (s *Store) seen(number string, region byte) error {
	_, err := s.db.Exec(`INSERT INTO wiimusic_friends (number, region, seen) VALUES ($1, $2, now())
		ON CONFLICT (number) DO UPDATE SET region = $2, seen = now()`, number, string(region))
	return err
}
