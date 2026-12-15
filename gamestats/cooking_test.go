package gamestats

import (
	"encoding/binary"
	"testing"
	"time"
)

// gameAcceptsCookingBlob ports the checks the game makes on a ranking row's data (ARM9 0x201cd00, 0x201cc28, 0x201cc64
// and 0x201e72c of the Japanese ROM).
func gameAcceptsCookingBlob(b []byte) bool {
	if len(b) != 0x27a {
		return false
	}
	w := func(i int) uint16 { return binary.LittleEndian.Uint16(b[6+2*i:]) }
	if binary.LittleEndian.Uint16(b[2:]) == 0 || binary.LittleEndian.Uint16(b[4:]) == 0 {
		return false // month and day
	}
	nonzero := false
	for i := 0; i < 314; i++ {
		if w(i) != 0 {
			nonzero = true
		}
	}
	if !nonzero {
		return false
	}
	for i := 1; i < 314; i++ {
		if w(i) > 314 {
			return false
		}
		for j := 0; j < i; j++ {
			if w(j) == w(i) {
				return false
			}
		}
	}
	return true
}

// gameDishesOfCookingBlob ports ARM9 0x2002130: the game turns each of the first 313 words into the upload index
// word-1 (0 becomes 0xFFFF, which is not a dish) and shows the dishes in that order.
func gameDishesOfCookingBlob(b []byte) (uploadIndexes []int, ok bool) {
	for i := 0; i < 313; i++ {
		w := binary.LittleEndian.Uint16(b[6+2*i:])
		if w == 0 {
			return nil, false
		}
		uploadIndexes = append(uploadIndexes, int(w)-1)
	}
	return uploadIndexes, true
}

func TestCookingRankingBlobAcceptedByGame(t *testing.T) {
	now := time.Date(2026, 12, 15, 1, 2, 3, 0, time.UTC)

	empty := cookingRankingBlob(cookingRankingOrder(nil), now)
	if !gameAcceptsCookingBlob(empty) {
		t.Errorf("empty ranking rejected: %x", empty[:16])
	}
	if _, ok := gameDishesOfCookingBlob(empty); !ok {
		t.Error("the game would show a non-dish in the ranking")
	}
	if binary.LittleEndian.Uint16(empty[6+2*5:]) != 6 {
		t.Error("with no uploads the ranking is the upload order, as 1-based values")
	}

	up := func(dishes ...int) []byte {
		u := make([]byte, 314)
		for _, d := range dishes {
			u[d] = 1
		}
		return u
	}
	order := cookingRankingOrder([][]byte{up(7, 3), up(7, 313), up(7, 3, 0), nil, make([]byte, 10)})
	if order[0] != 7 || order[1] != 0+3 || order[2] != 0 || order[3] != 313 {
		t.Errorf("order starts %v, want 7 (3 players), 3 (2), 0 (1), 313 (1)", order[:5])
	}
	b := cookingRankingBlob(order, now)
	if !gameAcceptsCookingBlob(b) || binary.LittleEndian.Uint16(b) != 2026 {
		t.Error("ranking from uploads rejected")
	}
	dishes, ok := gameDishesOfCookingBlob(b)
	if !ok || dishes[0] != 7 || dishes[1] != 3 || dishes[2] != 0 || dishes[3] != 313 && dishes[3] != 1 {
		t.Errorf("the game would show upload indexes %v first, want 7, 3, 0", dishes[:4])
	}

	bad := cookingRankingBlob(order, now)
	binary.LittleEndian.PutUint16(bad[6+2*10:], binary.LittleEndian.Uint16(bad[6+2*11:])) // a repeated dish
	if gameAcceptsCookingBlob(bad) {
		t.Error("checker accepts a repeated dish")
	}
}
