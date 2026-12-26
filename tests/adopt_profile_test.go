//go:build integration

package tests

// Giving a profile the ID its save holds from another server (database/adopt.go).
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestAdoptProfile -v ./tests

import (
	"errors"
	"os"
	"strings"
	"testing"
	"wwfc/common"
	"wwfc/database"
)

func TestAdoptProfile(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	config := common.GetConfig()
	db := database.Start(config)
	defer db.Close()
	db.UpdateTables()

	sqlDB, err := database.OpenSQL(config)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	const (
		gsbrcd = "KDMEadopt01"
		userID = 900000000011
		oldID  = 912345678 // what the save holds
		taken  = 912345679
	)
	cleanup := func() {
		_, _ = sqlDB.Exec(`DELETE FROM sake_records WHERE owner_id IN (SELECT profile_id FROM users WHERE gsbrcd = $1)`, gsbrcd)
		_, _ = sqlDB.Exec(`DELETE FROM mario_kart_wii_sake WHERE pid IN (SELECT profile_id FROM users WHERE gsbrcd = $1)`, gsbrcd)
		_, _ = sqlDB.Exec(`DELETE FROM users WHERE gsbrcd = $1`, gsbrcd)
	}
	cleanup()
	defer cleanup()

	login := func(user uint64, pid uint32) uint32 {
		t.Helper()
		u, err := db.LoginUserToGPCM(user, gsbrcd, pid, false, 0, "192.0.2.1", "test", true)
		if err != nil {
			t.Fatal(err)
		}
		return u.ProfileId
	}
	adopt := func(pid, old uint32, code string, want error) {
		t.Helper()
		if _, _, err := db.AdoptProfileID(pid, old, code); !errors.Is(err, want) {
			t.Fatalf("adopt %d <- %d %q: got %v, want %v", pid, old, code, err, want)
		}
	}

	login(userID+1, taken)
	given := login(userID, 0) // a DS game never sends its ID
	if given < 1000000000 {
		t.Fatalf("expected an ID from this server's range, got %d", given)
	}

	adopt(given, 0, "0353-5973-886x", database.ErrWrongFriendCode) // not 12 digits
	adopt(given, 1000000001, "", database.ErrReservedProfileIDRange)
	adopt(given, taken, "", database.ErrProfileIDInUse)
	adopt(999, oldID, "", database.ErrProfileNotFound)

	// A code whose check digits were computed for another game (as Nintendo's own servers or another revival might,
	// with a different checksum) still carries the right ID, so it is used anyway rather than refused outright, but
	// the mismatch is reported back rather than hidden.
	if pid, checksumOK, err := db.AdoptProfileID(given, 0, common.CalcFriendCodeString(oldID, "AMQE")); err != nil {
		t.Fatalf("adopt with mismatched checksum: %v", err)
	} else if pid != oldID || checksumOK {
		t.Fatalf("adopt with mismatched checksum: got pid %d checksumOK %v, want %d false", pid, checksumOK, oldID)
	}
	if got := login(userID, 0); got != oldID {
		t.Fatalf("login after adopting: got %d, want %d", got, oldID)
	}

	// Once the game has stored something, its ID is the right one and stays.
	if _, err := db.InsertSakeRecord(database.SakeRecord{GameId: 2448, TableId: "tblPlayerInfo", OwnerId: oldID, Fields: map[string]database.SakeField{}}); err != nil {
		t.Fatal(err)
	}
	adopt(oldID, oldID+5, "", database.ErrProfileInUse)

	// A Mario Kart Wii ghost or time counts as stored data too, in its own table.
	second := login(userID+2, 0)
	if _, err := sqlDB.Exec(`INSERT INTO mario_kart_wii_sake (regionid, courseid, score, pid, playerinfo) VALUES (1, 0, 60000, $1, $2)`,
		second, strings.Repeat("x", 108)); err != nil {
		t.Fatal(err)
	}
	adopt(second, oldID+5, "", database.ErrProfileInUse)
}
