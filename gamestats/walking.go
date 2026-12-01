package gamestats

import "wwfc/database"

// Personal Trainer: Walking (mdamiiwalkds). Each player's steps for a month go to that month's category (1-12), and
// the game shows how far everyone's steps together, at 70 cm per step, have travelled from Earth. It reads two
// top lists as data the server computes (reply handler at 0x02028d28 in the USA ARM9):
//   - category 120, exactly 26 rows: 13 64-bit step totals, all months then months 1-12; row pid 2k is the high
//     word and pid 2k+1 the low word of total k. The online screen compares total 0 with the player's own steps.
//   - category 201, exactly 7 rows: pid 0-5 are the minutes since 2000-01-01 at which the total reached the Moon,
//     Mars, Jupiter, Saturn, Uranus and Neptune (0 if not yet); pid 6 is a time the console clock must not be
//     earlier than (the game stops with an error otherwise), here the journey's start.

const (
	walkingTotalsCategory   = 120
	walkingArrivalsCategory = 201
)

// The game's own milestones (table at 0x020ea108), in steps.
var walkingPlanetSteps = [6]uint64{548570000, 111914280000, 898185710000, 1824828570000, 3887700000000, 6210671420000}

func walkingRows(game string, region, category uint32) ([]database.RankingRow, error) {
	totals, err := db.WalkingTotals(game, region)
	if err != nil {
		return nil, err
	}
	var values []uint32
	if category == walkingTotalsCategory {
		values = walkingTotalWords(totals)
	} else {
		reached := 0
		for reached < len(walkingPlanetSteps) && totals[0] >= walkingPlanetSteps[reached] {
			reached++
		}
		arrived, start, err := db.WalkingArrivals(game, region, reached)
		if err != nil {
			return nil, err
		}
		values = append(arrived[:], start)
	}
	rows := make([]database.RankingRow, len(values))
	for i, v := range values {
		rows[i] = database.RankingRow{Order: uint32(i + 1), Pid: uint32(i), Score: v, Region: region}
	}
	return rows, nil
}

// walkingTotalWords splits the 13 totals into the 26 row scores: high word, then low word.
func walkingTotalWords(totals [13]uint64) []uint32 {
	words := make([]uint32, 0, 2*len(totals))
	for _, t := range totals {
		words = append(words, uint32(t>>32), uint32(t))
	}
	return words
}
