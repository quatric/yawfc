package database

import "testing"

func TestNormalizeIPBanGame(t *testing.T) {
	for in, want := range map[string]string{"rmcj": "RMC", " RMCE ": "RMC", "ada": "ADA", "": ""} {
		if got := NormalizeIPBanGame(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}
