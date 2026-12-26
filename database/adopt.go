package database

import (
	"errors"
	"wwfc/common"
	"wwfc/logging"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v4"
)

var (
	ErrProfileNotFound = errors.New("no such profile")
	ErrProfileInUse    = errors.New("profile already has data, so its game accepts the profile ID it has")
	ErrWrongFriendCode = errors.New("friend code is not a valid 12-digit code")
)

const (
	getProfileForAdoption = `SELECT gsbrcd FROM users WHERE profile_id = $1 FOR UPDATE`

	// A game that refuses its profile ID never gets as far as the servers that store these.
	profileHasData = `
	SELECT EXISTS(SELECT 1 FROM sake_records WHERE owner_id = $1::bigint)
	    OR EXISTS(SELECT 1 FROM sake_ratings WHERE profile_id = $1)
	    OR EXISTS(SELECT 1 FROM gamestats_public_data WHERE profile_id = $1)
	    OR EXISTS(SELECT 1 FROM mario_kart_wii_sake WHERE pid = $1)`

	setProfileID = `UPDATE users SET profile_id = $2 WHERE profile_id = $1`
)

// AdoptProfileID gives an account the profile ID its save already holds from another server (Nintendo's or a
// revival's). An unpatched game compares the ID it is given at login with the one in its save and stops with error
// 60000 when they differ, and it never sends its own, so somebody has to supply it: oldProfileId, or the friend code
// the game shows, which contains it. It returns the ID the account now has, and whether a friend code's check digits
// matched this game (always true when oldProfileId was given directly).
//
// Only an account with no stored data is changed. One with data belongs to a game that accepted the ID it was given,
// and changing that ID would cause the very error this repairs.
func (c *Connection) AdoptProfileID(profileId uint32, oldProfileId uint32, friendCode string) (uint32, bool, error) {
	tx, err := c.pool.Begin(c.ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(c.ctx) }()

	var gsbrcd string
	if err := tx.QueryRow(c.ctx, getProfileForAdoption, int64(profileId)).Scan(&gsbrcd); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, ErrProfileNotFound
		}
		return 0, false, err
	}

	// The check digits are read as a hint, not a requirement: a code from Nintendo's own servers or another
	// revival can be for the same ID with a different checksum, and the guards below (no stored data, ID not
	// already in use) are what keep this safe, so an admin passing on a code the player reported is given the
	// benefit of the doubt. checksumOK tells the caller to double-check the ID rather than hiding the mismatch.
	checksumOK := true
	if friendCode != "" {
		if oldProfileId, checksumOK = common.ProfileIDFromFriendCode(friendCode, gsbrcd[:min(4, len(gsbrcd))]); oldProfileId == 0 {
			return 0, false, ErrWrongFriendCode
		} else if !checksumOK {
			logging.Notice("API:admin", "Adopt profile: friend code", friendCode, "for", profileId, "doesn't check out for", gsbrcd, "- using it anyway")
		}
	}

	if oldProfileId == 0 || oldProfileId >= 1000000000 {
		return 0, false, ErrReservedProfileIDRange
	}
	if oldProfileId == profileId {
		return profileId, checksumOK, nil
	}

	var hasData bool
	if err := tx.QueryRow(c.ctx, profileHasData, int64(profileId)).Scan(&hasData); err != nil {
		return 0, false, err
	}
	if hasData {
		return 0, false, ErrProfileInUse
	}

	if _, err := tx.Exec(c.ctx, setProfileID, int64(profileId), int64(oldProfileId)); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return 0, false, ErrProfileIDInUse
		}
		return 0, false, err
	}

	return oldProfileId, checksumOK, tx.Commit(c.ctx)
}
