package database

import (
	"errors"

	"github.com/jackc/pgx/v4"
)

// PMDProfile holds the fields of pmdungeon's globalprofile table needed to verify a GPCM login for Pokemon Mystery
// Dungeon.
type PMDProfile struct {
	Challenge  string
	UserId     uint64
	Gbsr       string
	ProfileId  uint32
	UniqueNick string
	Email      string
	FirstName  string
	LastName   string
}

// LookupPMDProfile finds the profile pmdungeon's NAS login issued a token to.
func (c *Connection) LookupPMDProfile(token string) (PMDProfile, bool, error) {
	var p PMDProfile
	err := c.pool.QueryRow(c.ctx,
		`SELECT coalesce(challenge, ''), userid, gbsr, profileid, coalesce(uniquenick, ''), coalesce(email, ''),
		 coalesce(firstname, ''), coalesce(lastname, '') FROM pmdungeon.globalprofile WHERE token = $1`, token,
	).Scan(&p.Challenge, &p.UserId, &p.Gbsr, &p.ProfileId, &p.UniqueNick, &p.Email, &p.FirstName, &p.LastName)
	if errors.Is(err, pgx.ErrNoRows) {
		return PMDProfile{}, false, nil
	}
	return p, err == nil, err
}

// EnsurePMDUser creates the wwfc account of a PMD profile whose ID pmdungeon chose itself. Those IDs are random 31-bit
// numbers, so many fall in the range CreateUser reserves; the account is made directly (unless the ID is taken).
func (c *Connection) EnsurePMDUser(p PMDProfile) error {
	var exists bool
	if err := c.pool.QueryRow(c.ctx, DoesUserExist, p.UserId, p.Gbsr).Scan(&exists); err != nil || exists {
		return err
	}
	if err := c.pool.QueryRow(c.ctx, IsProfileIDInUse, p.ProfileId).Scan(&exists); err != nil || exists {
		return err
	}
	_, err := c.pool.Exec(c.ctx, InsertUserWithProfileID, p.ProfileId, p.UserId, p.Gbsr, "", []uint32{}, p.Email, p.UniqueNick)
	return err
}
