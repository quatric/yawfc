package qr2

import (
	"net"
	"testing"
)

func TestLookupNATNEGPair(t *testing.T) {
	mutex.Lock()
	oldSessions := sessions
	sessions = map[uint64]*Session{}
	mutex.Unlock()
	defer func() {
		mutex.Lock()
		sessions = oldSessions
		mutex.Unlock()
	}()

	group := &Group{GroupID: 1}
	other := &Group{GroupID: 2}
	add := func(addr string, profileID uint32, login bool, g *Group) {
		udpAddr, err := net.ResolveUDPAddr("udp", addr)
		if err != nil {
			t.Fatal(err)
		}
		s := &Session{Addr: *udpAddr, Data: map[string]string{}, groupPointer: g}
		if login {
			s.login = &LoginInfo{ProfileID: profileID, GameCode: "ABCD"}
		}
		mutex.Lock()
		sessions[makeLookupAddr(addr)] = s
		mutex.Unlock()
	}
	add("192.0.2.1:1000", 11, true, group)
	add("192.0.2.2:2000", 22, true, group)
	add("192.0.2.3:3000", 33, true, other)
	add("192.0.2.4:4000", 44, false, group)

	a, b, ok := LookupNATNEGPair("192.0.2.1:1000", "192.0.2.2:2000")
	if !ok || a.ProfileID != 11 || b.ProfileID != 22 || a.GameCode != "ABCD" {
		t.Fatal("logged-in pair in one group not found", a, b, ok)
	}

	for name, pair := range map[string][2]string{
		"different groups":  {"192.0.2.1:1000", "192.0.2.3:3000"},
		"not logged in":     {"192.0.2.1:1000", "192.0.2.4:4000"},
		"unknown address":   {"192.0.2.1:1000", "192.0.2.9:9000"},
		"same console":      {"192.0.2.1:1000", "192.0.2.1:1000"},
		"nothing at all":    {"", ""},
		"not an IPv4 pair":  {"[2001:db8::1]:1000", "[2001:db8::2]:2000"},
		"right IP, no port": {"192.0.2.1", "192.0.2.2"},
	} {
		if _, _, ok := LookupNATNEGPair(pair[0], pair[1]); ok {
			t.Error("accepted:", name)
		}
	}
}
