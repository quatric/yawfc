package qr2

// NATNEGPeer is a logged-in player behind one NATNEG game socket.
type NATNEGPeer struct {
	ProfileID uint32
	GameCode  string
}

// LookupNATNEGPair says who the two consoles of a NATNEG exchange are. addr1 and addr2 are the public addresses of
// their game sockets (the INITs with port type 0). It succeeds only when both belong to logged-in players with a QR2
// session and matchmaking has put them in the same group, so a stranger who sends NATNEG packets gets nothing.
func LookupNATNEGPair(addr1 string, addr2 string) (NATNEGPeer, NATNEGPeer, bool) {
	lookup1 := makeLookupAddr(addr1)
	lookup2 := makeLookupAddr(addr2)

	mutex.Lock()
	defer mutex.Unlock()

	session1 := sessions[lookup1]
	session2 := sessions[lookup2]
	if session1 == nil || session2 == nil || session1 == session2 {
		return NATNEGPeer{}, NATNEGPeer{}, false
	}
	if session1.login == nil || session2.login == nil {
		return NATNEGPeer{}, NATNEGPeer{}, false
	}
	if session1.login.ProfileID == session2.login.ProfileID {
		return NATNEGPeer{}, NATNEGPeer{}, false
	}
	if session1.groupPointer == nil || session1.groupPointer != session2.groupPointer {
		return NATNEGPeer{}, NATNEGPeer{}, false
	}

	return NATNEGPeer{ProfileID: session1.login.ProfileID, GameCode: session1.login.GameCode},
		NATNEGPeer{ProfileID: session2.login.ProfileID, GameCode: session2.login.GameCode},
		true
}
