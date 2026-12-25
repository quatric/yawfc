package gpcm

import (
	"testing"
	"wwfc/common"
)

func TestRefusedProfile(t *testing.T) {
	for name, c := range map[string]struct {
		session GameSpySession
		want    bool
	}{
		"left right after login": {GameSpySession{LoggedIn: true, UnitCode: UnitCodeDS}, true},
		"went on":                {GameSpySession{LoggedIn: true, UnitCode: UnitCodeDS, UsedProfile: true}, false},
		"never logged in":        {GameSpySession{UnitCode: UnitCodeDS}, false},
		"Mario Kart Wii":         {GameSpySession{LoggedIn: true, UnitCode: UnitCodeWii, GameCode: "RMCJ"}, true},
		"another Wii game":       {GameSpySession{LoggedIn: true, UnitCode: UnitCodeWii, GameCode: "RSBE"}, false},
	} {
		if got := c.session.refusedProfile(); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestUsesProfile(t *testing.T) {
	for command, want := range map[string]bool{"updatepro": false, "status": true, "getprofile": true} {
		if got := usesProfile(common.GameSpyCommand{Command: command}); got != want {
			t.Errorf("%s: got %v", command, got)
		}
	}
}
