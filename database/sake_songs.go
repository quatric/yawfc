package database

import "time"

// SakeSong is a Jam with the Band song as the site shows it. Name and Creator are still in the game's
// two-character text form; the API decodes them.
type SakeSong struct {
	ID      int32     `json:"id"`
	Name    string    `json:"name"`
	Creator string    `json:"creator"`
	Ratings int       `json:"ratings"`
	Average float64   `json:"average"`
	Created time.Time `json:"created"`
	// Official marks Nintendo's own songs, the server-owned rows (owner 0), rather than a player's upload.
	Official bool `json:"official,omitempty"`
}

// ListSakeSongs lists a game's songs from bbdx_scores. sort is "newest" or "top" (only rated songs).
func (c *Connection) ListSakeSongs(gameId int, sort string, limit, offset int) ([]SakeSong, error) {
	order, where := "t.official ASC, t.created DESC, t.id DESC", ""
	if sort == "top" {
		order, where = "t.average DESC, t.ratings DESC, t.id DESC", "WHERE t.ratings >= 1"
	}
	rows, err := c.pool.Query(c.ctx, `
		SELECT t.id, t.name, t.creator, t.ratings, t.average, t.created, t.official FROM (
			SELECT m.record_id AS id,
				COALESCE(m.fields->'song_name'->>'value', '') AS name,
				COALESCE(m.fields->'creator_name'->>'value', '') AS creator,
				CASE WHEN m.fields->'num_ratings'->>'value' ~ '^[0-9]{1,9}$' THEN (m.fields->'num_ratings'->>'value')::int ELSE 0 END AS ratings,
				CASE WHEN m.fields->'average_rating'->>'value' ~ '^[0-9]{1,3}(\.[0-9]+)?$' THEN (m.fields->'average_rating'->>'value')::float8 ELSE 0 END AS average,
				m.create_time AS created, m.owner_id = 0 AS official
			FROM sake_records m
			WHERE m.game_id = $1 AND m.table_id = 'bbdx_scores'
		) t `+where+` ORDER BY `+order+` LIMIT $2 OFFSET $3`, gameId, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	songs := []SakeSong{}
	for rows.Next() {
		var s SakeSong
		if err := rows.Scan(&s.ID, &s.Name, &s.Creator, &s.Ratings, &s.Average, &s.Created, &s.Official); err != nil {
			return nil, err
		}
		songs = append(songs, s)
	}
	return songs, rows.Err()
}

// RemoveSakeSong deletes one song with its ratings. It reports false if the song does not exist.
func (c *Connection) RemoveSakeSong(gameId int, songId int32) (bool, error) {
	tx, err := c.pool.Begin(c.ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(c.ctx)
	tag, err := tx.Exec(c.ctx, `DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'bbdx_scores' AND record_id = $2 AND owner_id <> 0`, gameId, songId)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(c.ctx, `DELETE FROM sake_ratings WHERE game_id = $1 AND table_id = 'bbdx_scores' AND record_id = $2`, gameId, songId); err != nil {
		return false, err
	}
	return true, tx.Commit(c.ctx)
}

// SakeSongName is a song's name and creator for notifications, still encoded; both are empty if it is gone.
func (c *Connection) SakeSongName(gameId int, songId int32) (name, creator string) {
	_ = c.pool.QueryRow(c.ctx, `
		SELECT COALESCE(fields->'song_name'->>'value', ''), COALESCE(fields->'creator_name'->>'value', '')
		FROM sake_records WHERE game_id = $1 AND table_id = 'bbdx_scores' AND record_id = $2`, gameId, songId).Scan(&name, &creator)
	return
}

// RenumberedSakeID is the new ID of a record that had the random ID oldID before it was renumbered.
func (c *Connection) RenumberedSakeID(gameId int, tableId string, oldID int32) (newID int32, ok bool) {
	err := c.pool.QueryRow(c.ctx, `SELECT new_id FROM sake_content_id_renumber WHERE game_id = $1 AND table_id = $2 AND old_id = $3`,
		gameId, tableId, oldID).Scan(&newID)
	return newID, err == nil
}
