package common

import (
	"regexp"
	"strconv"
	"sync"

	wiino "github.com/RiiConnect24/wiino/golang"
)

// wiinoLock guards wiino, which decodes into package variables.
var wiinoLock sync.Mutex

// ValidWiiNumber reports whether n is a 16-digit Wii number with a correct checksum.
//
// wiino's own NWC24CheckUserID compares only 8 bits of the 10-bit checksum, letting through one wrong number in
// about 250, so n is taken apart and built again instead.
func ValidWiiNumber(n uint64) bool {
	if n == 0 || n > MaxWiiFriendCode {
		return false
	}
	wiinoLock.Lock()
	defer wiinoLock.Unlock()
	console, counter := wiino.NWC24GetHollywoodID(n), wiino.NWC24GetIDCounter(n)
	// The hardware model and area are three bits each.
	for model := range uint8(8) {
		for area := range uint8(8) {
			if wiino.NWC24MakeUserID(console, counter, model, area) == n {
				return true
			}
		}
	}
	return false
}

// A Wii's mail address, at Nintendo's domain or the one that replaced it.
var wiiAddressPattern = regexp.MustCompile(`(?i)^w(\d+)@(wii\.com|rc24\.xyz)$`)

// BadWiiAddress reports whether address is written as a Wii's mail address but holds no real Wii number. Other
// addresses, ordinary e-mail included, are not judged.
func BadWiiAddress(address string) bool {
	m := wiiAddressPattern.FindStringSubmatch(address)
	if m == nil {
		return false
	}
	n, err := strconv.ParseUint(m[1], 10, 64)
	return len(m[1]) != 16 || err != nil || !ValidWiiNumber(n)
}
