package gamestats

import (
	"encoding/binary"
	"net/url"
	"testing"
	"wwfc/common"
)

var testGame = &common.GameInfo{GameStatsKey: "YdHEEIVqQMSEzoMEulMY", GameStatsConstants: "00013005000010f70400000053ae1754"}

// Captured from Metal Torrent: pid 1000000006, region 255, category 10, mode 2, filter 1, limit 2.
func TestGet2Decode(t *testing.T) {
	q := url.Values{"data": {"U64Vj627R4-SEgBYc_DVB6qyZ8CJ1eIX_lwRykhEqBNzt0G8IQYm9g=="}}

	data := decodeWebData(testGame, q.Get("data"))
	if data == nil {
		t.Fatal("decode failed")
	}
	req, ok := parseWebRequest(data, true)
	if !ok || req.pid != 1000000006 || req.region != 255 || req.category != 10 || req.mode != 2 {
		t.Fatalf("bad request %+v", req)
	}
	if m := parseGetMode(req.extra); m.Ascending || m.Limit != 2 || m.UpdatedMinutes != 0 {
		t.Errorf("bad mode data %+v", m)
	}

	q.Set("data", "U64Vj627R4-SEgBYc_DVB6qyZ8CJ1eIX_lwRykhEqBNzt0G8IQYm9h=")
	if decodeWebData(testGame, q.Get("data")) != nil {
		t.Error("corrupt data accepted")
	}
}

// Captured from Personal Trainer: Walking's reference example: put.asp with region 4, category 3, score 0xc50, no data.
func TestPutRequestLayout(t *testing.T) {
	plain := []byte{0, 0, 0, 0, 0x23, 0xc7, 0x3c, 0x26, 4, 0, 0, 0, 3, 0, 0, 0, 0x50, 0x0c, 0, 0, 0, 0, 0, 0}
	req, ok := parseWebRequest(plain, false)
	if !ok || req.pid != 0x263cc723 || req.region != 4 || req.category != 3 || req.mode != 0xc50 || len(req.extra) != 0 {
		t.Fatalf("bad put request %+v", req)
	}
}

func TestPackRankingRows(t *testing.T) {
	r := packRankingRows(2, 5, nil)
	if len(r) != 12 || binary.LittleEndian.Uint32(r) != 2 || binary.LittleEndian.Uint32(r[8:]) != 5 {
		t.Errorf("empty pack %x", r)
	}
}
