package qr2

import "testing"

// Vectors from the AltWFC project's Python implementation of the same answer.
func TestGsChallengeResponse(t *testing.T) {
	for _, v := range []struct{ key, challenge, want string }{
		{"NQP31X", "ABCDEF00C0000201697D", "F6kgD1znolFVcdqGABG8djZPHSgA"},
		{"NQP31X", "zZ9qL200425A2C2B6A3D", "N0jv3xEfV2QtbMdA467ZaqRc9O4A"},
		{"9r3Rmy", "a1b2c300C0A80001F5E1", "FQJXUti1vMAGIAu8afQcxwns1BMA"},
	} {
		if got := gsChallengeResponse(v.key, v.challenge); got != v.want {
			t.Errorf("gsChallengeResponse(%q, %q) = %q, want %q", v.key, v.challenge, got, v.want)
		}
	}
}
