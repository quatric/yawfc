package natneg

import "testing"

// Truncated packets must be dropped instead of panicking the server.
func TestShortPacketsDoNotPanic(t *testing.T) {
	session := &NATNEGSession{Open: true, Version: 3, Cookie: 1, Clients: map[byte]*NATNEGClient{}}

	for n := 0; n < 9; n++ {
		buf := make([]byte, n, 1024)
		session.handleConnectReply(nil, nil, buf, "test", 3)
		session.handleReport(nil, nil, buf, "test", 3)
	}
}
