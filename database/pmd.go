package database

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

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
	var challenge, uniqueNick, email, firstName, lastName *string
	err := c.pool.QueryRow(c.ctx,
		`SELECT challenge, user_id, gbsr, profile_id, unique_nick, email, firstname, lastname
		 FROM pmd_profiles WHERE token = $1`, token,
	).Scan(&challenge, &p.UserId, &p.Gbsr, &p.ProfileId, &uniqueNick, &email, &firstName, &lastName)
	if err != nil {
		return lookupPMDProfileLive(token)
	}
	if challenge != nil {
		p.Challenge = *challenge
	}
	if uniqueNick != nil {
		p.UniqueNick = *uniqueNick
	}
	if email != nil {
		p.Email = *email
	}
	if firstName != nil {
		p.FirstName = *firstName
	}
	if lastName != nil {
		p.LastName = *lastName
	}
	return p, true, nil
}

// lookupPMDProfileLive asks the running pmdungeon, which issues the tokens of new logins, about a token.
func lookupPMDProfileLive(token string) (PMDProfile, bool, error) {
	base := os.Getenv("PMD_URL")
	if base == "" {
		base = "http://10.126.200.113"
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(base + "/internal/gpprofile?token=" + url.QueryEscape(token))
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return PMDProfile{}, false, nil
	}
	defer resp.Body.Close()
	var j map[string]string
	if json.NewDecoder(resp.Body).Decode(&j) != nil {
		return PMDProfile{}, false, nil
	}
	uid, _ := strconv.ParseUint(j["userid"], 10, 64)
	pid, _ := strconv.ParseUint(j["profileid"], 10, 32)
	return PMDProfile{Challenge: j["challenge"], UserId: uid, Gbsr: j["gbsr"], ProfileId: uint32(pid),
		UniqueNick: j["uniquenick"], Email: j["email"], FirstName: j["firstname"], LastName: j["lastname"]}, true, nil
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
