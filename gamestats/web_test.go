package gamestats

import (
	"encoding/binary"
	"net/url"
	"testing"
	"wwfc/common"
)

// Captured from Metal Torrent: pid 1000000006, region 255, category 10, mode 2, filter 1, limit 2.
func TestGet2Decode(t *testing.T) {
	game := &common.GameInfo{GameStatsKey: "YdHEEIVqQMSEzoMEulMY", GameStatsConstants: "00013005000010f70400000053ae1754"}
	q := url.Values{"data": {"U64Vj627R4-SEgBYc_DVB6qyZ8CJ1eIX_lwRykhEqBNzt0G8IQYm9g=="}}

	data := decodeWebData(game, q.Get("data"))
	if data == nil || binary.LittleEndian.Uint32(data[4:]) != 1000000006 || binary.LittleEndian.Uint32(data[20:]) != 2 {
		t.Fatalf("bad decode: %x", data)
	}
	if r, exact := handleGet2(game, q); len(r) != 36 || binary.LittleEndian.Uint32(r[4:]) != 1 || binary.LittleEndian.Uint32(r[16:]) != 1000000006 || binary.LittleEndian.Uint32(r) != 2 || !exact {
		t.Errorf("reply %x exact %v", r, exact)
	}

	q.Set("data", "U64Vj627R4-SEgBYc_DVB6qyZ8CJ1eIX_lwRykhEqBNzt0G8IQYm9h=")
	if decodeWebData(game, q.Get("data")) != nil {
		t.Error("corrupt data accepted")
	}
}
