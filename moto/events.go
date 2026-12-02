package moto

import (
	"fmt"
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
	{"Helsinki", 60.17, 24.94}, {"Tokyo", 35.68, 139.69}, {"New York", 40.71, -74.0}, {"Rio", -22.9, -43.2},
	{"Cairo", 30.04, 31.24}, {"Sydney", -33.87, 151.21}, {"Paris", 48.86, 2.35}, {"Mexico City", 19.43, -99.13},
	{"Cape Town", -33.92, 18.42}, {"Moscow", 55.76, 37.62}, {"Vancouver", 49.28, -123.12}, {"Mumbai", 19.08, 72.88},
}

// shortcut: only world 0 (always unlocked) is used until a console confirms that events on tracks of a locked world are
// what stopped the challenges from starting; then drop worldZero and pick from every track again.
var worldZero = func() (t []struct{ id, world int }) {
	for _, tr := range tracks {
		if tr.world == 0 {
			t = append(t, tr)
		}
	}
	return
}()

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
	for slot := range eventsPerDay {
		n := day*eventsPerDay + slot
		tr := worldZero[(n*7)%len(worldZero)] // stride 7 is coprime with the track count, so every track comes round
		pl := places[n%len(places)]
		evs = append(evs, event{ID: n + 1, Track: tr.id, World: tr.world, Place: pl.name, Lat: pl.lat, Lon: pl.lon, Ends: end})
	}
	return evs
}

func (e event) String() string { return fmt.Sprintf("event %d (track %d, %s)", e.ID, e.Track, e.Place) }
