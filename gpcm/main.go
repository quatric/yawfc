package gpcm

import (
	"encoding/gob"
	"os"
	"slices"
	"strings"
	"wwfc/common"
	"wwfc/database"
	"wwfc/logging"
	"wwfc/qr2"

	"github.com/linkdata/deadlock"
	"github.com/logrusorgru/aurora/v3"
)

const ServerName = "gpcm"

type GameSpySession struct {
	ConnIndex           uint64
	RemoteAddr          string
	User                database.User
	ModuleName          string
	LoggedIn            bool
	DeviceAuthenticated bool
	Challenge           string
	AuthToken           string
	LoginTicket         string
	SessionKey          int32

	LoginInfoSet      bool
	GameName          string
	GameCode          string
	Region            byte
	Language          byte
	InGameName        string
	ConsoleFriendCode uint64
	DeviceId          uint32
	HostPlatform      string
	UnitCode          byte

	StatusSet      bool
	Status         string
	LocString      string
	FriendList     []uint32
	AuthFriendList []uint32
	// For syncing with local GS SDK buddy list
	RecvStatusFromList []uint32

	QR2IP          uint64
	Reservation    common.MatchCommandData
	ReservationPID uint32

	NeedsExploit bool

	// Set once the game sends anything after its login, which it only does if it accepted its profile ID.
	UsedProfile bool

	ReadBuffer  []byte
	WriteBuffer string

	BadPacketSenderID uint32
}

var (
	db database.Connection

	// I would use a sync.Map instead of the map mutex combo, but this performs better.
	sessions            = map[uint32]*GameSpySession{}
	sessionsByConnIndex = map[uint64]*GameSpySession{}
	mutex               = deadlock.Mutex{}

	allowDefaultDolphinKeys bool
)

func StartServer(reload bool) {
	qr2.SetGPErrorCallback(KickPlayer)

	// Get config
	config := common.GetConfig()

	// Start SQL
	db = database.Start(config)
	db.UpdateTables()
	if err := db.LoadLoginTicketSecret(); err != nil {
		// Without the stored secret, tickets would be invalid after the next restart. Refuse to start instead.
		panic(err)
	}

	allowDefaultDolphinKeys = config.AllowDefaultDolphinKeys

	if reload {
		err := loadState()
		if err != nil {
			logging.Error("GPCM", "Failed to load state:", err)
			os.Exit(1)
		}

		logging.Notice("GPCM", "Loaded", aurora.Cyan(len(sessions)), "sessions")
	}

	db.RegisterEvents(config, []string{
		"profile_created",
		"logged_in",
		"logged_out",
		"received_login_info",
		"device_authenticated",
		"reported_bad_packet",
		"reported_stall",
		"gpcm_returned_error",
	})
}

func Shutdown() {
	err := saveState()
	if err != nil {
		logging.Error("GPCM", "Failed to save state:", err)
	}

	db.Close()

	logging.Notice("GPCM", "Saved", aurora.Cyan(len(sessions)), "sessions")
}

func CloseConnection(index uint64) {
	mutex.Lock()
	session := sessionsByConnIndex[index]
	if session == nil {
		mutex.Unlock()
		logging.Warn("GPCM", "Cannot find session for this connection index:", aurora.Cyan(index))
		return
	}
	delete(sessionsByConnIndex, index)

	loggedIn := session.LoggedIn
	profileID := session.User.ProfileId
	qr2IP := session.QR2IP
	moduleName := session.ModuleName
	refused := session.refusedProfile()
	if loggedIn {
		session.LoggedIn = false
		delete(sessions, profileID)
	}
	mutex.Unlock()

	logging.Notice(moduleName, "Connection closed")
	if refused {
		logging.Warn(moduleName, "The game left right after its login. Its save probably holds another server's profile ID (error 60000 on the console); /api/profile/adopt can set profile", aurora.Cyan(profileID), "to that ID")
	}

	if loggedIn {
		qr2.Logout(profileID)
		if qr2IP != 0 {
			qr2.ProcessGPStatusUpdate(profileID, qr2IP, "0")
		}
		session.sendLogoutStatus()

		logging.Event("logged_out", map[string]any{
			"profile_id": profileID,
		})
	}
}

// refusedProfile reports whether a game that was logged in most likely turned down the profile ID it was given: a DS
// game, or a Mario Kart Wii without the WWFC payload (which would have sent its ID). The next thing such a game does
// after a login it accepts is send its status (a save with a profile) or look up the profile (a new save); when the ID
// differs from the one in its save, it stops there and disconnects, after at most an updatepro. A connection lost at
// that moment looks the same.
func (g *GameSpySession) refusedProfile() bool {
	comparesID := g.UnitCode == UnitCodeDS || (g.UnitCode == UnitCodeWii && strings.HasPrefix(g.GameCode, "RMC"))
	return g.LoggedIn && comparesID && !g.UsedProfile
}

// usesProfile reports whether a command shows that the game accepted its profile ID.
func usesProfile(command common.GameSpyCommand) bool {
	return command.Command != "updatepro"
}

// A console sends at most its friend list's worth of commands at once.
const maxCommandsPerPacket = 512

func NewConnection(index uint64, address string) {
	session := &GameSpySession{
		ConnIndex:      index,
		RemoteAddr:     address,
		User:           database.User{},
		ModuleName:     "GPCM:" + address,
		LoggedIn:       false,
		Challenge:      common.RandomString(10),
		StatusSet:      false,
		Status:         "",
		LocString:      "",
		FriendList:     []uint32{},
		AuthFriendList: []uint32{},
	}

	payload := common.CreateGameSpyMessage(common.GameSpyCommand{
		Command:      "lc",
		CommandValue: "1",
		OtherValues: map[string]string{
			"challenge": session.Challenge,
			"id":        "1",
		},
	})
	if err := common.SendPacket(ServerName, index, []byte(payload)); err != nil {
		logging.SendError("GPCM", "Failed to send login challenge packet:", err)
		_ = common.CloseConnection(ServerName, index)
		return
	}

	logging.Notice(session.ModuleName, "Connection established from", address)

	mutex.Lock()
	sessionsByConnIndex[index] = session
	mutex.Unlock()
}

func HandlePacket(index uint64, data []byte) {
	mutex.Lock()
	session := sessionsByConnIndex[index]
	mutex.Unlock()

	if session == nil {
		logging.Warn("GPCM", "Cannot find session for this connection index:", aurora.Cyan(index))
		_ = common.CloseConnection(ServerName, index)
		return
	}

	defer func() {
		if r := recover(); r != nil {
			logging.Error(session.ModuleName, "Panic:", r)
		}
	}()

	// Enforce maximum buffer size
	length := len(session.ReadBuffer) + len(data)
	if length > 0x4000 {
		logging.Error(session.ModuleName, "Buffer overflow")
		session.replyError(ErrParse)
		return
	}

	session.ReadBuffer = append(session.ReadBuffer, data...)

	// Packets can be received in fragments, so make sure we're at the end of a packet
	if string(session.ReadBuffer[max(0, length-7):length]) != `\final\` {
		return
	}

	builder := strings.Builder{}
	builder.Grow(length)

	// Copy one rune at a time to enforce ASCII (rather than UTF-8)
	for i := 0; i < length; i++ {
		if session.ReadBuffer[i] == 0 {
			logging.Error(session.ModuleName, "Null byte in packet")
			logging.Warn(session.ModuleName, "Raw data:", string(data))
			session.replyError(ErrParse)
			session.ReadBuffer = []byte{}
			return
		}

		builder.WriteByte(session.ReadBuffer[i])
	}

	message := builder.String()
	session.ReadBuffer = []byte{}

	commands, err := common.ParseGameSpyMessage(message)
	if err != nil {
		logging.Warn(session.ModuleName, "Error parsing message:", err.Error())
		logging.Warn(session.ModuleName, "Raw data:", message)
		session.replyError(ErrParse)
		return
	}

	if len(commands) > maxCommandsPerPacket {
		logging.Error(session.ModuleName, "Too many commands in one packet:", len(commands))
		session.replyError(ErrParse)
		return
	}

	// Commands must be handled in a certain order, not in the order supplied by the client

	commands = session.handleCommand("ka", commands, func(command common.GameSpyCommand) {
		_ = common.SendPacket(ServerName, session.ConnIndex, []byte(`\ka\\final\`))
	})
	commands = session.handleCommand("login", commands, func(command common.GameSpyCommand) {
		if command.OtherValues["gamename"] == PMDGameName {
			session.pmdLogin(command)
			return
		}
		session.login(command)
	})
	commands = session.handleCommand("wl:exlogin", commands, session.exLogin)
	commands = session.ignoreCommand("logout", commands)

	if len(commands) != 0 && !session.LoggedIn {
		logging.Error(session.ModuleName, "Attempt to run command before login:", aurora.Cyan(commands[0]))
		session.replyError(ErrNotLoggedIn)
		return
	}

	if slices.ContainsFunc(commands, usesProfile) {
		mutex.Lock()
		session.UsedProfile = true
		mutex.Unlock()
	}

	commands = session.handleCommand("wl:report", commands, session.handleWWFCReport)
	commands = session.handleCommand("updatepro", commands, session.updateProfile)
	commands = session.handleCommand("status", commands, session.setStatus)
	commands = session.handleCommand("addbuddy", commands, session.addFriend)
	commands = session.handleCommand("delbuddy", commands, session.removeFriend)
	commands = session.handleCommand("authadd", commands, session.authAddFriend)
	commands = session.handleCommand("bm", commands, session.bestieMessage)
	commands = session.handleCommand("getprofile", commands, session.getProfile)

	for _, command := range commands {
		logging.Error(session.ModuleName, "Unknown command:", aurora.Cyan(command))
	}

	if session.WriteBuffer != "" {
		data := []byte{}
		logged := false
		for c := 0; c < len(session.WriteBuffer); c++ {
			if session.WriteBuffer[c] == 0x00 {
				if !logged {
					logging.Warn(session.ModuleName, "Non-char or null byte in response packet:", session.WriteBuffer)
					logged = true
				}
				continue
			}

			data = append(data, session.WriteBuffer[c])
		}

		if err := common.SendPacket(ServerName, session.ConnIndex, data); err != nil {
			logging.Error(session.ModuleName, "Failed to send response packet:", err)
		} else {
			session.WriteBuffer = ""
		}
	}
}

func (g *GameSpySession) handleCommand(name string, commands []common.GameSpyCommand, handler func(command common.GameSpyCommand)) []common.GameSpyCommand {
	var unhandled []common.GameSpyCommand

	for _, command := range commands {
		if command.Command != name {
			unhandled = append(unhandled, command)
			continue
		}

		logging.Info(g.ModuleName, "Command:", aurora.Yellow(command.Command))
		handler(command)
	}

	return unhandled
}

func (g *GameSpySession) ignoreCommand(name string, commands []common.GameSpyCommand) []common.GameSpyCommand {
	var unhandled []common.GameSpyCommand

	for _, command := range commands {
		if command.Command != name {
			unhandled = append(unhandled, command)
		}
	}

	return unhandled
}

func saveState() error {
	file, err := os.OpenFile("state/gpcm_sessions.gob", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}

	encoder := gob.NewEncoder(file)

	mutex.Lock()
	defer mutex.Unlock()

	err = encoder.Encode(sessions)
	common.ShouldNotError(file.Close())
	return err
}

func loadState() error {
	file, err := os.Open("state/gpcm_sessions.gob")
	if err != nil {
		return err
	}

	decoder := gob.NewDecoder(file)

	mutex.Lock()
	defer mutex.Unlock()

	err = decoder.Decode(&sessions)
	common.ShouldNotError(file.Close())
	if err != nil {
		return err
	}

	for _, session := range sessions {
		sessionsByConnIndex[session.ConnIndex] = session
	}

	return nil
}
