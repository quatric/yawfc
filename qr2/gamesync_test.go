package qr2

import (
	"testing"
	"wwfc/common"
)

func TestNoteGameSyncIgnoresOtherPackets(t *testing.T) {
	common.SetGameSync("192.0.2.1")
	defer common.SetGameSync("")
	// None of these may arm the relay (or read the server's config).
	for _, p := range [][]byte{
		nil,
		{AvailableRequest, 0, 0, 0, 0},
		append([]byte{AvailableRequest, 0, 0, 0, 0}, "mariokartds\x00"...),
		append([]byte{HeartbeatRequest, 0, 0, 0, 0}, "syachi2ds\x00"...),
	} {
		noteGameSync("198.51.100.7", p)
		if common.GameSyncTarget("198.51.100.7") != "" {
			t.Fatalf("armed by %q", p)
		}
	}
}
