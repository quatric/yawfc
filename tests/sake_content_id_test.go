//go:build integration

package tests

// Player-made levels and songs get counted IDs (database/sake.go).
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestSakeContentIDs -v ./tests

import (
	"os"
	"testing"
	"wwfc/common"
	"wwfc/database"
)

func TestSakeContentIDsCountUp(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	db := database.Start(common.GetConfig())
	defer db.Close()
	db.UpdateTables()
	db.UpdateTables() // a restart must not reset the counter or fail

	const game, owner = 999001, 999001
	var made []database.SakeRecord
	defer func() {
		for _, r := range made {
			_, _ = db.DeleteSakeRecord(r.GameId, r.TableId, r.RecordId, r.OwnerId)
		}
	}()
	insert := func(table string) int32 {
		t.Helper()
		r := database.SakeRecord{GameId: game, TableId: table, OwnerId: owner, Fields: map[string]database.SakeField{}}
		id, err := db.InsertSakeRecord(r)
		if err != nil {
			t.Fatal(err)
		}
		r.RecordId = id
		made = append(made, r)
		return id
	}

	sqlDB, err := database.OpenSQL(common.GetConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if _, err := sqlDB.Exec(`INSERT INTO sake_content_id_renumber VALUES (999001, 'bbdx_scores', 987654321, 100001)`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = sqlDB.Exec(`DELETE FROM sake_content_id_renumber WHERE game_id = 999001`) }()
	if id, ok := db.RenumberedSakeID(game, "bbdx_scores", 987654321); !ok || id != 100001 {
		t.Fatalf("renumbered ID: got %d, %v", id, ok)
	}
	if _, ok := db.RenumberedSakeID(game, "bbdx_scores", 5); ok {
		t.Fatal("an ID that was never changed has a new one")
	}

	first := insert("tblMapInfo")
	if first < 100001 || first > 999999 {
		t.Fatalf("level ID %d is not six digits", first)
	}
	if next := insert("tblMapInfo"); next != first+1 {
		t.Fatalf("second level got %d after %d", next, first)
	}
	if song := insert("bbdx_scores"); song != first+2 {
		t.Fatalf("song got %d after %d", song, first+1)
	}
	// Other records keep random IDs and do not use up the counter.
	insert("tblContestInfo")
	if next := insert("tblMapInfo"); next != first+3 {
		t.Fatalf("level after another table got %d, want %d", next, first+3)
	}
}
