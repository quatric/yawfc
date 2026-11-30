package database

// PMDProfile holds the fields from the migrated pelipper-test (pmdungeon)
// globalprofile table needed to verify a GPCM login for Pokemon Mystery
// Dungeon. The rest of that game's data (missions, rescues, Wonder Mail)
// stays in its own NAS server; this is only what GPCM needs.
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

// LookupPMDProfile finds a pmdungeon profile by its NAS-issued token.
func (c *Connection) LookupPMDProfile(token string) (PMDProfile, bool, error) {
	var p PMDProfile
	err := c.pool.QueryRow(c.ctx,
		`SELECT challenge, user_id, gbsr, profile_id, unique_nick, email, firstname, lastname
		 FROM pmd_profiles WHERE token = $1`, token,
	).Scan(&p.Challenge, &p.UserId, &p.Gbsr, &p.ProfileId, &p.UniqueNick, &p.Email, &p.FirstName, &p.LastName)
	if err != nil {
		return PMDProfile{}, false, nil
	}
	return p, true, nil
}
