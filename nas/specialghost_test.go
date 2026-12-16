package nas

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func setBits(buf []byte, start, n int, val uint32) {
	for i := 0; i < n; i++ {
		p := start + i
		mask := byte(0x80 >> (p % 8))
		if val>>(n-1-i)&1 != 0 {
			buf[p/8] |= mask
		} else {
			buf[p/8] &^= mask
		}
	}
}

// testRKG builds a raw RKG: a ghost of min:sec.ms on track, with a Mii whose CRC-16 is right and a few inputs.
func testRKG(minutes, seconds, millis, track uint32) []byte {
	raw := make([]byte, rkgHeaderSize+8+6)
	copy(raw, "RKGD")
	setBits(raw, 32, 7, minutes)
	setBits(raw, 39, 7, seconds)
	setBits(raw, 46, 10, millis)
	setBits(raw, 56, 6, track)
	binary.BigEndian.PutUint16(raw[0x0E:], 8+6)
	for i := 0x3C; i < 0x86; i++ {
		raw[i] = byte(i * 7)
	}
	binary.BigEndian.PutUint16(raw[0x86:], crc16XModem(raw[0x3C:0x86]))
	binary.BigEndian.PutUint16(raw[rkgHeaderSize:], 1) // one face, one direction, one trick input
	binary.BigEndian.PutUint16(raw[rkgHeaderSize+2:], 1)
	binary.BigEndian.PutUint16(raw[rkgHeaderSize+4:], 1)
	copy(raw[rkgHeaderSize+8:], []byte{1, 60, 0x77, 30, 0x10, 5})
	return raw
}

// yazLiteral wraps data in a Yaz1 stream that only uses literals.
func yazLiteral(data []byte) []byte {
	out := append([]byte("Yaz1"), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	binary.BigEndian.PutUint32(out[4:], uint32(len(data)))
	for i := 0; i < len(data); i += 8 {
		end := min(i+8, len(data))
		out = append(out, 0xFF)
		out = append(out, data[i:end]...)
	}
	return out
}

// compressRKG is raw with its inputs replaced by a length-prefixed Yaz1 stream and the compressed flag set.
func compressRKG(raw []byte) []byte {
	z := yazLiteral(raw[rkgHeaderSize:])
	for len(z)%4 != 0 {
		z = append(z, 0)
	}
	out := append([]byte{}, raw[:rkgHeaderSize]...)
	out[0x0C] |= 0x08
	out = binary.BigEndian.AppendUint32(out, uint32(len(z)))
	return append(out, z...)
}

func TestYaz0Decode(t *testing.T) {
	// "A" as a literal, then a copy of 7 bytes from 1 back: eight As.
	stream := append([]byte("Yaz0"), 0, 0, 0, 8, 0, 0, 0, 0, 0, 0, 0, 0, 0x80, 'A', 0x50, 0x00)
	got, err := yaz0Decode(stream)
	if err != nil || string(got) != "AAAAAAAA" {
		t.Fatalf("got %q, %v", got, err)
	}
	// A copy from before the start of the output is corrupt.
	if _, err := yaz0Decode(append([]byte("Yaz0"), 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0x00, 0x10, 0x05)); err == nil {
		t.Fatal("expected an error for a copy that reaches before the output")
	}
	if _, err := yaz0Decode([]byte("nope")); err == nil {
		t.Fatal("expected an error for a bad header")
	}
}

func TestSpecialGhostEntry(t *testing.T) {
	raw := testRKG(1, 20, 57, 23)
	for name, rkg := range map[string][]byte{"raw": raw, "compressed": compressRKG(raw)} {
		g, err := specialGhostEntry(1001, rkg)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		e := g.entry
		if len(e) != specialEntrySize {
			t.Fatalf("%s: entry is %d bytes", name, len(e))
		}
		if g.id != 1001 {
			t.Errorf("%s: id %d", name, g.id)
		}
		// the game's loader reads the time at 0, the Mii (0x4A bytes and its CRC-16) at 4 and the course at 0x53
		if ms := binary.BigEndian.Uint32(e); ms != 80057 { // 1:20.057
			t.Errorf("%s: finish time %d ms", name, ms)
		}
		if !bytes.Equal(e[4:0x4E], raw[0x3C:0x86]) || binary.BigEndian.Uint16(e[0x4E:]) != crc16XModem(raw[0x3C:0x86]) {
			t.Errorf("%s: Mii or its CRC differ", name)
		}
		if e[0x53] != 23 {
			t.Errorf("%s: course %d", name, e[0x53])
		}
	}
}

func TestSpecialGhostEntryRejects(t *testing.T) {
	good := testRKG(1, 2, 3, 4)
	badMii := append([]byte{}, good...)
	badMii[0x40] ^= 0xFF
	badCount := append([]byte{}, good...)
	binary.BigEndian.PutUint16(badCount[rkgHeaderSize:], 9)
	for name, rkg := range map[string][]byte{"magic": append([]byte("XXXX"), good[4:]...), "mii": badMii, "counts": badCount, "short": good[:20]} {
		if _, err := specialGhostEntry(1, rkg); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// testDistmap is a stand-in for Wiimmfi's maindl: a type-2 distmap with no Special Ghost list.
func testDistmap(size int) []byte {
	d := make([]byte, size)
	d[2] = 2
	for i := 0x800; i < size; i++ {
		d[i] = byte(i)
	}
	binary.BigEndian.PutUint32(d[0x7E8:], 0x41C0)
	binary.BigEndian.PutUint32(d[0x7EC:], uint32(size-0x41C0))
	return d
}

func testEntries(t *testing.T, n int) []specialGhost {
	t.Helper()
	var entries []specialGhost
	for i := 0; i < n; i++ {
		e, err := specialGhostEntry(uint32(1001+i), testRKG(1, uint32(i), 0, uint32(i)))
		if err != nil {
			t.Fatal(err)
		}
		entries = append(entries, e)
	}
	return entries
}

func TestAddSpecialGhosts(t *testing.T) {
	base := testDistmap(0x881C + 2) // not 4-aligned, so the list needs padding
	entries := testEntries(t, 10)
	out, err := addSpecialGhosts(base, entries)
	if err != nil {
		t.Fatal(err)
	}
	off := binary.BigEndian.Uint32(out[distmapListPtr:])
	size := binary.BigEndian.Uint32(out[distmapListPtr+4:])
	if off != 0x8820 || size != 4+10*4+10*specialEntrySize || int(off+size) != len(out) {
		t.Fatalf("pointer %#x size %#x len %#x", off, size, len(out))
	}
	// count, then all the IDs, then all the entries
	ents := off + 4 + 10*4
	if binary.BigEndian.Uint32(out[off:]) != 10 || binary.BigEndian.Uint32(out[off+4+4:]) != 1002 ||
		!bytes.Equal(out[ents+specialEntrySize:ents+2*specialEntrySize], entries[1].entry) {
		t.Error("list contents differ")
	}
	if !bytes.Equal(out[:distmapListPtr], base[:distmapListPtr]) || !bytes.Equal(out[distmapListPtr+8:len(base)], base[distmapListPtr+8:]) {
		t.Error("something outside the pointer and the list changed")
	}

	// Running it again replaces the list instead of stacking another.
	again, err := addSpecialGhosts(out, entries[:3])
	if err != nil {
		t.Fatal(err)
	}
	if binary.BigEndian.Uint32(again[distmapListPtr+4:]) != 4+3*4+3*specialEntrySize || len(again) != int(off)+4+3*4+3*specialEntrySize {
		t.Errorf("list was not replaced: len %#x", len(again))
	}
}

func TestAddSpecialGhostsRefuses(t *testing.T) {
	entries := testEntries(t, 2)
	middle := testDistmap(0x1000)
	binary.BigEndian.PutUint32(middle[distmapListPtr:], 0x900)
	binary.BigEndian.PutUint32(middle[distmapListPtr+4:], 0x84)
	notDistmap := testDistmap(0x1000)
	notDistmap[2] = 1
	for name, c := range map[string]struct {
		in      []byte
		entries []specialGhost
	}{
		"list in the middle":  {middle, entries},
		"not a distmap":       {notDistmap, entries},
		"too short":           {make([]byte, 0x100), entries},
		"no entries":          {testDistmap(0x1000), nil},
		"too many entries":    {testDistmap(0x1000), testEntries(t, 11)},
		"over the size limit": {testDistmap(distmapMaxSize - 0x100), entries},
	} {
		if _, err := addSpecialGhosts(c.in, c.entries); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func writeGhost(t *testing.T, dir, name string, rkg []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), rkg, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSpecialGhostSetLoadsFolder(t *testing.T) {
	dir := t.TempDir()
	set := &specialGhostSet{dir: filepath.Join(dir, "missing")}
	if got := set.Pool("test"); len(got) != 0 {
		t.Fatalf("missing folder gave %d entries", len(got))
	}

	set = &specialGhostSet{dir: dir}
	writeGhost(t, dir, "1002.rkg", compressRKG(testRKG(1, 2, 3, 4)))
	writeGhost(t, dir, "1001.rkg", testRKG(1, 1, 1, 1))
	writeGhost(t, dir, "notes.txt", []byte("ignored"))
	writeGhost(t, dir, "0.rkg", testRKG(9, 9, 9, 9))      // ID 0 is not allowed
	writeGhost(t, dir, "broken.rkg", testRKG(9, 9, 9, 9)) // not a number
	writeGhost(t, dir, "1003.rkg", []byte("not a ghost")) // unreadable ghosts are skipped
	got := set.Pool("test")
	if len(got) != 2 || got[0].id != 1001 || got[1].id != 1002 {
		t.Fatalf("entries %d, want IDs 1001 and 1002 in order", len(got))
	}

	// A changed folder is picked up on the next call.
	writeGhost(t, dir, "1000.rkg", testRKG(2, 2, 2, 2))
	if got = set.Pool("test"); len(got) != 3 || got[0].id != 1000 {
		t.Fatalf("after adding a ghost: %d entries", len(got))
	}
	old := time.Now().Add(-time.Hour)
	writeGhost(t, dir, "1000.rkg", testRKG(3, 3, 3, 3))
	_ = os.Chtimes(filepath.Join(dir, "1000.rkg"), old, old)
	if got = set.Pool("test"); binary.BigEndian.Uint32(got[0].entry) != (3*60+3)*1000+3 {
		t.Fatal("an edited ghost was not reloaded")
	}

	// The whole folder is the pool; rounds are cut from it.
	for i := 2000; i < 2012; i++ {
		writeGhost(t, dir, strconv.Itoa(i)+".rkg", testRKG(1, 1, 1, 1))
	}
	if got = set.Pool("test"); len(got) != 15 {
		t.Fatalf("got %d entries, want all 15", len(got))
	}
}

func TestSpecialRound(t *testing.T) {
	var pool []specialGhost
	for i := uint32(1); i <= 20; i++ {
		pool = append(pool, specialGhost{id: i})
	}
	ids := func(g []specialGhost) (out []uint32) {
		for _, x := range g {
			out = append(out, x.id)
		}
		return
	}
	for _, c := range []struct {
		comp  uint32
		round int
		first uint32
		n     int
	}{
		{518, 2, 17, 4}, // 518 % 3 = 2: the short last round
		{519, 0, 1, 8},
		{520, 1, 9, 8},
		{521, 2, 17, 4},
		{0, 0, 1, 8},
		{0xFFFFFFFF, 0, 1, 8}, // 0xFFFFFFFF % 3 = 0
	} {
		round, got := specialRound(pool, c.comp)
		if round != c.round || len(got) != c.n || got[0].id != c.first {
			t.Errorf("competition %d: round %d, ids %v; want round %d, %d ghosts from %d", c.comp, round, ids(got), c.round, c.n, c.first)
		}
	}
	if round, got := specialRound(pool[:8], 12345); round != 0 || len(got) != 8 {
		t.Errorf("a pool of one round: round %d, %d ghosts", round, len(got))
	}
	if _, got := specialRound(nil, 5); got != nil {
		t.Error("an empty pool gave ghosts")
	}
	// 64 ghosts are eight rounds of eight; consecutive competitions walk through all eight and wrap.
	pool = nil
	for i := uint32(1001); i < 1065; i++ {
		pool = append(pool, specialGhost{id: i})
	}
	seen := map[int]bool{}
	for c := uint32(518); c < 526; c++ {
		r, got := specialRound(pool, c)
		if len(got) != 8 || seen[r] {
			t.Fatalf("competition %d: round %d with %d ghosts (seen %v)", c, r, len(got), seen)
		}
		seen[r] = true
	}
	if r, _ := specialRound(pool, 526); r != 518%8 {
		t.Errorf("round did not wrap: %d", r)
	}
}

func mainDLResponse(body []byte) *http.Response {
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body))}
}

func TestMainDLHook(t *testing.T) {
	dir := t.TempDir()
	writeGhost(t, dir, "1001.rkg", testRKG(1, 20, 57, 23))
	set := &specialGhostSet{dir: dir}
	base := testDistmap(0x881C)

	get := func(method, host, path string, resp *http.Response) []byte {
		t.Helper()
		r := httptest.NewRequest(method, "http://"+host+path, nil)
		if err := addSpecialGhostsToMainDL(set, r, resp); err != nil {
			t.Fatal(err)
		}
		out, _ := io.ReadAll(resp.Body)
		return out
	}

	for _, host := range []string{"mariokartwii.race.gs.wiimmfi.de", "mariokartwii.race.gs.nintendowifi.net"} {
		resp := mainDLResponse(base)
		out := get("GET", host, "/raceservice/maindl_us_en.ashx", resp)
		if len(out) != 0x881C+4+4+specialEntrySize || resp.ContentLength != int64(len(out)) || resp.Header.Get("Content-Length") != strconv.Itoa(len(out)) {
			t.Errorf("%s: rewritten body %#x, ContentLength %d, header %q", host, len(out), resp.ContentLength, resp.Header.Get("Content-Length"))
		}
	}
	if out := get("GET", "mariokartwii.race.gs.wiimmfi.de", "/RaceService/MainDL_EU_FR.ashx", mainDLResponse(base)); len(out) == len(base) {
		t.Error("other regions and languages, and any letter case, should be rewritten too")
	}

	same := map[string]struct {
		method, host, path string
		resp               *http.Response
	}{
		"other path":    {"GET", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/messagedl_us_en.ashx", mainDLResponse(base)},
		"other host":    {"GET", "mariokartwii.sake.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", mainDLResponse(base)},
		"POST":          {"POST", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", mainDLResponse(base)},
		"upstream 401":  {"GET", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", &http.Response{StatusCode: 401, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader([]byte("no")))}},
		"not a distmap": {"GET", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", mainDLResponse([]byte("<html>error</html>"))},
	}
	for name, c := range same {
		want, _ := io.ReadAll(c.resp.Body)
		c.resp.Body = io.NopCloser(bytes.NewReader(want))
		if got := get(c.method, c.host, c.path, c.resp); !bytes.Equal(got, want) {
			t.Errorf("%s: body was changed", name)
		}
	}

	gz := mainDLResponse(base)
	gz.Header.Set("Content-Encoding", "gzip")
	if got := get("GET", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", gz); !bytes.Equal(got, base) {
		t.Error("a compressed body must pass through unchanged")
	}

	big := testDistmap(distmapMaxSize + 100)
	if got := get("GET", "mariokartwii.race.gs.wiimmfi.de", "/raceservice/maindl_us_en.ashx", mainDLResponse(big)); !bytes.Equal(got, big) {
		t.Errorf("an oversized body must be passed on whole (got %d of %d bytes)", len(got), len(big))
	}

	empty := &specialGhostSet{dir: t.TempDir()}
	r := httptest.NewRequest("GET", "http://mariokartwii.race.gs.wiimmfi.de/raceservice/maindl_us_en.ashx", nil)
	resp := mainDLResponse(base)
	if err := addSpecialGhostsToMainDL(empty, r, resp); err != nil {
		t.Fatal(err)
	}
	if got, _ := io.ReadAll(resp.Body); !bytes.Equal(got, base) {
		t.Error("an empty specialghosts folder must leave maindl alone")
	}
}

// listedIDs reads the Special Ghost IDs out of a rewritten distmap.
func listedIDs(t *testing.T, distmap []byte) []uint32 {
	t.Helper()
	off := binary.BigEndian.Uint32(distmap[distmapListPtr:])
	n := binary.BigEndian.Uint32(distmap[off:])
	var ids []uint32
	for i := uint32(0); i < n; i++ {
		ids = append(ids, binary.BigEndian.Uint32(distmap[off+4+4*i:]))
	}
	return ids
}

func TestMainDLRotatesWithCompetition(t *testing.T) {
	dir := t.TempDir()
	for i := 1001; i < 1001+20; i++ { // 20 ghosts: rounds of 8, 8 and 4
		writeGhost(t, dir, strconv.Itoa(i)+".rkg", testRKG(1, 20, uint32(i-1000), 8))
	}
	set := &specialGhostSet{dir: dir}
	listed := func(path string, competition uint32) []uint32 {
		t.Helper()
		base := testDistmap(0x881C)
		binary.BigEndian.PutUint32(base[distmapCompID:], competition)
		r := httptest.NewRequest("GET", "http://mariokartwii.race.gs.wiimmfi.de"+path, nil)
		resp := mainDLResponse(base)
		if err := addSpecialGhostsToMainDL(set, r, resp); err != nil {
			t.Fatal(err)
		}
		out, _ := io.ReadAll(resp.Body)
		return listedIDs(t, out)
	}
	first := func(ids []uint32) uint32 { return ids[0] }

	if got := listed("/raceservice/maindl_us_en.ashx", 519); len(got) != 8 || first(got) != 1001 {
		t.Errorf("competition 519: %v", got)
	}
	if got := listed("/raceservice/maindl_us_en.ashx", 520); len(got) != 8 || first(got) != 1009 {
		t.Errorf("competition 520: %v", got)
	}
	if got := listed("/raceservice/maindl_us_en.ashx", 521); len(got) != 4 || first(got) != 1017 {
		t.Errorf("competition 521: %v", got)
	}
	// Every region and language of one competition lists the same ghosts.
	a, b := listed("/raceservice/maindl_us_en.ashx", 520), listed("/raceservice/maindl_eu_de.ashx", 520)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("locales disagree: %v vs %v", a, b)
	}
}

func TestIsRaceServiceHost(t *testing.T) {
	for host, want := range map[string]bool{
		"mariokartwii.race.gs.wiimmfi.de":       true,
		"MarioKartWii.race.gs.nintendowifi.net": true,
		"naswii.wiimmfi.de":                     false,
		"ca.nas.wiimmfi.de":                     false,
		"race.gs.wiimmfi.de":                    false,
	} {
		if got := isRaceServiceHost(host); got != want {
			t.Errorf("%s: got %v, want %v", host, got, want)
		}
	}
}
