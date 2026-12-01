package gamestats

import (
	"encoding/binary"
	"testing"
	"wwfc/database"
)

// The 26 packed rows decode back to the totals the way the game pairs them (0x02028d28): pid 2k+1 is the low
// word, pid 2k the high word.
func TestWalkingTotalRows(t *testing.T) {
	totals := [13]uint64{0x1_2345_6789, 7, 0, 0xFFFF_FFFF_0000_0001}
	var rows []database.RankingRow
	for i, w := range walkingTotalWords(totals) {
		rows = append(rows, database.RankingRow{Order: uint32(i + 1), Pid: uint32(i), Score: w})
	}
	msg := packRankingRows(1, uint32(len(rows)), rows)
	if n := binary.LittleEndian.Uint32(msg[4:]); n != 26 {
		t.Fatalf("%d rows", n)
	}
	var got [13]uint64
	for off, i := 12, 0; i < 26; i++ {
		pid, score := binary.LittleEndian.Uint32(msg[off+4:]), binary.LittleEndian.Uint32(msg[off+8:])
		size := binary.LittleEndian.Uint32(msg[off+20:])
		off += 24 + int(size)
		if pid%2 == 1 {
			got[(pid-1)/2] |= uint64(score)
		} else {
			got[pid/2] |= uint64(score) << 32
		}
	}
	if got != totals {
		t.Fatalf("got %x, want %x", got, totals)
	}
}
