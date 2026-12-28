package qr2

import (
	"net"
	"testing"

	"gvisor.dev/gvisor/pkg/sleep"
)

func TestUnprovenSessionDoesNotTakeAProfile(t *testing.T) {
	mutex.Lock()
	oldSessions, oldSearch, oldLogins := sessions, sessionBySearchID, logins
	sessions, sessionBySearchID, logins = map[uint64]*Session{}, map[uint64]*Session{}, map[uint32]*LoginInfo{}
	logins[7] = &LoginInfo{ProfileID: 7, GPPublicIP: "1.2.3.4:5"}
	mutex.Unlock()
	defer func() {
		mutex.Lock()
		sessions, sessionBySearchID, logins = oldSessions, oldSearch, oldLogins
		mutex.Unlock()
	}()

	join := func(port int) *Session {
		addr := &net.UDPAddr{IP: net.IPv4(1, 2, 3, 4), Port: port}
		if _, ok := setSessionData("test", addr, 1, map[string]string{"dwc_pid": "7"}); !ok {
			t.Fatal("session refused")
		}
		return sessions[makeLookupAddr(addr.String())]
	}
	prove := func(s *Session) {
		mutex.Lock()
		defer mutex.Unlock()
		s.Authenticated = true
		s.claimProfile("test")
	}

	first := join(1000)
	prove(first)

	second := join(2000)
	if logins[7].session != first || len(sessions) != 2 {
		t.Fatal("an unproven session displaced the proven one")
	}

	prove(second)
	if logins[7].session != second || len(sessions) != 1 {
		t.Fatal("the proven newcomer did not take over")
	}
}

func TestRemovingAnUnprovenClaimKeepsTheHolder(t *testing.T) {
	mutex.Lock()
	defer mutex.Unlock()
	login := &LoginInfo{ProfileID: 8}
	holder := &Session{login: login}
	login.session = holder
	claimer := &Session{login: login}
	sessions[1] = claimer
	claimer.messageAckWaker = &sleep.Waker{}
	removeSession(1)
	if login.session != holder {
		t.Fatal("holder was detached")
	}
}
