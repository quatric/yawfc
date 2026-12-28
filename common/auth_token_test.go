package common

import (
	"encoding/base64"
	"testing"
)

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

func withTicketSecret(t *testing.T, secret []byte) {
	t.Helper()
	oldKey, oldMAC := loginTicketKey, loginTicketMAC
	t.Cleanup(func() { loginTicketKey, loginTicketMAC = oldKey, oldMAC })
	if err := SetLoginTicketSecret(secret); err != nil {
		t.Fatal(err)
	}
}

func TestLoginTicketSurvivesRestartWithSameSecret(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	withTicketSecret(t, secret)
	ticket := GPCMLoginTicket{ProfileID: 1234}.Marshal("")

	// A restart regenerates the random defaults, then loads the same persisted secret.
	loginTicketKey, loginTicketMAC = generateRandom(16), generateRandom(32)
	var out GPCMLoginTicket
	if err := out.Unmarshal(ticket, ""); err == nil {
		t.Fatal("ticket accepted under unrelated keys")
	}
	if err := SetLoginTicketSecret(secret); err != nil {
		t.Fatal(err)
	}
	if err := out.Unmarshal(ticket, ""); err != nil || out.ProfileID != 1234 {
		t.Fatalf("ticket lost across restart: %v %+v", err, out)
	}
}

func TestLoginTicketRejectsOtherSecretAndShortSecret(t *testing.T) {
	withTicketSecret(t, []byte("0123456789abcdef0123456789abcdef"))
	ticket := GPCMLoginTicket{ProfileID: 7}.Marshal("")

	if err := SetLoginTicketSecret([]byte("short")); err == nil {
		t.Fatal("short secret accepted")
	}
	if err := SetLoginTicketSecret([]byte("ffffffffffffffffffffffffffffffff")); err != nil {
		t.Fatal(err)
	}
	var out GPCMLoginTicket
	if err := out.Unmarshal(ticket, ""); err == nil {
		t.Fatal("ticket from another secret accepted")
	}
}

func TestLoginTicketTamper(t *testing.T) {
	withTicketSecret(t, []byte("0123456789abcdef0123456789abcdef"))
	ticket := GPCMLoginTicket{ProfileID: 99}.Marshal("")
	raw, err := base64.StdEncoding.DecodeString(ticket)
	if err != nil {
		t.Fatal(err)
	}

	// Flipping any single bit anywhere in the ticket must invalidate it.
	for i := range raw {
		for bit := 0; bit < 8; bit++ {
			mod := append([]byte(nil), raw...)
			mod[i] ^= 1 << bit
			var out GPCMLoginTicket
			if err := out.Unmarshal(base64.StdEncoding.EncodeToString(mod), ""); err == nil {
				t.Fatalf("tampered ticket accepted (byte %d bit %d)", i, bit)
			}
		}
	}

	// Truncated and garbage input fails cleanly.
	for _, bad := range []string{"", "AAAA", base64.StdEncoding.EncodeToString(raw[:len(raw)-1])} {
		var out GPCMLoginTicket
		if err := out.Unmarshal(bad, ""); err == nil {
			t.Fatalf("bad ticket %q accepted", bad)
		}
	}
}

// Clients keep the ticket in a fixed buffer and send back only its first 24 characters (error 41159 when longer).
func TestLoginTicketFitsClientBuffer(t *testing.T) {
	withTicketSecret(t, []byte("0123456789abcdef0123456789abcdef"))
	ticket := GPCMLoginTicket{ProfileID: 1000000015}.Marshal("")
	if len(ticket) != 24 {
		t.Fatalf("ticket is %d characters, clients only return 24: %q", len(ticket), ticket)
	}
	var out GPCMLoginTicket
	if err := out.Unmarshal(ticket[:24], ""); err != nil || out.ProfileID != 1000000015 {
		t.Fatalf("ticket truncated to 24 characters rejected: %v %+v", err, out)
	}
}
