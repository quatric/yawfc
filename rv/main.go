package rv

import (
	"errors"
	"fmt"
	"net"
	"wwfc/common"
	"wwfc/logging"
)

var servers []*Server

// StartServer starts the Rendez-Vous authentication and secure servers when <rendezvous><host> is set.
// shortcut: player sessions live in memory, so a backend restart drops connected players.
func StartServer(reload bool) {
	cfg := common.GetConfig()
	rc := cfg.Rendezvous
	if rc.Host == "" {
		return
	}
	authPort, securePort, key := rc.AuthPort, rc.SecurePort, rc.AccessKey
	if authPort == 0 {
		authPort = 21005
	}
	if securePort == 0 {
		securePort = 21006
	}
	if key == "" {
		key = "M5Wruj2j"
	}
	logf := func(level int, format string, a ...any) {
		switch {
		case level <= 1:
			logging.Error("RV", fmt.Sprintf(format, a...))
		case level == 2:
			logging.Info("RV", fmt.Sprintf(format, a...))
		}
	}
	svc := &Services{Players: NewPlayers(), Host: rc.Host, SecurePort: uint16(securePort), SecurePID: 2,
		Password: NetZGuestPassword, Strict: true, Logf: logf}
	expo, err := LoadExpo("rgh/expo.json")
	if err != nil {
		logging.Error("RV", "Rabbid Expo store:", err)
	} else {
		svc.Expo = expo
	}
	// Raving Rabbids: Travel in Time finds its servers through onlineconfigservice.ubi.com (HandleOnlineConfig).
	tit := &Services{Players: NewPlayers(), Host: rc.Host, SecurePort: TravelSecurePort, SecurePID: 2,
		Password: NetZGuestPassword, Login: nintendoLogin, Logf: logf}
	servers = []*Server{
		NewServer("auth", 1, uint16(authPort), key, svc, logf),
		NewServer("secure", 2, uint16(securePort), key, svc, logf),
		NewServer("tit-auth", 1, TravelAuthPort, TravelAccessKey, tit, logf),
		NewServer("tit-secure", 2, TravelSecurePort, TravelAccessKey, tit, logf),
	}
	onlineConfigURL = fmt.Sprintf("prudp:/address=%s;port=%d", rc.Host, TravelAuthPort)
	for _, s := range servers {
		if err := s.Listen(*cfg.GameSpyAddress); err != nil {
			panic(err)
		}
		go func() {
			if err := s.Serve(); err != nil && !errors.Is(err, net.ErrClosed) {
				logging.Error("RV", s.Name, "stopped:", err)
			}
		}()
		logging.Notice("RV", "Rendez-Vous", s.Name, "listening on udp", s.Port)
	}
}

func Shutdown() {
	for _, s := range servers {
		s.Close()
	}
	servers = nil
}
