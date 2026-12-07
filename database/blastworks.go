package database

import "errors"

// Blast Works: Build, Trade, Destroy's depot, where players upload edit data and others download it (see blastworks/).

func (c *Connection) createBlastWorksTable() {
	_, _ = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.blastworks_data (
		wii character varying NOT NULL,
		token character varying NOT NULL,
		kind character varying NOT NULL DEFAULT '',
		data bytea NOT NULL,
		thumbnail bytea,
		created timestamp without time zone NOT NULL DEFAULT (now() AT TIME ZONE 'utc'),
		PRIMARY KEY (wii, token)
	);`)
}

// BlastWorksUpload is one upload from the game, kept exactly as received.
type BlastWorksUpload struct {
	Wii       string
	Token     string
	Kind      string
	Data      []byte
	Thumbnail []byte
}

// PutBlastWorks stores an upload, replacing an earlier one with the same console and token.
func (c *Connection) PutBlastWorks(u BlastWorksUpload) error {
	_, err := c.pool.Exec(c.ctx, `
		INSERT INTO blastworks_data (wii, token, kind, data, thumbnail)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (wii, token) DO UPDATE
		SET kind = EXCLUDED.kind, data = EXCLUDED.data, thumbnail = EXCLUDED.thumbnail,
			created = now() AT TIME ZONE 'utc'`, u.Wii, u.Token, u.Kind, u.Data, u.Thumbnail)
	return err
}

// ErrBlastWorksNotFound is returned by GetBlastWorks when nothing was uploaded under that console and token.
var ErrBlastWorksNotFound = errors.New("blastworks: not found")

func (c *Connection) GetBlastWorks(wii, token string) (BlastWorksUpload, error) {
	u := BlastWorksUpload{Wii: wii, Token: token}
	rows, err := c.pool.Query(c.ctx, `
		SELECT kind, data, thumbnail FROM blastworks_data WHERE wii = $1 AND token = $2`, wii, token)
	if err != nil {
		return u, err
	}
	defer rows.Close()
	if !rows.Next() {
		return u, ErrBlastWorksNotFound
	}
	err = rows.Scan(&u.Kind, &u.Data, &u.Thumbnail)
	return u, err
}
