// Package pkmngts relays the Generation IV Pokemon GTS (gamestats2, "pokemondpds") to another server and adds
// what that server lacks: the Wii message registration of Platinum, HeartGold and SoulSilver, and a Wii message
// when a deposited Pokemon is traded.
package pkmngts

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
)

const (
	gameKey      = "sAdeqWo3voLeC5r16DYv"
	checksumMask = 0x4a3b2c1d

	// The trainer profile that setProfile.asp carries.
	profileLen  = 100
	offAddress  = 36
	addressLen  = 56
	offNotify   = 92
	offClient   = 96
	offPassword = 98

	recordLen = 292 // result.asp's answer when a trade has brought a Pokemon
)

var errData = errors.New("pkmngts: bad request data")

// keystream XORs b with the game's generator, seeded from the checksum.
func keystream(b []byte, sum uint32) {
	state := sum&0xffff | sum<<16
	for i := range b {
		state = (state*0x45 + 0x1111) & 0x7fffffff
		b[i] ^= byte(state >> 16)
	}
}

// encodeData builds the "data" parameter: the profile ID and body, scrambled, behind their byte sum.
func encodeData(pid uint32, body []byte) string {
	out := make([]byte, 8+len(body))
	binary.LittleEndian.PutUint32(out[4:], pid)
	copy(out[8:], body)
	var sum uint32
	for _, c := range out[4:] {
		sum += uint32(c)
	}
	binary.BigEndian.PutUint32(out, sum^checksumMask)
	keystream(out[4:], sum)
	return base64.URLEncoding.EncodeToString(out)
}

func decodeData(data string) (pid uint32, body []byte, err error) {
	raw, err := base64.URLEncoding.DecodeString(data)
	if err != nil || len(raw) < 8 {
		return 0, nil, errData
	}
	sum := binary.BigEndian.Uint32(raw) ^ checksumMask
	plain := raw[4:]
	keystream(plain, sum)
	for _, c := range plain {
		sum -= uint32(c)
	}
	if sum != 0 {
		return 0, nil, errData
	}
	return binary.LittleEndian.Uint32(plain), plain[4:], nil
}

// requestHash answers the server's token challenge.
func requestHash(token string) string {
	h := sha1.Sum([]byte(gameKey + token))
	return hex.EncodeToString(h[:])
}
