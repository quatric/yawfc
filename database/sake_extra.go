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
	tag, err := c.pool.Exec(c.ctx,
		`INSERT INTO sake_ratings (game_id, table_id, record_id, profile_id, rating)
		 VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`,
		gameId, tableId, recordId, profileId, int16(rating))
	if err != nil {
		return 0, 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, 0, ErrSakeAlreadyRated
	}

	err = c.pool.QueryRow(c.ctx,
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
	_, err = c.pool.Exec(c.ctx,
		`UPDATE sake_records SET fields = fields || $4
		 WHERE game_id = $1 AND table_id = $2 AND record_id = $3`,
		gameId, tableId, recordId, fields)
	return numRatings, average, err
}
