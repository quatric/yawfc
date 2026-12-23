package jwtb

// The game's own instruments, read from its sound archive (Snd/sound_data.sdat). The archive is Nintendo's and is not
// committed: without it the player falls back to General MIDI recordings.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"wwfc/logging"
)

var soundFile = "jwtb-sounds/sound_data.sdat"

// region is one key range of a program: the sample it plays and the DS envelope it plays it with.
type region struct {
	Low     int `json:"lo"`
	High    int `json:"hi"`
	Wave    int `json:"wave"`
	Root    int `json:"root"`
	Attack  int `json:"a"`
	Decay   int `json:"d"`
	Sustain int `json:"s"`
	Release int `json:"r"`
	Pan     int `json:"pan"`
}

type wave struct {
	Loop      bool    `json:"loop,omitempty"`
	LoopStart float64 `json:"loopStart"` // seconds
	LoopEnd   float64 `json:"loopEnd"`
	wav       []byte
}

type soundBank struct {
	Programs map[int][]region `json:"programs"`
	Waves    map[int]*wave    `json:"waves"`
	index    []byte
}

// sounds is nil when there is no archive to read.
var sounds = sync.OnceValue(func() *soundBank {
	data, err := os.ReadFile(soundFile)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logging.Warn("JWTB", "Reading", soundFile, ":", err)
		}
		return nil
	}
	bank, err := readSoundBank(data)
	if err != nil {
		logging.Warn("JWTB", "Reading", soundFile, ":", err)
		return nil
	}
	return bank
})

// romProgram is the program of the game's instrument bank that plays an instrument, if the DS game has it.
func romProgram(id byte) (int, bool) {
	n := int(id)
	switch {
	case n >= 1 && n <= 41:
		return n - 1, true
	case n >= 42 && n <= 48: // the seven drum kits
		return n + 79, true
	case n >= 49 && n <= 89: // the first 41 again, with another tone
		return n - 49, true
	case n >= 90 && n <= 130: // and again
		return n - 90, true
	case n >= 131 && n <= 160: // harpsichord to slap bass, three times over
		return 41 + (n-131)%10, true
	}
	return 0, false
}

// romDrumKeys is the key of the game's drum kits under each drum button.
var romDrumKeys = []byte{0, 36, 38, 37, 54, 42, 47, 45, 48, 49, 51}

var errBadArchive = errors.New("not a usable sound archive")

// readSoundBank takes the instrument bank, the first of the archive, and the samples it uses.
func readSoundBank(d []byte) (bank *soundBank, err error) {
	defer func() { // a truncated or foreign file indexes out of range
		if recover() != nil {
			bank, err = nil, errBadArchive
		}
	}()
	le := binary.LittleEndian
	u16 := func(o int) int { return int(le.Uint16(d[o:])) }
	u32 := func(o int) int { return int(le.Uint32(d[o:])) }
	if string(d[:4]) != "SDAT" {
		return nil, errBadArchive
	}
	info, fat := u32(0x18), u32(0x20)
	entry := func(kind, i int) int {
		rec := info + u32(info+8+4*kind)
		if i >= u32(rec) || u32(rec+4+4*i) == 0 {
			panic(errBadArchive)
		}
		return info + u32(rec+4+4*i)
	}
	file := func(i int) []byte {
		at := fat + 12 + 16*i
		return d[u32(at) : u32(at)+u32(at+4)]
	}

	info0 := entry(2, 0)
	sbnk := file(u16(info0))
	swar := file(u16(entry(3, u16(info0+4))))

	bank = &soundBank{Programs: map[int][]region{}, Waves: map[int]*wave{}}
	for p := range int(le.Uint32(sbnk[0x38:])) {
		e := le.Uint32(sbnk[0x3C+4*p:])
		kind, o := int(e&0xFF), int(e>>8&0xFFFF)
		add := func(low, high, kind, at int) {
			if kind != 1 { // only recorded samples, not the DS's tone and noise generators
				return
			}
			b := sbnk[at:]
			bank.Programs[p] = append(bank.Programs[p], region{low, high, int(le.Uint16(b)), int(b[4]),
				int(b[5]), int(b[6]), int(b[7]), int(b[8]), int(b[9])})
		}
		switch {
		case kind == 0:
		case kind < 16: // one sample for every key
			add(0, 127, kind, o)
		case kind == 16: // one for each key of a range
			low, high := int(sbnk[o]), int(sbnk[o+1])
			for key := low; key <= high; key++ {
				at := o + 2 + 12*(key-low)
				add(key, key, int(le.Uint16(sbnk[at:])), at+2)
			}
		case kind == 17: // up to eight key ranges
			low := 0
			for k := 0; k < 8 && sbnk[o+k] != 0; k++ {
				at := o + 8 + 12*k
				add(low, int(sbnk[o+k]), int(le.Uint16(sbnk[at:])), at+2)
				low = int(sbnk[o+k]) + 1
			}
		}
	}

	for _, regions := range bank.Programs {
		for _, r := range regions {
			if bank.Waves[r.Wave] != nil {
				continue
			}
			if r.Wave >= int(le.Uint32(swar[0x38:])) {
				return nil, errBadArchive
			}
			w, err := readWave(swar[le.Uint32(swar[0x3C+4*r.Wave:]):])
			if err != nil {
				return nil, err
			}
			bank.Waves[r.Wave] = w
		}
	}
	bank.index, err = json.Marshal(bank)
	return bank, err
}

// readWave turns one sample (PCM8, PCM16 or IMA-ADPCM) into a WAV file.
func readWave(b []byte) (*wave, error) {
	le := binary.LittleEndian
	format, loop, rate := b[0], b[1] != 0, int(le.Uint16(b[2:]))
	start, size := int(le.Uint16(b[6:]))*4, int(le.Uint32(b[8:]))*4 // bytes before the loop and in it
	data := b[12 : 12+start+size]
	var pcm []int16
	var loopStart int
	switch format {
	case 0:
		for _, s := range data {
			pcm = append(pcm, int16(int8(s))<<8)
		}
		loopStart = start
	case 1:
		for i := 0; i+1 < len(data); i += 2 {
			pcm = append(pcm, int16(le.Uint16(data[i:])))
		}
		loopStart = start / 2
	case 2:
		pcm = decodeADPCM(data)
		loopStart = max(0, start-4) * 2
	default:
		return nil, errBadArchive
	}
	if rate == 0 || len(pcm) == 0 {
		return nil, errBadArchive
	}

	var out bytes.Buffer
	out.WriteString("RIFF")
	_ = binary.Write(&out, le, uint32(36+2*len(pcm)))
	out.WriteString("WAVEfmt ")
	// chunk size, PCM, mono, sample rate, bytes a second, bytes and bits a sample
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&out, le, v)
	}
	out.WriteString("data")
	_ = binary.Write(&out, le, uint32(2*len(pcm)))
	_ = binary.Write(&out, le, pcm)

	w := &wave{Loop: loop, wav: out.Bytes()}
	if loop {
		w.LoopStart = float64(loopStart) / float64(rate)
		w.LoopEnd = float64(len(pcm)) / float64(rate)
	}
	return w, nil
}

var (
	adpcmSteps = [89]int{7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73,
		80, 88, 97, 107, 118, 130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658,
		724, 796, 876, 963, 1060, 1166, 1282, 1411, 1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026,
		4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487, 12635, 13899, 15289, 16818, 18500, 20350,
		22385, 24623, 27086, 29794, 32767}
	adpcmIndex = [8]int{-1, -1, -1, -1, 2, 4, 6, 8}
)

// decodeADPCM decodes the DS's IMA-ADPCM: a four-byte header, then two samples a byte, low half first.
func decodeADPCM(data []byte) []int16 {
	if len(data) < 4 {
		return nil
	}
	value := int(int16(binary.LittleEndian.Uint16(data)))
	index := min(int(data[2]&0x7F), 88)
	out := make([]int16, 0, (len(data)-4)*2)
	for _, b := range data[4:] {
		for _, n := range []int{int(b & 0x0F), int(b >> 4)} {
			step := adpcmSteps[index]
			diff := step >> 3
			if n&1 != 0 {
				diff += step >> 2
			}
			if n&2 != 0 {
				diff += step >> 1
			}
			if n&4 != 0 {
				diff += step
			}
			if n&8 != 0 {
				value = max(value-diff, -0x7FFF)
			} else {
				value = min(value+diff, 0x7FFF)
			}
			index = max(0, min(88, index+adpcmIndex[n&7]))
			out = append(out, int16(value))
		}
	}
	return out
}

// serveSound serves the bank's index and its samples.
func serveSound(w http.ResponseWriter, r *http.Request, name string) {
	bank := sounds()
	if bank == nil {
		http.NotFound(w, r)
		return
	}
	body := bank.index
	if name != "bank.json" {
		stem, ok := strings.CutSuffix(name, ".wav")
		n, err := strconv.Atoi(stem)
		if !ok || err != nil || bank.Waves[n] == nil {
			http.NotFound(w, r)
			return
		}
		body = bank.Waves[n].wav
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
}
