package moto

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Online events race on built-in tracks. Track ids below 5000 load datapack/gen/tile/map/%04u.bin from the
// game itself; the world each one belongs to is byte 12 of that file.
var tracks = []struct{ id, world int }{
	{30, 0}, {31, 0}, {32, 0}, {33, 0}, {34, 0}, {35, 0}, {36, 0}, {37, 0}, {38, 0}, {39, 0}, {40, 0}, {41, 0},
	{42, 0}, {43, 0}, {44, 0}, {45, 0}, {46, 0}, {47, 0}, {48, 0}, {49, 0},
	{4, 1}, {5, 1}, {6, 1}, {8, 1}, {9, 1}, {10, 1}, {11, 1}, {12, 1}, {13, 1}, {14, 1}, {15, 1}, {16, 1},
	{17, 1}, {18, 1}, {19, 1}, {20, 1}, {21, 1}, {22, 1}, {23, 1}, {24, 1}, {25, 1},
	{52, 2}, {53, 2}, {54, 2}, {56, 2}, {57, 2}, {59, 2}, {60, 2}, {61, 2}, {67, 2}, {68, 2}, {70, 2}, {71, 2}, {72, 2},
	{77, 3}, {78, 3}, {79, 3}, {80, 3}, {81, 3}, {91, 3}, {93, 3}, {94, 3}, {95, 3}, {96, 3},
}

// Events are pinned to places on the menu globe.
var places = []struct {
	name     string
	lat, lon float64
}{
	{"Helsinki", 60.17, 24.94}, {"Tokyo", 35.68, 139.69}, {"Berlin", 52.52, 13.4}, {"Seoul", 37.57, 126.98},
	{"Cairo", 30.04, 31.24}, {"Sydney", -33.87, 151.21}, {"Paris", 48.86, 2.35}, {"Bangkok", 13.75, 100.5},
	{"Cape Town", -33.92, 18.42}, {"Moscow", 55.76, 37.62}, {"Dubai", 25.2, 55.27}, {"Mumbai", 19.08, 72.88},
}

// MapDir holds the track levels tools/moto_maps.py extracts from the game (<track id>.bin).
var MapDir = "motoheroz/maps"

// mapFile returns the extracted level of a track. The game rejects anything that does not start with its level
// header (version 1, then 3), which older extractions did not.
func mapFile(id int) ([]byte, bool) {
	b, err := os.ReadFile(filepath.Join(MapDir, fmt.Sprintf("%04d.bin", id)))
	return b, err == nil && len(b) > 12 && b[0] == 1 && b[1] == 3
}

// onlineSafe reports whether a level has no kind-3 trigger zones (chunk 6: u32 count, 58-byte records, the kind
// in the high nibble of byte 1). Story levels with them (tracks 10 and 24) crash the game as online events, and
// one without (17) runs; they look like story-only triggers.
func onlineSafe(b []byte) bool {
	for p := 2; p+8 <= len(b); {
		typ, size := b[p], int(b[p+1])<<16|int(binary.BigEndian.Uint16(b[p+2:]))
		body := b[p+8 : min(p+8+size, len(b))]
		if typ == 6 && len(body) >= 4 {
			for k := 0; k < int(binary.BigEndian.Uint32(body)) && 4+58*k+1 < len(body); k++ {
				if body[4+58*k+1]>>4 == 3 {
					return false
				}
			}
		}
		p += 8 + size
	}
	return true
}

// runs lists the tracks confirmed to play as online events. Tracks 30, 34, 37, 39, 40, 45 and 49 freeze the game on
// load; every other world 0 track ran when tried.
var runs = map[int]bool{31: true, 32: true, 33: true, 35: true, 36: true, 38: true, 41: true, 42: true, 43: true, 44: true, 46: true, 47: true, 48: true}

// usableTracks is the tracks with an extracted level that runs online, or every track when none were extracted
// (the game then gets an empty level, but the event list and leaderboards still work).
func usableTracks() []struct{ id, world int } {
	var t []struct{ id, world int }
	for _, tr := range tracks {
		// Other worlds show as closed until the player has unlocked them.
		if tr.world != 0 || !runs[tr.id] {
			continue
		}
		if b, ok := mapFile(tr.id); ok && onlineSafe(b) {
			t = append(t, tr)
		}
	}
	if len(t) == 0 {
		return tracks
	}
	return t
}

const eventsPerDay = 3

type event struct {
	ID, Track, World int
	Place            string
	Lat, Lon         float64
	Ends             time.Time
}

// eventsAt returns the events running at t: eventsPerDay new ones every UTC day, each lasting that day.
func eventsAt(t time.Time) []event {
	day := int(t.UTC().Unix() / 86400)
	end := time.Unix(int64(day+1)*86400, 0)
	var evs []event
	ts := usableTracks()
	for slot := range eventsPerDay {
		n := day*eventsPerDay + slot
		tr := ts[(n*stride(len(ts)))%len(ts)]
		pl := places[n%len(places)]
		evs = append(evs, event{ID: n + 1, Track: tr.id, World: tr.world, Place: pl.name, Lat: pl.lat, Lon: pl.lon, Ends: end})
	}
	return evs
}

// stride is the first small prime that is coprime with the track count, so every track comes round.
func stride(n int) int {
	for _, p := range []int{7, 11, 13, 17, 19, 23} {
		if n%p != 0 {
			return p
		}
	}
	return 1
}

func (e event) String() string { return fmt.Sprintf("event %d (track %d, %s)", e.ID, e.Track, e.Place) }
