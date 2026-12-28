//go:build integration

package tests

// Console friend code binding and the persisted GPCM login ticket secret (database/console_friend_code.go).
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestConsoleFriendCode -v ./tests

import (
	"os"
	"testing"
	"wwfc/common"
	"wwfc/database"
)

func TestConsoleFriendCodeBinding(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	config := common.GetConfig()
	db := database.Start(config)
	defer db.Close()
	db.UpdateTables()
	db.UpdateTables() // idempotent

	sqlDB, err := database.OpenSQL(config)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	const gsbrcd = "RMCJcfctest"
	mk := func(userID uint64, profileID uint32) database.User {
		u := database.User{
			ProfileId:  profileID,
			UserId:     userID,
			GsbrCode:   gsbrcd,
			NgDeviceId: []uint32{},
			UniqueNick: common.Base32Encode(userID) + gsbrcd,
		}
		u.Email = u.UniqueNick + "@nds"
		if err := db.CreateUser(&u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	cleanup := func() { _, _ = sqlDB.Exec(`DELETE FROM users WHERE gsbrcd = $1`, gsbrcd) }
	cleanup()
	defer cleanup()

	a := mk(900000000001, 900000001)
	b := mk(900000000002, 900000002)

	bind := func(u database.User, cfc uint64) bool {
		t.Helper()
		ok, err := db.BindConsoleFriendCode(u.ProfileId, u.UserId, u.GsbrCode, cfc)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}

	if !bind(a, 1111222233334444) {
		t.Error("first bind for an unbound account was refused")
	}
	if bind(a, 1111222233334444) {
		t.Error("rebinding the same code reported a new binding")
	}
	if bind(a, 5555666677778888) {
		t.Error("an account's existing binding was overwritten")
	}
	if bind(b, 1111222233334444) {
		t.Error("a code already bound to another account was taken over")
	}
	if !bind(b, 2222333344445555) {
		t.Error("a distinct code was refused for an unbound account")
	}
	if bind(a, 0) || bind(a, common.MaxWiiFriendCode+1) {
		t.Error("an out-of-range code was bound")
	}
	// A wrong user ID or game code must never bind another account's row.
	if bind(database.User{ProfileId: a.ProfileId, UserId: a.UserId + 1, GsbrCode: gsbrcd}, 3333444455556666) {
		t.Error("bound with a mismatched user ID")
	}
	if bind(database.User{ProfileId: b.ProfileId, UserId: b.UserId, GsbrCode: "RMCJother"}, 3333444455556666) {
		t.Error("bound with a mismatched game code")
	}

	// The unique index backs the NOT EXISTS check even if two logins race.
	if _, err := sqlDB.Exec(`UPDATE users SET console_friend_code = 1111222233334444 WHERE profile_id = $1`, b.ProfileId); err == nil {
		t.Error("the database allowed two accounts to share a console friend code")
	}
}

func TestConsoleFriendCodeLoginTicketSecretPersists(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	db := database.Start(common.GetConfig())
	defer db.Close()

	if err := db.LoadLoginTicketSecret(); err != nil {
		t.Fatal(err)
	}
	ticket := common.GPCMLoginTicket{ProfileID: 4242}.Marshal("")

	// A second load, as after a restart, reads the same stored secret.
	if err := db.LoadLoginTicketSecret(); err != nil {
		t.Fatal(err)
	}
	var out common.GPCMLoginTicket
	if err := out.Unmarshal(ticket, ""); err != nil || out.ProfileID != 4242 {
		t.Fatalf("ticket did not survive a reload: %v %+v", err, out)
	}
}
