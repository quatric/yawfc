package database

import (
	"encoding/json"
	"errors"
	"strconv"
)

var ErrSakeAlreadyRated = errors.New("profile has already rated this record")

// DeleteSakeRecord deletes a record owned by ownerId. It reports whether a row was removed.
func (c *Connection) DeleteSakeRecord(gameId int, tableId string, recordId int32, ownerId int32) (bool, error) {
	tag, err := c.pool.Exec(c.ctx, deleteSakeRecordQuery, gameId, tableId, recordId, ownerId)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// RateSakeRecord stores one rating per profile and refreshes the record's
// average_rating / num_ratings fields. It returns the new count and average.
func (c *Connection) RateSakeRecord(gameId int, tableId string, recordId int32, profileId int32, rating byte) (numRatings int, average float64, err error) {
	tx, err := c.pool.Begin(c.ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(c.ctx)

	tag, err := tx.Exec(c.ctx,
		`INSERT INTO sake_ratings (game_id, table_id, record_id, profile_id, rating)
		 VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
		gameId, tableId, recordId, profileId, int16(rating))
	if err != nil {
		return 0, 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, 0, ErrSakeAlreadyRated
	}

	err = tx.QueryRow(c.ctx,
		`SELECT COUNT(*), COALESCE(AVG(rating), 0)::float8 FROM sake_ratings
		 WHERE game_id = $1 AND table_id = $2 AND record_id = $3`,
		gameId, tableId, recordId).Scan(&numRatings, &average)
	if err != nil {
		return 0, 0, err
	}

	fields, err := json.Marshal(map[string]SakeField{
		"average_rating": {Type: SakeFieldTypeFloat, Value: strconv.FormatFloat(average, 'f', -1, 32)},
		"num_ratings":    {Type: SakeFieldTypeInt, Value: strconv.Itoa(numRatings)},
	})
	if err != nil {
		return 0, 0, err
	}
	if _, err = tx.Exec(c.ctx,
		`UPDATE sake_records SET fields = fields || $4
		 WHERE game_id = $1 AND table_id = $2 AND record_id = $3`,
		gameId, tableId, recordId, fields); err != nil {
		return 0, 0, err
	}
	if err = tx.Commit(c.ctx); err != nil {
		return 0, 0, err
	}
	return numRatings, average, nil
}

// GetSakeRatings returns profileId's ratings of the given records, keyed by record id.
func (c *Connection) GetSakeRatings(gameId int, tableId string, profileId int32, recordIds []int32) (map[int32]int16, error) {
	rows, err := c.pool.Query(c.ctx,
		`SELECT record_id, rating FROM sake_ratings
		 WHERE game_id = $1 AND table_id = $2 AND profile_id = $3 AND record_id = ANY($4::integer[])`,
		gameId, tableId, profileId, recordIds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int32]int16{}
	for rows.Next() {
		var id int32
		var r int16
		if err := rows.Scan(&id, &r); err != nil {
			return nil, err
		}
		out[id] = r
	}
	return out, rows.Err()
}
