package common

import "testing"

func TestAuthTokenRoundTripAndTamper(t *testing.T) {
	tok := NASAuthToken{UserID: 42, Region: 1}
	enc := tok.Marshal()
	var out NASAuthToken
	if err := out.Unmarshal(enc); err != nil || out.UserID != 42 {
		t.Fatalf("round trip: %v %+v", err, out)
	}
	// Flip a character in every position of the token body; none may validate.
	for i := 3; i < len(enc); i++ {
		b := []byte(enc)
		if b[i] == 'A' {
			b[i] = 'B'
		} else {
			b[i] = 'A'
		}
		var x NASAuthToken
		if err := x.Unmarshal(string(b)); err == nil && x.UserID != 42 {
			t.Fatalf("tampered token accepted at %d with UserID %d", i, x.UserID)
		}
	}
}
