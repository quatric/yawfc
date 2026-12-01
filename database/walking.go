package database

import "fmt"

// Personal Trainer: Walking's everyone's-steps journey (see gamestats/walking.go).

func (c *Connection) createWalkingTable() {
	_, _ = c.pool.Exec(c.ctx, `
	CREATE TABLE IF NOT EXISTS public.gamestats_walking_arrivals (
		game_name character varying NOT NULL,
		region bigint NOT NULL,
		planet integer NOT NULL,
		arrived timestamp without time zone NOT NULL DEFAULT (now() AT TIME ZONE 'utc'),
		PRIMARY KEY (game_name, region, planet)
	);`)
}

// WalkingTotals sums every player's month scores (categories 1-12) in the region mask: index 0 is all months.
func (c *Connection) WalkingTotals(game string, regionMask uint32) (totals [13]uint64, err error) {
	rows, err := c.pool.Query(c.ctx, `
		SELECT category, SUM(score)::bigint FROM gamestats_ranking
		WHERE game_name = $1 AND (region & $2) <> 0 AND category BETWEEN 1 AND 12 GROUP BY category`,
		game, int64(regionMask))
	if err != nil {
		return totals, err
	}
	defer rows.Close()
	for rows.Next() {
		var category, steps int64
		if err := rows.Scan(&category, &steps); err != nil {
			return totals, err
		}
		totals[category] = uint64(steps)
		totals[0] += uint64(steps)
	}
	return totals, rows.Err()
}

// WalkingArrivals records the planets the total has reached (keeping the first time) and returns, in minutes since
// 2000-01-01 UTC, each planet's arrival (0 if not reached) and the journey's start (the first month score).
func (c *Connection) WalkingArrivals(game string, regionMask uint32, reached int) (arrived [6]uint32, start uint32, err error) {
	for p := 0; p < reached && p < len(arrived); p++ {
		if _, err = c.pool.Exec(c.ctx, `INSERT INTO gamestats_walking_arrivals (game_name, region, planet) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, game, int64(regionMask), p); err != nil {
			return
		}
	}
	const minutes = `GREATEST(0, EXTRACT(EPOCH FROM (%s - TIMESTAMP '2000-01-01')) / 60)::bigint`
	rows, err := c.pool.Query(c.ctx, `SELECT planet, `+fmt.Sprintf(minutes, "arrived")+` FROM gamestats_walking_arrivals
		WHERE game_name = $1 AND region = $2`, game, int64(regionMask))
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var p, m int64
		if err = rows.Scan(&p, &m); err != nil {
			return
		}
		if p >= 0 && p < int64(len(arrived)) {
			arrived[p] = uint32(m)
		}
	}
	if err = rows.Err(); err != nil {
		return
	}
	var first *int64
	err = c.pool.QueryRow(c.ctx, `SELECT `+fmt.Sprintf(minutes, "MIN(updated)")+` FROM gamestats_ranking
		WHERE game_name = $1 AND (region & $2) <> 0 AND category BETWEEN 1 AND 12`, game, int64(regionMask)).Scan(&first)
	if first != nil {
		start = uint32(*first)
	}
	return
}
