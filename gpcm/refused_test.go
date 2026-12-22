package gpcm

import "testing"

func TestRefusedProfile(t *testing.T) {
	for name, c := range map[string]struct {
		session GameSpySession
		want    bool
	}{
		"left right after login": {GameSpySession{LoggedIn: true, UnitCode: UnitCodeDS}, true},
		"went on":                {GameSpySession{LoggedIn: true, UnitCode: UnitCodeDS, UsedProfile: true}, false},
		"never logged in":        {GameSpySession{UnitCode: UnitCodeDS}, false},
		"Wii":                    {GameSpySession{LoggedIn: true, UnitCode: UnitCodeWii}, false},
	} {
		if got := c.session.refusedProfile(); got != c.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}
