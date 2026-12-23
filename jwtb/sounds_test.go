package jwtb

import (
	"reflect"
	"testing"
)

func TestRomProgram(t *testing.T) {
	// piano, NES, the first and last drum kit, a second-tone piano, harpsichord and its third tone
	for id, want := range map[byte]int{1: 0, 41: 40, 42: 121, 48: 127, 49: 0, 90: 0, 131: 41, 151: 41, 140: 50} {
		if got, ok := romProgram(id); !ok || got != want {
			t.Errorf("instrument %d: program %d %v, want %d", id, got, ok, want)
		}
	}
	for _, id := range []byte{0, 161, 212} {
		if _, ok := romProgram(id); ok {
			t.Errorf("instrument %d is not on the DS", id)
		}
	}
}

func TestDecodeADPCM(t *testing.T) {
	// from silence at step 7: up 11, then down 1
	if got := decodeADPCM([]byte{0, 0, 0, 0, 0x87}); !reflect.DeepEqual(got, []int16{11, 9}) {
		t.Error(got)
	}
}

func TestNoSoundArchive(t *testing.T) {
	if _, err := readSoundBank([]byte("SDAT but cut short")); err == nil {
		t.Error("read a broken archive")
	}
	if code, _ := get(t, "/sounds/bank.json"); code != 404 {
		t.Error("served sounds without an archive:", code)
	}
}
