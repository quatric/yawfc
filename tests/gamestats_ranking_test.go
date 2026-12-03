//go:build integration

package tests

// Web ranking store behind get.asp / put.asp: put, top, nearby, friends and own modes.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestRanking -v ./tests

import (
	"os"
	"slices"
	"testing"
	"wwfc/common"
	"wwfc/database"
)

func TestRanking(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	db := database.Start(common.GetConfig())
	defer db.Close()
	db.UpdateTables()

	const game = "ranktest"
	for pid, score := range map[uint32]uint32{1: 100, 2: 300, 3: 200, 4: 400} {
		if err := db.PutRanking(game, pid, 4, 3, score, []byte{byte(pid)}); err != nil {
			t.Fatal(err)
		}
	}
	// A second put replaces the first.
	if err := db.PutRanking(game, 1, 4, 3, 250, nil); err != nil {
		t.Fatal(err)
	}

	pids := func(rows []database.RankingRow) []uint32 {
		var o []uint32
		for _, r := range rows {
			o = append(o, r.Pid)
		}
		return o
	}
	q := database.RankingQuery{Pid: 2, Region: 0xFF, Category: 3, Limit: 10}

	q.Mode = 1
	total, rows, err := db.GetRanking(game, q)
	if err != nil || total != 4 || !slices.Equal(pids(rows), []uint32{4, 2, 1, 3}) || rows[0].Order != 1 || rows[3].Order != 4 {
		t.Errorf("top: total %d rows %+v err %v", total, rows, err)
	}
	q.Ascending = true
	if _, rows, _ = db.GetRanking(game, q); !slices.Equal(pids(rows), []uint32{3, 1, 2, 4}) {
		t.Errorf("top ascending: %v", pids(rows))
	}
	q.Ascending = false

	q.Mode, q.Limit = 2, 3 // own row, then the 2 nearest scores
	total, rows, err = db.GetRanking(game, q)
	if err != nil || total != 3 || !slices.Equal(pids(rows), []uint32{2, 1, 3}) || rows[0].Order != 2 {
		t.Errorf("nearby: total %d rows %+v err %v", total, rows, err)
	}

	q.Mode, q.Friends = 3, []uint32{3, 4}
	if _, rows, _ = db.GetRanking(game, q); !slices.Equal(pids(rows), []uint32{2, 4, 3}) {
		t.Errorf("friends: %v", pids(rows))
	}

	q.Mode, q.Pid, q.Limit = 2, 99, 2 // a player with no score gets a blank own row, ranked last
	if _, rows, _ = db.GetRanking(game, q); rows[0].Pid != 99 || rows[0].Score != 0 || rows[0].Order != 5 || rows[0].Region != 0xFFFFFFFF {
		t.Errorf("blank own row: %+v", rows[0])
	}

	q.Mode, q.Pid = 0, 3
	if _, rows, _ = db.GetRanking(game, q); len(rows) != 1 || rows[0].Score != 200 || rows[0].Data[0] != 3 {
		t.Errorf("own: %+v", rows)
	}
	// Other regions and categories stay separate.
	q.Mode, q.Region = 1, 1
	if total, _, _ = db.GetRanking(game, q); total != 0 {
		t.Errorf("region 1 should be empty, got %d", total)
	}
	t.Cleanup(func() {})
}
