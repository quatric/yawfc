package gpcm

import (
	"crypto/subtle"
	"strconv"
	"time"
	"wwfc/common"
	"wwfc/logging"
	"wwfc/qr2"
)

// PMDGameName is the GameSpy "gamename" used by pelipper-test (pmdungeon),
// i.e. Pokemon Mystery Dungeon: Explorers of Sky / Gates to Infinity.
// It doesn't use the real Nintendo NAS auth token - its "authtoken" is just
// an opaque lookup key issued by its own (unmerged) NAS server, with a
// per-profile stored challenge instead of an ECDSA-signed blob. The
// challenge/proof math is otherwise identical to wwfc's own scheme, so
// generateResponse/generateProof are reused as-is.
const PMDGameName = "pokedngnwii"

// pmdLogin verifies a login against the migrated pmdungeon profile data,
// then hands off to the same user/session/QR2 machinery every other game
// uses, so friends, status and matchmaking are fully shared from here on.
func (g *GameSpySession) pmdLogin(command common.GameSpyCommand) {
	if g.LoggedIn {
		g.replyError(ErrLogin)
		return
	}
	authToken := command.OtherValues["authtoken"]
	clientChallenge := command.OtherValues["challenge"]

	if authToken == "" || clientChallenge == "" {
		g.replyError(ErrLogin)
		return
	}

	profile, found, err := db.LookupPMDProfile(authToken)
	if err != nil || !found {
		if err != nil {
			logging.Error(g.ModuleName, "PMD login: could not look up the token:", err)
		} else {
			logging.Warn(g.ModuleName, "PMD login: unknown token")
		}
		g.replyError(ErrLogin)
		return
	}

	response := generateResponse(g.Challenge, profile.Challenge, authToken, clientChallenge)
	if subtle.ConstantTimeCompare([]byte(response), []byte(command.OtherValues["response"])) != 1 {
		logging.Error(g.ModuleName, "PMD login: bad response")
		g.replyError(ErrLogin)
		return
	}

	if err := db.EnsurePMDUser(profile); err != nil {
		logging.Error(g.ModuleName, "PMD login: could not create account:", err)
		g.replyError(ErrLogin)
		return
	}

	proof := generateProof(g.Challenge, profile.Challenge, authToken, clientChallenge)

	g.GameName = PMDGameName
	g.UnitCode = UnitCodeWii

	// Check to see if a session is already open with this profile ID
	// (same dance as the standard login path, see login())
	mutex.Lock()
	otherSession, exists := sessions[profile.ProfileId]
	if exists {
		otherSession.replyError(ErrForcedDisconnect)

		for i := 0; ; i++ {
			mutex.Unlock()
			time.Sleep(300 * time.Millisecond)
			mutex.Lock()

			if _, exists = sessions[profile.ProfileId]; !exists {
				break
			}

			if i >= 20 {
				mutex.Unlock()
				logging.Error(g.ModuleName, "Failed to disconnect other session")
				g.replyError(ErrForcedDisconnect)
				return
			}
		}
	}

	if !g.performLoginWithDatabase(profile.UserId, profile.Gbsr, profile.ProfileId, false, 0, false) {
		mutex.Unlock()
		return
	}

	// performLoginWithDatabase only fills in what the standard token has;
	// pmdungeon's profile carries a bit more.
	if g.User.UniqueNick == "" {
		g.User.UniqueNick = profile.UniqueNick
	}
	g.User.Email = profile.Email
	g.User.FirstName = profile.FirstName
	g.User.LastName = profile.LastName

	g.AuthToken = authToken
	g.LoginTicket = common.GPCMLoginTicket{ProfileID: g.User.ProfileId}.Marshal(g.GameName)
	g.SessionKey = int32(common.RandInt63n(290000000) + 10000000)
	g.LoggedIn = true

	g.ModuleName = "GPCM:" + strconv.FormatInt(int64(g.User.ProfileId), 10)
	if len(g.User.GsbrCode) >= 4 {
		g.ModuleName += "/" + common.CalcFriendCodeString(g.User.ProfileId, g.User.GsbrCode[:4])
	}

	sessions[g.User.ProfileId] = g
	mutex.Unlock()

	qr2.Login(g.User.ProfileId, g.GameCode, g.InGameName, g.ConsoleFriendCode, gsbrPrefix(g.User.GsbrCode), g.RemoteAddr, false, false, g.User.Restricted)

	payload := common.CreateGameSpyMessage(common.GameSpyCommand{
		Command:      "lc",
		CommandValue: "2",
		OtherValues: map[string]string{
			"sesskey":    strconv.FormatInt(int64(g.SessionKey), 10),
			"proof":      proof,
			"userid":     strconv.FormatUint(g.User.UserId, 10),
			"profileid":  strconv.FormatUint(uint64(g.User.ProfileId), 10),
			"uniquenick": g.User.UniqueNick,
			"lt":         g.LoginTicket,
			"id":         command.OtherValues["id"],
		},
	})

	if err := common.SendPacket(ServerName, g.ConnIndex, []byte(payload)); err != nil {
		logging.Error("GPCM", "Failed to send PMD login response packet")
		return
	}

	logging.Event(
		"logged_in",
		map[string]any{
			"profile_id":   g.User.ProfileId,
			"game_name":    g.GameName,
			"in_game_name": g.InGameName,
			"ip_address":   g.RemoteAddr,
		},
	)
}
