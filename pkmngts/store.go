package pkmngts

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v4/stdlib" // registers the "pgx" driver
)

// Record is what the relay knows about one player.
type Record struct {
	PID       uint32
	Address   string // the confirmed Wii address
	Enabled   bool   // the player asked to be told about trades
	Watching  bool   // a Pokemon may be waiting for a trade
	LastTrade string // hash of the last traded Pokemon told about or seen

	// A registration that still needs its code typed in.
	PendingAddress string
	PendingCode    int
	PendingClient  int
	PendingUntil   time.Time
	Attempts       int
}

type Store interface {
	Get(pid uint32) (Record, bool, error)
	Put(r Record) error
	// Watching lists the players to ask the upstream about.
	Watching() ([]Record, error)
}

type sqlStore struct{ db *sql.DB }

const createTable = `CREATE TABLE IF NOT EXISTS public.pokemon_gts_mail (
	profile_id bigint PRIMARY KEY,
	address text NOT NULL DEFAULT '',
	enabled boolean NOT NULL DEFAULT false,
	watching boolean NOT NULL DEFAULT false,
	last_trade text NOT NULL DEFAULT '',
	pending_address text NOT NULL DEFAULT '',
	pending_code integer NOT NULL DEFAULT 0,
	pending_client integer NOT NULL DEFAULT 0,
	pending_until timestamp with time zone NOT NULL,
	attempts integer NOT NULL DEFAULT 0
)`

const columns = `profile_id, address, enabled, watching, last_trade, pending_address, pending_code, pending_client, pending_until, attempts`

func openStore(url string) (Store, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(createTable); err != nil {
		_ = db.Close()
		return nil, err
	}
	return sqlStore{db}, nil
}

func scanRecord(row interface{ Scan(...any) error }) (Record, error) {
	var r Record
	var pid int64
	err := row.Scan(&pid, &r.Address, &r.Enabled, &r.Watching, &r.LastTrade,
		&r.PendingAddress, &r.PendingCode, &r.PendingClient, &r.PendingUntil, &r.Attempts)
	r.PID = uint32(pid)
	return r, err
}

func (s sqlStore) Get(pid uint32) (Record, bool, error) {
	r, err := scanRecord(s.db.QueryRow(`SELECT `+columns+` FROM public.pokemon_gts_mail WHERE profile_id = $1`, int64(pid)))
	if errors.Is(err, sql.ErrNoRows) {
		return Record{PID: pid}, false, nil
	}
	return r, err == nil, err
}

func (s sqlStore) Put(r Record) error {
	_, err := s.db.Exec(`INSERT INTO public.pokemon_gts_mail (`+columns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (profile_id) DO UPDATE SET address = $2, enabled = $3, watching = $4, last_trade = $5,
		pending_address = $6, pending_code = $7, pending_client = $8, pending_until = $9, attempts = $10`,
		int64(r.PID), r.Address, r.Enabled, r.Watching, r.LastTrade,
		r.PendingAddress, r.PendingCode, r.PendingClient, r.PendingUntil, r.Attempts)
	return err
}

func (s sqlStore) Watching() ([]Record, error) {
	rows, err := s.db.Query(`SELECT ` + columns + ` FROM public.pokemon_gts_mail WHERE watching AND enabled AND address <> ''`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Record
	for rows.Next() {
		r, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
