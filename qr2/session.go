package qr2

import (
	"encoding/gob"
	"maps"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/linkdata/deadlock"
	"github.com/logrusorgru/aurora/v3"
	"gvisor.dev/gvisor/pkg/sleep"
)

const (
	ClientLittleEndian = 0
	ClientBigEndian    = 1
	ClientNoEndian     = 2
)

type Session struct {
	SessionID        uint32
	SearchID         uint64
	Addr             net.UDPAddr
	Challenge        string
	Authenticated    bool
	login            *LoginInfo
	ExploitReceived  bool
	LastKeepAlive    int64
	Endianness       byte // Some fields depend on the client's endianness
	Data             map[string]string
	PacketCount      uint32
	Reservation      common.MatchCommandData
	ReservationID    uint64
	messageMutex     *deadlock.Mutex
	messageAckWaker  *sleep.Waker
	challengeSending bool
	groupPointer     *Group
	GroupName        string
}

var (
	sessions          = map[uint64]*Session{}
	sessionBySearchID = map[uint64]*Session{}
	mutex             = deadlock.Mutex{}
)

// Remove a session. Expects the global mutex to already be locked.
func removeSession(addr uint64) {
	session := sessions[addr]
	if session == nil {
		return
	}

	session.messageAckWaker.Assert()

	if session.groupPointer != nil {
		session.removeFromGroup()
	}

	if session.login != nil {
		// An unproven claim on a profile must not detach the session that holds it.
		if session.login.session == session {
			session.login.session = nil
		}
		session.login = nil
	}

	// Delete search ID lookup
	delete(sessionBySearchID, sessions[addr].SearchID)

	delete(sessions, addr)
}

// Remove session from group. Expects the global mutex to already be locked.
func (session *Session) removeFromGroup() {
	if session.groupPointer == nil {
		return
	}

	delete(session.groupPointer.players, session)

	if len(session.groupPointer.players) == 0 {
		logging.Notice("QR2", "Deleting group", aurora.Cyan(session.groupPointer.GroupName))
		delete(groups, session.groupPointer.GroupName)
		logging.Event(
			"group_deleted",
			map[string]any{
				"dwc_group_id": session.groupPointer.GroupID,
				"group_name":   session.groupPointer.GroupName,
			},
		)
	} else if session.groupPointer.server == session {
		logging.Notice("QR2", "Server down in group", aurora.Cyan(session.groupPointer.GroupName))
		session.groupPointer.findNewServer()
	}

	for player := range session.groupPointer.players {
		delete(player.Data, "+conn_"+session.Data["+joinindex"])
	}

	for field := range session.Data {
		if strings.HasPrefix(field, "+conn_") {
			delete(session.Data, field)
		}
	}

	delete(session.Data, "+localplayers")
	delete(session.Data, "+aid")

	logging.Event(
		"group_left",
		map[string]any{
			"dwc_group_id": session.groupPointer.GroupID,
			"group_name":   session.groupPointer.GroupName,
			"profile_id":   session.Data["dwc_pid"],
		},
	)

	session.groupPointer = nil
	session.GroupName = ""
}

// Update session data, creating the session if it doesn't exist. Returns a copy of the session data.
func setSessionData(moduleName string, addr net.Addr, sessionId uint32, payload map[string]string) (Session, bool) {
	newPID, newPIDValid := payload["dwc_pid"]
	delete(payload, "dwc_pid")

	lookupAddr := makeLookupAddr(addr.String())

	// Moving into performing operations on the session data, so lock the mutex
	mutex.Lock()
	defer mutex.Unlock()
	session, sessionExists := sessions[lookupAddr]

	if sessionExists && session.Addr.String() != addr.String() {
		logging.Error(moduleName, "Session IP mismatch")
		return Session{}, false
	}

	if !sessionExists {
		if sessionLimitReached(addr.(*net.UDPAddr).IP) {
			return Session{}, false
		}
		session = &Session{
			SessionID:       sessionId,
			Addr:            *addr.(*net.UDPAddr),
			Challenge:       "",
			Authenticated:   false,
			LastKeepAlive:   time.Now().UTC().Unix(),
			Endianness:      ClientNoEndian,
			Data:            payload,
			PacketCount:     0,
			Reservation:     common.MatchCommandData{},
			ReservationID:   0,
			messageMutex:    &deadlock.Mutex{},
			messageAckWaker: &sleep.Waker{},
		}
	}

	if newPIDValid && !session.setProfileID(moduleName, newPID, "") {
		return Session{}, false
	}

	if !sessionExists {
		logging.Info(moduleName, "Creating session", aurora.Cyan(sessionId).String())

		// Set search ID
		for {
			searchID := uint64(common.RandInt63n((1<<24)-1) + 1)
			if _, exists := sessionBySearchID[searchID]; !exists {
				session.SearchID = searchID
				session.Data["+searchid"] = strconv.FormatUint(searchID, 10)
				sessionBySearchID[searchID] = session
				break
			}
		}

		sessions[lookupAddr] = session
		return *session, true
	}

	// Save certain fields
	for k, v := range session.Data {
		if k[0] == '+' || k == "dwc_pid" {
			payload[k] = v
		}
	}

	session.Data = payload
	session.LastKeepAlive = time.Now().UTC().Unix()
	session.SessionID = sessionId
	return *session, true
}

const (
	maxSessions           = 10000
	maxSessionsPerAddress = 32
)

// sessionLimitReached expects the global mutex to already be locked.
func sessionLimitReached(ip net.IP) bool {
	if len(sessions) >= maxSessions {
		return true
	}
	count := 0
	for _, session := range sessions {
		if session.Addr.IP.Equal(ip) {
			count++
		}
	}
	return count >= maxSessionsPerAddress
}

// Set the session's profile ID if it doesn't already exists.
// Returns false if the profile ID is invalid.
// Expects the global mutex to already be locked.
func (session *Session) setProfileID(moduleName string, newPID string, gpcmIP string) bool {
	if oldPID, oldPIDValid := session.Data["dwc_pid"]; oldPIDValid && oldPID != "" {
		if newPID != oldPID {
			logging.Error(moduleName, "New dwc_pid mismatch: new:", aurora.Cyan(newPID), "old:", aurora.Cyan(oldPID))
			return false
		}

		return true
	}

	// Setting a new PID so validate it
	profileID, err := strconv.ParseUint(newPID, 10, 32)
	if err != nil || strconv.FormatUint(profileID, 10) != newPID {
		logging.Error(moduleName, "Invalid dwc_pid value:", aurora.Cyan(newPID))
		return false
	}

	// Check if the public IP matches the one used for the GPCM session
	var gpPublicIP string
	var loginInfo *LoginInfo
	var ok bool
	if loginInfo, ok = logins[uint32(profileID)]; ok {
		gpPublicIP = strings.Split(loginInfo.GPPublicIP, ":")[0]
	} else {
		logging.Error(moduleName, "Provided dwc_pid is not logged in:", aurora.Cyan(newPID))
		return false
	}

	// Callers without a better source use the session's own QR2 address.
	if gpcmIP == "" {
		gpcmIP = strings.Split(session.Addr.String(), ":")[0]
	}
	if gpcmIP == "" || gpcmIP != gpPublicIP {
		logging.Error(moduleName, "TCP public IP mismatch: SB:", aurora.Cyan(gpcmIP), "GP:", aurora.Cyan(gpPublicIP))
		return false
	}

	if ratingError := checkValidRating(moduleName, session.Data); ratingError != "ok" {
		profileId := loginInfo.ProfileID

		// Nothing is proven yet for an unauthenticated session, so it must not get the player kicked.
		if session.Authenticated {
			gpErrorCallback(profileId, ratingError)
		}
		return false
	}

	session.login = loginInfo

	// A session that has answered its challenge keeps the profile until the new one has answered its own.
	claimOnly := !session.Authenticated && loginInfo.session != nil && loginInfo.session != session && loginInfo.session.Authenticated

	// Constraint: only one session can exist with a given profile ID
	if loginInfo.session != nil && !claimOnly {
		logging.Notice(moduleName, "Removing outdated session", aurora.BrightCyan(loginInfo.session.Addr.String()), "with PID", aurora.Cyan(newPID))
		removeSession(makeLookupAddr(loginInfo.session.Addr.String()))
	}

	if !claimOnly {
		loginInfo.session = session
	}

	if loginInfo.DeviceAuthenticated {
		session.Data["+deviceauth"] = "1"
	} else {
		session.Data["+deviceauth"] = "0"
	}

	session.Data["+gppublicip"], _ = common.IPFormatToString(gpPublicIP)
	session.Data["+fcgameid"] = loginInfo.FriendKeyGame

	session.Data["dwc_pid"] = newPID
	logging.Notice(moduleName, "Opened session with PID", aurora.Cyan(newPID))

	return true
}

// claimProfile gives a session that has just answered its challenge the profile it claimed, in place of an older
// session. Expects the global mutex to already be locked.
func (session *Session) claimProfile(moduleName string) {
	login := session.login
	if login == nil || login.session == session || logins[login.ProfileID] != login {
		return
	}
	if old := login.session; old != nil {
		logging.Notice(moduleName, "Removing outdated session", aurora.BrightCyan(old.Addr.String()), "with PID", aurora.Cyan(login.ProfileID))
		removeSession(makeLookupAddr(old.Addr.String()))
	}
	login.session = session
}

func makeLookupAddr(addr string) uint64 {
	ip, port := common.IPFormatToInt(addr)
	return (uint64(port) << 32) | uint64(uint32(ip))
}

// Get a copy of the list of servers
func GetSessionServers() []map[string]string {
	var servers []map[string]string
	var unreachable []uint64
	currentTime := time.Now().UTC().Unix()

	mutex.Lock()
	defer mutex.Unlock()
	for sessionAddr, session := range sessions {
		// If the last keep alive was over a minute ago then consider the server unreachable
		if session.LastKeepAlive < currentTime-60 {
			// If the last keep alive was over an hour ago then remove the server
			if session.LastKeepAlive < currentTime-((60*60)*1) {
				unreachable = append(unreachable, sessionAddr)
			}
			continue
		}

		if !session.Authenticated {
			continue
		}

		servers = append(servers, maps.Clone(session.Data))
	}

	// Remove unreachable sessions
	for _, sessionAddr := range unreachable {
		logging.Notice("QR2", "Removing unreachable session", aurora.BrightCyan(sessions[sessionAddr].Addr.String()))
		removeSession(sessionAddr)
	}

	return servers
}

func GetSearchID(addr uint64) uint64 {
	mutex.Lock()
	defer mutex.Unlock()

	if session := sessions[addr]; session != nil {
		return session.SearchID
	}

	return 0
}

// OwnsSession reports whether the session at addr is logged in as profileId.
func OwnsSession(profileId uint32, addr uint64) bool {
	mutex.Lock()
	defer mutex.Unlock()

	session := sessions[addr]
	return session != nil && session.login != nil && session.login.ProfileID == profileId
}

// Save the sessions to a file. Expects the mutex to be locked.
func saveSessions() error {
	file, err := os.OpenFile("state/qr2_sessions.gob", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer func() {
		common.ShouldNotError(file.Close())
	}()

	encoder := gob.NewEncoder(file)
	return encoder.Encode(sessions)
}

// Load the sessions from a file. Expects the mutex to be locked.
func loadSessions() error {
	file, err := os.Open("state/qr2_sessions.gob")
	if err != nil {
		return err
	}
	defer func() {
		common.ShouldNotError(file.Close())
	}()

	decoder := gob.NewDecoder(file)
	err = decoder.Decode(&sessions)
	if err != nil {
		return err
	}

	for _, session := range sessions {
		if session.SearchID != 0 {
			sessionBySearchID[session.SearchID] = session
		}

		session.messageMutex = &deadlock.Mutex{}
		session.messageAckWaker = &sleep.Waker{}
		session.groupPointer = nil
		session.login = nil
	}

	return nil
}
