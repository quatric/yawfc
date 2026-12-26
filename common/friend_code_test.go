package common

import "testing"

func TestProfileIDFromFriendCode(t *testing.T) {
	for _, c := range []struct {
		code, game string
		pid        uint32
		ok         bool
	}{
		{"0353-5973-8868", "KDME", 1000000500, true}, // made-up profile numbers
		{"1169 6411 7493", "KDME", 1000000501, true},
		{"035359738868", "KDME", 1000000500, true},
		// A mistyped code or one from another game still decodes to an ID (so an admin acting on a reported code
		// is not refused outright), just not with a matching checksum.
		{"0353-5973-8869", "KDME", 1000000501, false}, // mistyped
		{"0353-5973-8868", "KDMV", 1000000500, false}, // another region's game
		{"0353-5973-886", "KDME", 0, false},           // not 12 digits
		{"0353-5973-886x", "KDME", 0, false},          // not all digits
		{"0000-0000-0000", "KDME", 0, false},          // zero isn't a profile ID
		{"0353-5973-8868", "", 0, false},              // no game to check against
		{"9999-9999-9999", "KDME", 0, false},          // past the range either checksum scheme can reach
	} {
		pid, ok := ProfileIDFromFriendCode(c.code, c.game)
		if ok != c.ok || pid != c.pid {
			t.Errorf("%q %q: got %d %v, want %d %v", c.code, c.game, pid, ok, c.pid, c.ok)
		}
	}

	// Every checksum type, including the one that shows its digits in reverse order.
	for _, game := range []string{"AMQE", "KDME", "RMCE", "RSBE", "HDME"} {
		for _, pid := range []uint32{1, 123456789, 999999999, 1000000500} {
			if got, ok := ProfileIDFromFriendCode(CalcFriendCodeString(pid, game), game); !ok || got != pid {
				t.Errorf("%s %d: got %d %v", game, pid, got, ok)
			}
		}
	}
}
