package pmdungeon

import (
	"strings"
)

func unificate(langorg int64, langtarget *int64) int64 {
	if langorg == 0 || (langtarget != nil && *langtarget == 0) {
		return langorg
	}
	if langtarget != nil {
		return *langtarget
	}
	return langorg
}

var escapeString = strings.NewReplacer("[", "(", "]", ")", "~", "-").Replace

// padded is (escape_string(s) + "\x00" * (n - len(s))).encode(utf-16).
func padded(s string, n int, bigEndian bool) []byte {
	return utf16Encode(escapeString(s)+strings.Repeat("\x00", max(0, n-pyLen(s))), bigEndian)
}

func teamGetData(r Rec, langtarget *int64) []byte {
	b := make([]byte, 36)
	b = splice(b, 0, 8, putBE(r.I("tid"), 8, false))
	b = splice(b, 8, 28, padded(r.S("team"), 10, false))
	b = splice(b, 28, 32, putBE(r.I("rank"), 4, false))
	b = splice(b, 32, 36, putBE(unificate(r.I("lang"), langtarget), 4, false))
	return append(b, r.B("pkmn")...)
}

func rescueGetData(r Rec, langtarget *int64, entry int64) []byte {
	b := make([]byte, 200+entry*8)
	b = splice(b, 0, 8, putBE(r.I("rid"), 8, false))
	b = splice(b, 8, 16, putBE(r.I("uid"), 8, false))
	b = splice(b, 32, 52, padded(r.S("team"), 10, false))
	b = splice(b, 52, 56, putBE(r.I("dungeon"), 4, false))
	b = splice(b, 56, 60, putBE(r.I("floor"), 4, false))
	b = splice(b, 60, 64, putBE(r.I("seed"), 4, false))
	b = splice(b, 64, 68, putBE(r.I("game"), 4, false))
	b = splice(b, 68, 72, putBE(unificate(r.I("lang"), langtarget), 4, false))
	b = splice(b, 72, 108, padded(r.S("title"), 18, true))
	b = splice(b, 108, 180, padded(r.S("message"), 36, true))
	return splice(b, 180, 188, append(putBE(entry, 4, false), putBE(entry, 4, false)...))
}

func aokGetData(r Rec, langtarget *int64) []byte {
	b := make([]byte, 260)
	b = splice(b, 0, 8, putBE(r.I("rid"), 8, false))
	b = splice(b, 8, 16, putBE(r.I("uresp"), 8, true))
	b = splice(b, 32, 40, putBE(r.I("code"), 8, true))
	b = splice(b, 56, 76, padded(r.S("team"), 10, false))
	b = splice(b, 76, 80, r.B("item"))
	b = splice(b, 80, 144, r.B("pkmn"))
	b = splice(b, 144, 148, putBE(r.I("game"), 4, false))
	b = splice(b, 148, 152, putBE(unificate(r.I("lang"), langtarget), 4, false))
	b = splice(b, 152, 188, padded(r.S("title"), 18, true))
	return splice(b, 188, 260, padded(r.S("message"), 36, true))
}

func thanksGetData(r Rec) []byte {
	b := make([]byte, 144)
	b = splice(b, 0, 8, putBE(r.I("rid"), 8, false))
	b = splice(b, 8, 16, putBE(r.I("code"), 8, true))
	b = splice(b, 32, 36, r.B("item"))
	b = splice(b, 36, 72, padded(r.S("title"), 18, true))
	return splice(b, 72, 144, padded(r.S("message"), 36, true))
}

// calcsumsimple sums little-endian u32 chunks (the last one may be short).
func calcsumSimple(b []byte) uint32 {
	var s uint32
	for i := 0; i < len(b); i += 4 {
		s += uint32(leU(sl(b, i, i+4)))
	}
	return s
}

func formatFloor(c Conn, dungeonID, floor int64) string {
	name, dir := "Unknown dungeon #"+itoa(dungeonID), int64(dirDown)
	if d := c.First(DungeonData, KV{"did", dungeonID}); d != nil {
		name, dir = pyStr(d["name"]), d.I("direction")
	}
	if dir == dirUp {
		return name + " " + itoa(floor) + "F"
	}
	return name + " B" + itoa(floor) + "F"
}

func formatRescueCode(rid int64) string {
	s := padLeftZero(rid, 12)
	return s[:4] + "-" + s[4:8] + "-" + s[8:]
}
