package database

import (
	"strconv"

	"github.com/jackc/pgx/v4"
)

// GameStats web rankings (get.asp / get2.asp / put.asp / put2.asp). One row per player, region and category.

func (c *Connection) createRankingTable() {
	_, _ = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.gamestats_ranking (
		game_name character varying NOT NULL,
		pid bigint NOT NULL,
		region bigint NOT NULL,
		category bigint NOT NULL,
		score bigint NOT NULL,
		data bytea NOT NULL DEFAULT ''::bytea,
		updated timestamp without time zone NOT NULL DEFAULT (now() AT TIME ZONE 'utc'),
		PRIMARY KEY (game_name, pid, region, category)
	);`)
	c.createWalkingTable()
}

type RankingRow struct {
	Order   uint32
	Pid     uint32
	Score   uint32
	Region  uint32
	Updated uint32 // minutes since the row was written
	Data    []byte
}

// RankingQuery is a get request. Modes: 0 own, 1 top, 2 nearby, 3 friends, 4 nearby higher, 5 nearby lower.
type RankingQuery struct {
	Pid, Region, Category, Mode uint32
	Ascending                   bool // filter 0; the default, filter 1, ranks higher scores first
	Limit                       uint32
	UpdatedMinutes              uint32 // 0: any age
	Friends                     []uint32
}

func (c *Connection) PutRanking(game string, pid, region, category, score uint32, data []byte) error {
	if data == nil {
		data = []byte{} // a nil slice would be stored as NULL
	}
	_, err := c.pool.Exec(c.ctx, `
		INSERT INTO gamestats_ranking (game_name, pid, region, category, score, data) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (game_name, pid, region, category)
		DO UPDATE SET score = EXCLUDED.score, data = EXCLUDED.data, updated = (now() AT TIME ZONE 'utc')`,
		game, int64(pid), int64(region), int64(category), int64(score), data)
	return err
}

const rankingCols = `pid, score, region, data,
	GREATEST(0, EXTRACT(EPOCH FROM ((now() AT TIME ZONE 'utc') - updated)) / 60)::bigint`

// rankingWhere matches the game, category, a region in the mask and the age limit. $1 game, $2 region mask,
// $3 category, $4 minutes (0 for any age).
const rankingWhere = `game_name = $1 AND (region & $2) <> 0 AND category = $3
	AND ($4 = 0 OR updated >= (now() AT TIME ZONE 'utc') - make_interval(mins => $4::int))`

func (c *Connection) scanRankingRows(rows pgx.Rows) ([]RankingRow, error) {
	defer rows.Close()
	var out []RankingRow
	for rows.Next() {
		var pid, score, region, updated int64
		var data []byte
		if err := rows.Scan(&pid, &score, &region, &data, &updated); err != nil {
			return nil, err
		}
		out = append(out, RankingRow{Pid: uint32(pid), Score: uint32(score), Region: uint32(region), Updated: uint32(updated), Data: data})
	}
	return out, rows.Err()
}

// maxRankingRows bounds the row count a client can ask for.
const maxRankingRows = 1000

// GetRanking returns the total matching rows and the rows to send. For modes 2 to 5 the first row is the
// player's own (blank if they have none) with its rank in Order, and the total does not count it.
func (c *Connection) GetRanking(game string, q RankingQuery) (total uint32, rows []RankingRow, err error) {
	dir, cmp := "DESC", ">"
	if q.Ascending {
		dir, cmp = "ASC", "<"
	}
	limit := int64(q.Limit)
	if limit == 0 {
		limit = 10
	}
	limit = min(limit, maxRankingRows)
	args := []any{game, int64(q.Region), int64(q.Category), int64(q.UpdatedMinutes)}
	count := func(extra string, extraArgs ...any) (uint32, error) {
		var n int64
		err := c.pool.QueryRow(c.ctx, `SELECT COUNT(*) FROM gamestats_ranking WHERE `+rankingWhere+extra, append(args[:4:4], extraArgs...)...).Scan(&n)
		return uint32(n), err
	}
	query := func(extra, order string, extraArgs ...any) ([]RankingRow, error) {
		r, err := c.pool.Query(c.ctx, `SELECT `+rankingCols+` FROM gamestats_ranking WHERE `+rankingWhere+extra+` ORDER BY `+order, append(args[:4:4], extraArgs...)...)
		if err != nil {
			return nil, err
		}
		return c.scanRankingRows(r)
	}

	switch q.Mode {
	case 0:
		rows, err = query(" AND pid = $5", "score "+dir+" LIMIT "+itoa(limit), int64(q.Pid))
		if err == nil {
			total, err = count(" AND pid = $5", int64(q.Pid))
		}
		for i := range rows {
			rows[i].Order = uint32(i + 1)
		}
		return
	case 1:
		rows, err = query("", "score "+dir+", updated LIMIT "+itoa(limit))
		if err == nil {
			total, err = count("")
		}
		for i := range rows {
			rows[i].Order = uint32(i + 1)
		}
		return
	}

	// Nearby modes: the player's own row first.
	mine := RankingRow{Pid: q.Pid, Region: 0xFFFFFFFF}
	own, err := query(" AND pid = $5", "updated DESC LIMIT 1", int64(q.Pid))
	if err != nil {
		return 0, nil, err
	}
	if len(own) > 0 {
		mine = own[0]
	}
	better, err := count(" AND score "+cmp+" $5", int64(mine.Score))
	if err != nil {
		return 0, nil, err
	}
	mine.Order = better + 1
	mine.Updated = 0

	var others []RankingRow
	n := limit - 1
	switch q.Mode {
	case 2:
		others, err = query(" AND pid <> $5", "ABS($6 - score) LIMIT "+itoa(n), int64(q.Pid), int64(mine.Score))
		if err == nil {
			total, err = count(" AND pid <> $5", int64(q.Pid))
		}
	case 3:
		ids := make([]int64, len(q.Friends))
		for i, f := range q.Friends {
			ids[i] = int64(f)
		}
		others, err = query(" AND pid = ANY($5)", "score "+dir+" LIMIT "+itoa(n), ids)
		if err == nil {
			total, err = count(" AND pid = ANY($5)", ids)
		}
	case 4:
		others, err = query(" AND pid <> $5 AND score >= $6", "score ASC LIMIT "+itoa(n), int64(q.Pid), int64(mine.Score))
		if err == nil {
			total, err = count(" AND pid <> $5 AND score >= $6", int64(q.Pid), int64(mine.Score))
		}
	case 5:
		others, err = query(" AND pid <> $5 AND score <= $6", "score DESC LIMIT "+itoa(n), int64(q.Pid), int64(mine.Score))
		if err == nil {
			total, err = count(" AND pid <> $5 AND score <= $6", int64(q.Pid), int64(mine.Score))
		}
	default:
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	return total, append([]RankingRow{mine}, others...), nil
}

func itoa(n int64) string { return strconv.FormatInt(max(n, 0), 10) }

// GameStats root upload.asp / download.asp: one blob per player and region, handed as-is to other players
// (Animal Crossing: Wild World uses it for Blanca's face).

func (c *Connection) createStorageTable() {
	_, _ = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.gamestats_storage (
		game_name character varying NOT NULL,
		pid bigint NOT NULL,
		region bigint NOT NULL,
		data bytea NOT NULL,
		updated timestamp without time zone NOT NULL DEFAULT (now() AT TIME ZONE 'utc'),
		PRIMARY KEY (game_name, pid, region)
	);`)
}

func (c *Connection) PutStorage(game string, pid, region uint32, data []byte) error {
	_, err := c.pool.Exec(c.ctx, `
		INSERT INTO gamestats_storage (game_name, pid, region, data) VALUES ($1, $2, $3, $4)
		ON CONFLICT (game_name, pid, region) DO UPDATE SET data = EXCLUDED.data, updated = (now() AT TIME ZONE 'utc')`,
		game, int64(pid), int64(region), data)
	return err
}

// RandomStorage returns another player's blob for the same game and region, or nil if there is none.
func (c *Connection) RandomStorage(game string, pid, region uint32) ([]byte, error) {
	var data []byte
	err := c.pool.QueryRow(c.ctx, `
		SELECT data FROM gamestats_storage WHERE game_name = $1 AND pid <> $2 AND region = $3
		ORDER BY random() LIMIT 1`, game, int64(pid), int64(region)).Scan(&data)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return data, err
}
