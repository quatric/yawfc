package qr2

import (
	"bytes"
	"crypto/hmac"
	"encoding/base64"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// A console answers the QR2 challenge with the challenge and a NUL byte, encrypted with its game's secret key
// (GameSpy's RC4 variant, which also mixes in the plain byte) and written as base64. The challenge holds random
// characters that are only sent to the session's address, so a right answer shows that the sender receives there.

func gsChallengeResponse(secretKey, challenge string) string {
	var s [256]byte
	for i := range s {
		s[i] = byte(i)
	}
	var j byte
	for i := range s {
		j += s[i] + secretKey[i%len(secretKey)]
		s[i], s[j] = s[j], s[i]
	}

	data := []byte(challenge)
	var x, y byte
	for n, value := range data {
		x += 1 + value
		y += s[x]
		s[x], s[y] = s[y], s[x]
		data[n] ^= s[s[x]+s[y]]
	}
	return base64.StdEncoding.EncodeToString(append(data, 0))
}

// challengeAccepted reports whether a CHALLENGE packet (type, session ID, answer, NUL) authenticates a session of
// gameName. <qr2ChallengeCheck>log</qr2ChallengeCheck> accepts any answer and only logs what it would refuse.
func challengeAccepted(moduleName, gameName, challenge string, packet []byte) bool {
	reason := "wrong answer"
	if info := common.GetGameInfoByName(gameName); info == nil || info.SecretKey == "" {
		reason = "no secret key for the game"
	} else if len(packet) > 5 {
		answer, _, _ := bytes.Cut(packet[5:], []byte{0})
		if hmac.Equal(answer, []byte(gsChallengeResponse(info.SecretKey, challenge))) {
			return true
		}
	}

	logging.Warn(moduleName, "Challenge not passed for game", aurora.Cyan(gameName), ":", reason)
	return common.GetConfig().QR2ChallengeCheck == "log"
}
