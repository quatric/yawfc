package qr2

import (
	"fmt"
	"net"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

func sendChallenge(conn net.PacketConn, addr net.UDPAddr, session Session, lookupAddr uint64) {
	// One series of challenges at a time, however many heartbeats ask for it.
	mutex.Lock()
	current := sessions[lookupAddr]
	if current == nil || current.challengeSending {
		mutex.Unlock()
		return
	}
	current.challengeSending = true
	mutex.Unlock()
	done := func() {
		mutex.Lock()
		defer mutex.Unlock()
		if current := sessions[lookupAddr]; current != nil {
			current.challengeSending = false
		}
	}

	challenge := session.Challenge
	if challenge == "" {
		// Generate challenge
		ip4 := addr.IP.To4()
		if ip4 == nil {
			logging.Error("QR2", "Cannot generate challenge for non-IPv4 address:", addr.String())
			done()
			return
		}
		hexIP := fmt.Sprintf("%02X%02X%02X%02X", ip4[0], ip4[1], ip4[2], ip4[3])
		hexPort := fmt.Sprintf("%04X", addr.Port)

		challenge = common.RandomString(6) + "00" + hexIP + hexPort
		mutex.Lock()
		if sessionPtr := sessions[lookupAddr]; sessionPtr != nil {
			sessionPtr.Challenge = challenge
		} else {
			mutex.Unlock()
			return
		}
		mutex.Unlock()
	}

	response := createResponseHeader(ChallengeRequest, session.SessionID)
	response = append(response, []byte(challenge)...)
	response = append(response, 0)

	go func() {
		defer done()
		for i := 0; i < 5; i++ {
			_, err := conn.WriteTo(response, &addr)

			time.Sleep(1 * time.Second)

			if err != nil {
				continue
			}

			mutex.Lock()
			session, ok := sessions[lookupAddr]
			if !ok || session.Authenticated || session.LastKeepAlive < time.Now().UTC().Unix()-60 {
				mutex.Unlock()
				return
			}
			addr = session.Addr
			mutex.Unlock()
		}
		logging.Info("QR2", "Failed to send challenge to", aurora.Cyan(addr.String()))
		mutex.Lock()
		defer mutex.Unlock()
		removeSession(lookupAddr)
	}()
}
