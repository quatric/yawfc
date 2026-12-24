package database

import (
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v4"
)

// SakeLevel is the public view of a Mario vs. Donkey Kong level. It never carries the owner's profile id or the level data.
type SakeLevel struct {
	ID      int32     `json:"id"`
	Name    string    `json:"name"`
	Author  string    `json:"author"`
	Ratings int       `json:"ratings"`
	Average float64   `json:"average"`
	Created time.Time `json:"created"`
	// Official marks Nintendo's own courses, the server-owned rows (owner 0) rather than a player's level.
	Official bool `json:"official,omitempty"`
	// Preview is a drawing of the level's terrain, 32 characters per row (see MlmLevelPreview, MvdkFileLevelPreview).
	Preview string `json:"preview,omitempty"`
}

// The games whose level formats are decoded for previews: Mini-Land Mayhem keeps its level in a field, the other
// two in a file in mvdk-files.
const (
	mlmGameID  = 2999
	motmGameID = 1374 // March of the Minis (mmvdkds)
	mmaGameID  = 2448 // Minis March Again! (mvsdk25ds)
)

const (
	levelsNewest = "t.created DESC, t.id DESC"
	levelsTop    = "t.average DESC, t.ratings DESC, t.id DESC"
)

// ListSakeLevels lists a game's public levels. sort is "newest" or "top" (only rated levels).
func (c *Connection) ListSakeLevels(gameId int, sort string, limit, offset int) ([]SakeLevel, error) {
	order, where := levelsNewest, ""
	if sort == "top" {
		order, where = levelsTop, "WHERE t.ratings >= 1"
	}
	rows, err := c.pool.Query(c.ctx, `
		SELECT t.id, t.name, t.author, t.ratings, t.average, t.created, t.official, t.map_data FROM (
			SELECT m.record_id AS id,
				COALESCE(m.fields->'map_name'->>'value', '') AS name,
				COALESCE(m.fields->'author_name'->>'value', p.fields->'player_name'->>'value', '') AS author,
				CASE WHEN m.fields->'num_ratings'->>'value' ~ '^[0-9]{1,9}$' THEN (m.fields->'num_ratings'->>'value')::int ELSE 0 END AS ratings,
				CASE WHEN m.fields->'average_rating'->>'value' ~ '^[0-9]{1,3}(\.[0-9]+)?$' THEN (m.fields->'average_rating'->>'value')::float8 ELSE 0 END AS average,
				m.create_time AS created, m.owner_id = 0 AS official,
				COALESCE(m.fields->'map_data'->>'value', m.fields->'mapid'->>'value', '') AS map_data
			FROM sake_records m
			LEFT JOIN sake_records p ON p.game_id = m.game_id AND p.table_id = 'tblPlayerInfo' AND p.owner_id = m.owner_id
			WHERE m.game_id = $1 AND m.table_id = 'tblMapInfo'
			  AND COALESCE(m.fields->'private'->>'value', '0') NOT IN ('1', 'true')
		) t `+where+` ORDER BY `+order+` LIMIT $2 OFFSET $3`, gameId, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	levels := []SakeLevel{}
	for rows.Next() {
		var l SakeLevel
		var mapData string
		if err := rows.Scan(&l.ID, &l.Name, &l.Author, &l.Ratings, &l.Average, &l.Created, &l.Official, &mapData); err != nil {
			return nil, err
		}
		switch gameId {
		case mlmGameID:
			l.Preview = MlmLevelPreview(mapData)
		case motmGameID, mmaGameID:
			l.Preview = MvdkFileLevelPreview(mapData)
		}
		levels = append(levels, l)
	}
	return levels, rows.Err()
}

// SakeLevelData returns one public level as the game stores it, or nil if there is no such level: March of the Minis
// keeps a file in mvdk-files, Mini-Land Mayhem a field. Minis March Again is not played in the browser (DSi only).
func (c *Connection) SakeLevelData(gameId int, levelId int32) ([]byte, error) {
	if gameId != motmGameID && gameId != mlmGameID {
		return nil, nil
	}
	var value string
	err := c.pool.QueryRow(c.ctx, `
		SELECT COALESCE(fields->'map_data'->>'value', fields->'mapid'->>'value', '') FROM sake_records
		WHERE game_id = $1 AND table_id = 'tblMapInfo' AND record_id = $2
		  AND COALESCE(fields->'private'->>'value', '0') NOT IN ('1', 'true')`, gameId, levelId).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if gameId == mlmGameID {
		return mlmLevelData(value), nil
	}
	return readMvdkFile(value), nil
}

// SakeReport is every report filed against one level, for the admin panel.
type SakeReport struct {
	GameID    int       `json:"game_id"`
	LevelID   int64     `json:"level_id"`
	Reports   int       `json:"reports"`
	Reporters int       `json:"reporters"`
	First     time.Time `json:"first"`
	Last      time.Time `json:"last"`
	Exists    bool      `json:"exists"`
	Name      string    `json:"name"`
	Author    string    `json:"author"`
}

// ListSakeReports groups the tblOffensiveMap rows of the given games by reported level, most reported first.
func (c *Connection) ListSakeReports(gameIds []int) ([]SakeReport, error) {
	rows, err := c.pool.Query(c.ctx, `
		WITH r AS (
			SELECT game_id, (fields->'offensiveid'->>'value')::bigint AS lid, COUNT(*) AS n, COUNT(DISTINCT owner_id) AS who,
				MIN(create_time) AS first, MAX(create_time) AS last
			FROM sake_records
			WHERE table_id = 'tblOffensiveMap' AND game_id = ANY($1) AND fields->'offensiveid'->>'value' ~ '^[0-9]{1,10}$'
			GROUP BY 1, 2)
		SELECT r.game_id, r.lid, r.n, r.who, r.first, r.last, m.record_id IS NOT NULL,
			COALESCE(m.fields->'map_name'->>'value', ''),
			COALESCE(m.fields->'author_name'->>'value', p.fields->'player_name'->>'value', '')
		FROM r
		LEFT JOIN sake_records m ON m.game_id = r.game_id AND m.table_id = 'tblMapInfo' AND m.record_id = r.lid
		LEFT JOIN sake_records p ON p.game_id = r.game_id AND p.table_id = 'tblPlayerInfo' AND p.owner_id = m.owner_id
		ORDER BY r.n DESC, r.last DESC`, gameIds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reports := []SakeReport{}
	for rows.Next() {
		var r SakeReport
		if err := rows.Scan(&r.GameID, &r.LevelID, &r.Reports, &r.Reporters, &r.First, &r.Last, &r.Exists, &r.Name, &r.Author); err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

// RemoveSakeLevel deletes one level with its ratings, its approval row and every report filed against it,
// in one transaction. It reports whether anything was removed: a level already gone (say, deleted by its
// author) still has its leftover reports cleared. The author's other records are untouched.
func (c *Connection) RemoveSakeLevel(gameId int, levelId int32) (bool, error) {
	tx, err := c.pool.Begin(c.ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(c.ctx)

	var approval *string
	err = tx.QueryRow(c.ctx,
		`SELECT fields->'approval_recordid'->>'value' FROM sake_records
		 WHERE game_id = $1 AND table_id = 'tblMapInfo' AND record_id = $2 FOR UPDATE`, gameId, levelId).Scan(&approval)
	if errors.Is(err, pgx.ErrNoRows) {
		tag, err := tx.Exec(c.ctx, `DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'tblOffensiveMap' AND fields->'offensiveid'->>'value' = $2`,
			gameId, strconv.Itoa(int(levelId)))
		if err != nil {
			return false, err
		}
		return tag.RowsAffected() > 0, tx.Commit(c.ctx)
	}
	if err != nil {
		return false, err
	}

	type stmt struct {
		sql  string
		args []any
	}
	level := strconv.Itoa(int(levelId))
	stmts := []stmt{
		{`DELETE FROM sake_ratings WHERE game_id = $1 AND table_id = 'tblMapInfo' AND record_id = $2`, []any{gameId, levelId}},
		{`DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'tblOffensiveMap' AND fields->'offensiveid'->>'value' = $2`, []any{gameId, level}},
	}
	if approval != nil {
		// Mini-Land Mayhem keeps a tblApproval row per level; the other games have none or a view.
		stmts = append(stmts, stmt{`DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'tblApproval' AND record_id::text = $2`, []any{gameId, *approval}})
	}
	stmts = append(stmts, stmt{`DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'tblMapInfo' AND record_id = $2`, []any{gameId, levelId}})

	for _, s := range stmts {
		if _, err := tx.Exec(c.ctx, s.sql, s.args...); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(c.ctx)
}

// SakeLevelInfo returns a level's name and author for notifications; both are empty if the level is gone.
func (c *Connection) SakeLevelInfo(gameId int, levelId int32) (name, author string) {
	_ = c.pool.QueryRow(c.ctx, `
		SELECT COALESCE(m.fields->'map_name'->>'value', ''),
		       COALESCE(m.fields->'author_name'->>'value', p.fields->'player_name'->>'value', '')
		FROM sake_records m
		LEFT JOIN sake_records p ON p.game_id = m.game_id AND p.table_id = 'tblPlayerInfo' AND p.owner_id = m.owner_id
		WHERE m.game_id = $1 AND m.table_id = 'tblMapInfo' AND m.record_id = $2`, gameId, levelId).Scan(&name, &author)
	return
}

// DismissSakeReports deletes every report filed against a level and leaves the level alone.
func (c *Connection) DismissSakeReports(gameId int, levelId int32) (int64, error) {
	tag, err := c.pool.Exec(c.ctx, `DELETE FROM sake_records WHERE game_id = $1 AND table_id = 'tblOffensiveMap' AND fields->'offensiveid'->>'value' = $2`,
		gameId, strconv.Itoa(int(levelId)))
	return tag.RowsAffected(), err
}
