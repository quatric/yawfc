package gamestats

import (
	"encoding/binary"
	"net/url"
	"testing"
	"wwfc/common"
)

// Personal Trainer: Cooking asks for category 2 ("Wi-Fi popular dish ranking") in mode 2. Captured request: pid
// 1000000041, region 1, category 2, mode 2, 12 bytes of mode data (ascending, 10 rows, no age limit).
func TestCookingDishRankingIsEmpty(t *testing.T) {
	game := &common.GameInfo{Name: "sekainodokods", GameStatsKey: "xUWwhTYBktJgQRtpCNTt", GameStatsConstants: "0002391d00000bf500010000259a1922"}
	var plain []byte
	for _, w := range []uint32{1000000041, 1, 2, 2, 12, 0, 10, 0} {
		plain = binary.LittleEndian.AppendUint32(plain, w)
	}
	reply, ok := handleRanking(game, "/web/client/get.asp", url.Values{"data": {encodeWebData(t, game, plain)}})
	if !ok || len(reply) != 12 || binary.LittleEndian.Uint32(reply) != 2 || binary.LittleEndian.Uint32(reply[4:]) != 0 || binary.LittleEndian.Uint32(reply[8:]) != 0 {
		t.Errorf("reply %x ok=%v, want an empty mode 2 list", reply, ok)
	}
}
