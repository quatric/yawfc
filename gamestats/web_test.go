package gamestats

import (
	"encoding/base64"
	"encoding/binary"
	"net/url"
	"strconv"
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

// encodeWebData is the inverse of decodeWebData, to build requests for games nobody captured yet.
func encodeWebData(t *testing.T, game *common.GameInfo, plain []byte) string {
	t.Helper()
	var k [4]uint64
	for i := range k {
		v, err := strconv.ParseUint(game.GameStatsConstants[i*8:i*8+8], 16, 32)
		if err != nil {
			t.Fatal(err)
		}
		k[i] = v
	}
	sum := uint64(0)
	for _, b := range plain {
		sum += uint64(b)
	}
	check := uint32(sum) ^ uint32(k[3])
	seed := uint64(check^uint32(k[3])) & 0xFFFF
	seed |= seed << 16
	out := binary.BigEndian.AppendUint32(nil, check)
	for _, b := range plain {
		seed = (seed*k[0] + k[1]) % k[2]
		out = append(out, b^byte(seed>>16))
	}
	return base64.URLEncoding.EncodeToString(out)
}

// Advance Wars: Days of Ruin's calc.asp: four words after the checksum (layout still being learned).
func TestCalcRequest(t *testing.T) {
	game := &common.GameInfo{Name: "DSwars2ds", GameStatsKey: "SqjRjgtBldqjVDNShTRS", GameStatsConstants: "00032bbd000031250000010010d606b0"}
	plain := binary.LittleEndian.AppendUint32(nil, 1000000006)
	for _, w := range []uint32{1, 2, 3} {
		plain = binary.LittleEndian.AppendUint32(plain, w)
	}
	reply, ok := handleRanking(game, "/web/client/calc.asp", url.Values{"data": {encodeWebData(t, game, plain)}})
	if !ok || string(reply) != "done" {
		t.Errorf("calc reply %q ok=%v", reply, ok)
	}
	jp := &common.GameInfo{Name: "yakumods", GameStatsKey: "ZBhKXzSbvXSQPGevNtVJ", GameStatsConstants: "00015f35000076f30000000106624819"}
	reply, ok = handleRanking(jp, "/web/client/calc2.asp", url.Values{"data": {encodeWebData(t, jp, plain[:16])}})
	if !ok || string(reply) != "done" {
		t.Errorf("calc2 reply %q ok=%v", reply, ok)
	}
	if _, ok := handleRanking(game, "/web/client/calc.asp", url.Values{"data": {"AAAA"}}); ok {
		t.Error("garbage calc request accepted")
	}
}
