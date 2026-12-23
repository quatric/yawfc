package jwtb

// The song format is the game's own save slot without its first 0x48 bytes. The offsets and chord rules follow
// Degausser (github.com/AdibSurani/Degausser, docs/bdx-to-bbp.md).

import (
	"encoding/binary"
	"errors"
	"sort"
)

const (
	songSize = 0x7F00

	offBeats         = 0x62 // beats in a bar, 3 or 4
	offLinesPlus6    = 0x63
	offMasterVolume  = 0x6F // signed
	offChannels      = 0x80 // 8 parts of 16 bytes
	offNotes         = 0x200
	offTempo         = 0x4200 // 32 {tick, bpm}
	offChanges       = 0x4280 // per part, 32 {tick, range, volume, 3 bytes}
	offGuitarOrig    = 0x4A80 // 16 custom guitar chords
	offGuitarTimer   = 0x4AC0 // 32 {tick, 11 chord pairs}
	offPianoPairs    = 0x65C0 // 32 chord pairs
	offPianoOrig     = 0x6600 // 32 custom piano chords
	offPianoCustom   = 0x6680
	offPianoHighest  = 0x7ED0
	offPianoVoicing  = 0x7ED1
	partNoteBytes    = 2048
	ticksPerBeat     = 12
	playDrum         = 1
	playGuitar       = 2
	playPiano        = 3
	tripletMarker    = 0xFF
	drumTripletDigit = 0x0F
)

type instrument struct {
	Name      string
	Program   int
	Drums     []byte
	Transpose int
}

// note is [start tick, length in ticks, MIDI pitch, velocity 1-127]. There are 12 ticks in a beat.
type note [4]int

type part struct {
	Name    string  `json:"name"`
	Program int     `json:"program"`
	Bank    *int    `json:"bank,omitempty"` // the game's own instrument, when the server has its sounds
	Drum    bool    `json:"drum,omitempty"`
	Volume  float64 `json:"volume"`
	Pan     float64 `json:"pan,omitempty"`
	Notes   []note  `json:"notes"`
}

type score struct {
	Length int      `json:"length"` // ticks
	Tempo  [][2]int `json:"tempo"`  // {tick, beats per minute}
	Master float64  `json:"master"`
	Parts  []part   `json:"parts"`
}

type slot struct {
	tick, index int
	value       byte
}

// slots walks a part four cells (one beat) at a time. A beat whose first byte is 0xFF holds a triplet in the other
// three.
func slots(notes []byte, length int) []slot {
	var out []slot
	for cell := 0; cell*4+4 <= len(notes) && cell*ticksPerBeat < length; cell++ {
		start, step := 0, 3
		if notes[cell*4] == tripletMarker {
			start, step = 1, 4
		}
		tick := cell * ticksPerBeat
		for i := start; i < 4; i, tick = i+1, tick+step {
			out = append(out, slot{tick, cell*4 + i, notes[cell*4+i]})
		}
	}
	return out
}

// voices collects a part's notes; release ends whatever is still sounding.
type voices struct {
	notes []note
	open  []int
}

func (v *voices) release(tick int) {
	for _, i := range v.open {
		v.notes[i][1] = max(1, tick-v.notes[i][0])
	}
	v.open = v.open[:0]
}

func (v *voices) strike(tick, pitch, velocity int) {
	if pitch > 0 && pitch < 128 {
		v.open = append(v.open, len(v.notes))
		v.notes = append(v.notes, note{tick, 1, pitch, velocity})
	}
}

const velocity = 100

func melody(notes []byte, length, transpose int) []note {
	var v voices
	for _, s := range slots(notes, length) {
		if s.value >= 0x80 { // held
			continue
		}
		v.release(s.tick)
		if s.value > 0 {
			v.strike(s.tick, int(s.value)+transpose, velocity)
		}
	}
	v.release(length)
	return v.notes
}

// drums reads two lanes, one in each half of the byte; each is an index into the kit.
func drums(notes, kit []byte, length int) []note {
	var out []note
	for cell := 0; cell*4+4 <= len(notes) && cell*ticksPerBeat < length; cell++ {
		for _, shift := range []int{0, 4} {
			start, step := 0, 3
			if notes[cell*4]>>shift&0x0F == drumTripletDigit {
				start, step = 1, 4
			}
			tick := cell * ticksPerBeat
			for i := start; i < 4; i, tick = i+1, tick+step {
				if n := int(notes[cell*4+i] >> shift & 0x0F); n < len(kit) && kit[n] > 0 {
					out = append(out, note{tick, 3, int(kit[n]), velocity})
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

// pianoChords holds the four tones of each of the game's 13 chord types, in C.
var pianoChords = [13][4]int{
	{60, 64, 67, 0}, {60, 63, 67, 0}, {60, 64, 70, 67}, {60, 64, 71, 67}, {60, 63, 70, 67}, {63, 66, 69, 60},
	{63, 66, 70, 60}, {60, 64, 68, 0}, {60, 65, 67, 0}, {60, 65, 70, 67}, {64, 67, 69, 60}, {62, 64, 67, 60},
	{63, 67, 69, 60},
}

var majorScale = [7]int{0, 2, 4, 5, 7, 9, 11}

func descending(n []int) { sort.Sort(sort.Reverse(sort.IntSlice(n))) }

// pianoChord resolves one of the song's chord pairs the way the game does: either one of its own four custom
// pitches, or a built-in chord voiced under the song's highest note.
func pianoChord(song []byte, index, root byte) []int {
	highest, mode := int(song[offPianoHighest]), int(song[offPianoVoicing])
	if highest == 0 {
		highest = 70
	}
	highest = min(127, max(25, highest))
	if mode > 5 {
		mode = 0
	}
	four := mode >= 3
	tones := make([]int, 4)
	if root == 0xFF {
		if index >= 32 {
			return nil
		}
		for i := range tones {
			tones[i] = int(song[offPianoOrig+4*int(index)+i])
		}
		if binary.LittleEndian.Uint32(song[offPianoCustom:])&(1<<index) == 0 {
			return tones
		}
		if !four {
			tones[3] = 0
		}
	} else {
		degree, accidental := int(root&0x0F), int(root>>4)
		if int(index) >= len(pianoChords) || degree >= 7 || accidental >= 3 {
			return nil
		}
		base := majorScale[degree] + []int{0, 1, -1}[accidental]
		for i, t := range pianoChords[index] {
			if t != 0 {
				tones[i] = (t + base + 12) % 12
				if tones[i] == 0 { // keep C distinct from "no note" until it is wrapped
					tones[i] = 12
				}
			}
		}
	}
	for i, t := range tones {
		if t == 0 {
			continue
		}
		for t <= highest-12 {
			t += 12
		}
		for t > highest {
			t -= 12
		}
		tones[i] = t
	}
	descending(tones)
	if !four {
		tones[3] = 0
	} else if tones[3] == 0 && tones[0] != 0 {
		tones[3] = tones[0] - 12
	}
	lower := func(i, by int) {
		if tones[i] != 0 {
			tones[i] -= by
		}
	}
	switch mode {
	case 1:
		lower(1, 12)
	case 2:
		lower(1, 24)
		lower(2, 12)
	case 4:
		lower(1, 12)
	case 5:
		lower(1, 24)
		lower(3, 12)
	}
	return tones
}

// piano cells are 1-based numbers into the song's chord pairs.
func piano(song, notes []byte, length int) []note {
	var v voices
	for _, s := range slots(notes, length) {
		if s.value >= 0x80 {
			continue
		}
		v.release(s.tick)
		if s.value == 0 || s.value > 32 {
			continue
		}
		p := offPianoPairs + 2*(int(s.value)-1)
		for _, pitch := range pianoChord(song, song[p], song[p+1]) {
			v.strike(s.tick, pitch, velocity*3/4)
		}
	}
	v.release(length)
	return v.notes
}

var (
	guitarTuning  = [6]int{64, 59, 55, 50, 45, 40} // high E first
	guitarButtons = map[byte]int{0x05: 0, 0x09: 1, 0x0D: 2, 0x11: 3, 0x19: 4, 0x1D: 5, 0x21: 6, 0x25: 7}
	// the chord pairs of a palette that the game's eight buttons play
	guitarSlots = [8]int{1, 2, 3, 4, 6, 7, 8, 9}
)

func hexDigit(c byte) uint32 {
	if c <= '9' {
		return uint32(c - '0')
	}
	return uint32(c-'A') + 10
}

// guitarWord is a chord as six packed 5-bit frets; false when the pair names no chord.
func guitarWord(song []byte, index, root byte) (uint32, bool) {
	if root == 0xFF {
		if index >= 16 {
			return 0, false
		}
		return binary.LittleEndian.Uint32(song[offGuitarOrig+4*int(index):]), true
	}
	degree, accidental := int(root&0x0F), int(root>>4)
	n := degree % 12
	if degree < 7 {
		n = majorScale[degree]
		switch accidental {
		case 1:
			n++
		case 2:
			n--
		}
		n = (n + 12) % 12
	}
	if index >= 13 {
		return 0, false
	}
	at := (52*n + 4*int(index)) * 2
	var word uint32
	for i := 3; i >= 0; i-- {
		word = word<<8 | hexDigit(guitarChords[at+2*i])<<4 | hexDigit(guitarChords[at+2*i+1])
	}
	return word, true
}

// guitar cells name a button and a strum direction; the chord on each button changes along the song.
func guitar(song, notes []byte, length int) []note {
	var v voices
	for _, s := range slots(notes, length) {
		if s.value >= 0x80 {
			continue
		}
		button, ok := guitarButtons[s.value&^0x02]
		if !ok {
			v.release(s.tick)
			continue
		}
		palette := offGuitarTimer
		for k := 1; k < 32; k++ {
			o := offGuitarTimer + 24*k
			t := int(int16(binary.LittleEndian.Uint16(song[o:])))
			if t < 0 || t > s.tick {
				break
			}
			palette = o
		}
		pair := palette + 2 + 2*guitarSlots[button]
		word, ok := guitarWord(song, song[pair], song[pair+1])
		v.release(s.tick)
		if !ok {
			continue
		}
		for i := range 6 {
			str := i
			if s.value&0x02 == 0 { // a downstroke reaches the low E first
				str = 5 - i
			}
			if fret := int(word >> (5 * str) & 31); fret < 16 {
				v.strike(s.tick, guitarTuning[str]+fret, velocity*3/4)
			}
		}
	}
	v.release(length)
	return v.notes
}

var errNotASong = errors.New("not a Jam with the Band song")

// readScore turns a song file into notes.
func readScore(song []byte) (score, error) {
	if len(song) < songSize {
		return score{}, errNotASong
	}
	beats := int(song[offBeats])
	if beats != 3 {
		beats = 4
	}
	length := min(max(1, int(song[offLinesPlus6])-6)*beats*ticksPerBeat, partNoteBytes/4*ticksPerBeat)

	// Volumes are relative: the game's master setting is a signed offset around 128.
	sc := score{Length: length, Master: float64(128+int(int8(song[offMasterVolume]))) / 128}
	for i := range 32 {
		tick := int(int16(binary.LittleEndian.Uint16(song[offTempo+4*i:])))
		bpm := int(binary.LittleEndian.Uint16(song[offTempo+4*i+2:]))
		if tick < 0 {
			break
		}
		if bpm > 0 && bpm <= 500 {
			sc.Tempo = append(sc.Tempo, [2]int{tick, bpm})
		}
	}
	if len(sc.Tempo) == 0 {
		sc.Tempo = [][2]int{{0, 120}}
	}

	for c := range 8 {
		info := song[offChannels+16*c : offChannels+16*c+16]
		volume, id, play := int(binary.LittleEndian.Uint16(info)), info[2], info[3]
		if volume == 0 || id == 0 {
			continue
		}
		ins, known := instruments[id]
		if !known {
			ins = instrument{Name: "Instrument", Program: 0}
		}
		var bank *int
		if n, ok := romProgram(id); ok && sounds() != nil {
			bank = &n
			if len(ins.Drums) > 0 {
				ins.Drums = romDrumKeys
			}
		}
		notes := song[offNotes+partNoteBytes*c : offNotes+partNoteBytes*(c+1)]
		p := part{Name: ins.Name, Program: ins.Program, Bank: bank, Volume: float64(min(volume, 127)) / 127,
			Pan: max(-1, min(1, float64(int8(info[4]))/64))}
		switch {
		case play == playDrum || len(ins.Drums) > 0:
			p.Drum = true
			p.Notes = drums(notes, ins.Drums, length)
		case play == playGuitar:
			p.Notes = guitar(song, notes, length)
		case play == playPiano:
			p.Notes = piano(song, notes, length)
		default:
			p.Notes = melody(notes, length, ins.Transpose)
		}
		if len(p.Notes) == 0 {
			continue
		}
		applyVolumeChanges(p.Notes, song[offChanges+c*32*8:offChanges+(c+1)*32*8])
		sc.Parts = append(sc.Parts, p)
	}
	return sc, nil
}

// applyVolumeChanges scales each note by the part's volume curve at the time it starts.
func applyVolumeChanges(notes []note, changes []byte) {
	for i := range notes {
		level := 127
		for k := range 32 {
			t := int(int16(binary.LittleEndian.Uint16(changes[8*k:])))
			if t < 0 || t > notes[i][0] {
				break
			}
			level = int(min(changes[8*k+4], 127))
		}
		notes[i][3] = max(1, notes[i][3]*level/127)
	}
}
