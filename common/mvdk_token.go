package common

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// MvdkActionToken signs one moderation action on one level (action "remove" or "dismiss", the game's server name,
// the level's record id) with the API secret. The Discord report message carries it in a link, so whoever may read
// that private channel can act on that level, and nothing else.
func MvdkActionToken(secret, action, game string, level int32) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("mvdk|" + action + "|" + game + "|" + strconv.Itoa(int(level))))
	return hex.EncodeToString(mac.Sum(nil))
}

func MvdkActionTokenValid(secret, action, game string, level int32, token string) bool {
	return secret != "" && hmac.Equal([]byte(MvdkActionToken(secret, action, game, level)), []byte(token))
}
