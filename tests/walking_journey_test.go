//go:build integration

package tests

// Personal Trainer: Walking's journey lists (gamestats/walking.go): month totals and planet arrivals.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestWalkingJourney -v ./tests

import (
	"os"
	"testing"
	"time"
	"wwfc/common"
	"wwfc/database"
)

func TestWalkingJourney(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	db := database.Start(common.GetConfig())
	defer db.Close()
	db.UpdateTables()
	const game = "walkingjourneytest"

	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.PutRanking(game, 100, 2, 3, 3152, nil))
	must(db.PutRanking(game, 101, 2, 3, 500000000, nil))
	must(db.PutRanking(game, 101, 2, 4, 60000000, nil))
	must(db.PutRanking(game, 102, 4, 3, 999, nil)) // EU, outside the US mask
	must(db.PutRanking(game, 100, 2, 32, 7, nil))  // not a month category

	totals, err := db.WalkingTotals(game, 2)
	must(err)
	if totals[0] != 560003152 || totals[3] != 500003152 || totals[4] != 60000000 || totals[1] != 0 {
		t.Fatalf("totals %v", totals)
	}

	arrived, start, err := db.WalkingArrivals(game, 2, 1) // past the Moon only
	must(err)
	now := uint32(time.Since(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)).Minutes())
	if arrived[0] == 0 || arrived[0] > now+1 || arrived[1] != 0 || start == 0 || start > arrived[0] {
		t.Fatalf("arrived %v start %d now %d", arrived, start, now)
	}
	again, _, err := db.WalkingArrivals(game, 2, 1) // the first arrival time is kept
	must(err)
	if again[0] != arrived[0] {
		t.Fatalf("arrival moved: %d -> %d", arrived[0], again[0])
	}
}
