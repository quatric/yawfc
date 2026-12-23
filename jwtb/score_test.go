package jwtb

import (
	"encoding/binary"
	"reflect"
	"strings"
	"testing"
	"wwfc/database"
)

// testSong is one bar of 4/4 at 150 bpm: a tune with a held note and a triplet, and a two-lane drum part.
func testSong() []byte {
	s := make([]byte, songSize)
	s[offBeats], s[offLinesPlus6] = 4, 7
	binary.LittleEndian.PutUint16(s[offTempo+2:], 150)
	binary.LittleEndian.PutUint16(s[offTempo+4:], 0xFFFF)
	for c := range 8 {
		binary.LittleEndian.PutUint16(s[offChanges+c*32*8+8:], 0xFFFF)
		s[offChanges+c*32*8+4] = 127
	}
	copy(s[offChannels:], []byte{127, 0, 1, 0})
	copy(s[offNotes:], []byte{60, 0x80 | 60, 0, 62, 0xFF, 64, 65, 67})
	copy(s[offChannels+16:], []byte{127, 0, 42, playDrum})
	copy(s[offNotes+partNoteBytes:], []byte{0x21, 0, 1, 0})
	return s
}

func TestReadScore(t *testing.T) {
	sc, err := readScore(testSong())
	if err != nil {
		t.Fatal(err)
	}
	if sc.Length != 48 || !reflect.DeepEqual(sc.Tempo, [][2]int{{0, 150}}) || len(sc.Parts) != 2 {
		t.Fatalf("%+v", sc)
	}
	want := []note{{0, 6, 60, 100}, {9, 3, 62, 100}, {12, 4, 64, 100}, {16, 4, 65, 100}, {20, 4, 67, 100}}
	if got := sc.Parts[0].Notes; !reflect.DeepEqual(got, want) {
		t.Errorf("tune: %v", got)
	}
	kit := []note{{0, 3, 35, 100}, {0, 3, 38, 100}, {6, 3, 35, 100}}
	if got := sc.Parts[1].Notes; !sc.Parts[1].Drum || !reflect.DeepEqual(got, kit) {
		t.Errorf("drums: %v", got)
	}
	if _, err := readScore(make([]byte, 100)); err == nil {
		t.Error("read a short file")
	}
}

func TestPianoChord(t *testing.T) {
	// C major under the default highest note, three close voices.
	if got := pianoChord(testSong(), 0, 0); !reflect.DeepEqual(got, []int{67, 64, 60, 0}) {
		t.Errorf("C: %v", got)
	}
}

func TestScoreAndFontRoutes(t *testing.T) {
	Songs = func() ([]database.SakeSong, error) { return []database.SakeSong{{ID: 7, Name: "Seven"}}, nil }
	RawSong = func(id int32) ([]byte, bool) { return testSong(), id == 7 }
	dropCache()
	if code, body := get(t, "/songs/7/score.json"); code != 200 || body == "" || body[0] != '{' {
		t.Errorf("score: %d %.100q", code, body)
	}
	if code, _ := get(t, "/songs/8/score.json"); code != 404 {
		t.Errorf("missing score: %d", code)
	}
	if code, _ := get(t, "/fonts/../config.xml"); code == 200 {
		t.Error("served a file outside the fonts")
	}
	if _, body := get(t, "/songs/7/"); !containsAll(body, `data-player`, `/songs/7/score.json`, "0215B6C8 E1A00000") {
		t.Errorf("song page lacks the player or the cheat: %s", body)
	}
}

func containsAll(s string, wants ...string) bool {
	for _, w := range wants {
		if !strings.Contains(s, w) {
			return false
		}
	}
	return true
}
