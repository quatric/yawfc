// Package wiimusic serves the Wii Music song site (wiimusic.quatricsoftware.com): clips mailed from players' Wiis,
// played in the browser and mailed back to other Wiis.
package wiimusic

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"strings"
	"time"
	"unicode/utf16"
)

// A clip file is "MCL.", a checksum and a fixed-size record.
const (
	recordSize = 0xFD60
	clipSize   = recordSize + 8
	trackAt    = 0x7A4
	trackSize  = 0x28C8
	jacketAt   = 0xFC58
	ticksBeat  = 48
)

//go:embed catalog.json
var catalogJSON []byte

type songInfo struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	BeatsPerBar int       `json:"beatsPerBar"`
	Beats       int       `json:"beats"`
	BPM         int       `json:"bpm"`
	Intro       int       `json:"intro"`
	Tempo       []float64 `json:"tempo"`
}

type instrument struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var catalog = func() (c struct {
	Songs       []songInfo        `json:"songs"`
	Instruments []instrument      `json:"instruments"`
	Bands       map[string]string `json:"bands"`
	Tutes       []struct{ Name string }
	Stages      []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Art  int    `json:"art"`
	} `json:"stages"`
}) {
	if err := json.Unmarshal(catalogJSON, &c); err != nil {
		panic("wiimusic: catalog.json: " + err.Error())
	}
	return c
}()

var roleNames = [6]string{"Melody", "Harmony", "Chord", "Bass", "Percussion 1", "Percussion 2"}

// The instruments the game gives each part in each style, for Tutes left on their own. -1 is no default.
var styleInstruments = [14][6]int{
	{28, 2, 0, 16, 42, 45}, {14, 14, 36, 15, 41, 47}, {27, 28, 1, 15, 43, 46}, {27, 27, 27, 31, 59, 58},
	{2, 22, 8, 23, 62, 50}, {0, 2, 13, 15, 40, 47}, {29, -1, -1, 20, 56, 51}, {25, 0, 32, 16, 58, 52},
	{25, 25, 6, 26, -1, -1}, {17, 17, 17, 16, 46, 45}, {3, 3, 0, 15, 64, -1}, {0, 1, 13, 16, 51, 52},
	{33, 24, 18, 16, 49, 46}, {36, 36, 9, 36, 58, 52},
}

type part struct {
	Role       int    `json:"role"`
	RoleName   string `json:"roleName"`
	Player     string `json:"player"`
	Tute       bool   `json:"tute"`
	Instrument int    `json:"instrument"`
	Name       string `json:"name"`
	mii        []byte // 74 bytes of Mii data
	female     bool
	leader     byte
}

type member struct {
	X, Y, Z, Pitch, Yaw, Tilt, Scale float32
	Who, Pose                        int
	Head                             bool // only the head is on the cover
}

type jacket struct {
	Members           []member
	Background, Frame int
	stageArt          int
}

type clip struct {
	Song    *songInfo
	Band    string
	Stage   string
	BPM     float64
	Created time.Time
	Parts   []part
	jacket  jacket
	length  int // last recorded tick
	hash    string
}

var errNotClip = errors.New("not a Wii Music clip")

// unyaz unpacks Yaz0 or Yaz1 data.
func unyaz(s []byte) ([]byte, error) {
	if len(s) < 16 || string(s[:3]) != "Yaz" {
		return nil, errNotClip
	}
	size := int(binary.BigEndian.Uint32(s[4:]))
	if size != clipSize {
		return nil, errNotClip
	}
	d := make([]byte, 0, size)
	s = s[16:]
	next := func() (byte, bool) {
		if len(s) == 0 {
			return 0, false
		}
		b := s[0]
		s = s[1:]
		return b, true
	}
	for len(d) < size {
		code, ok := next()
		for bit := 0; ok && bit < 8 && len(d) < size; bit++ {
			a, k := next()
			if !k {
				return nil, errNotClip
			}
			if code&(0x80>>bit) != 0 {
				d = append(d, a)
				continue
			}
			b, k := next()
			n := int(a>>4) + 2
			if a>>4 == 0 && k {
				var c byte
				c, k = next()
				n = int(c) + 18
			}
			at := len(d) - (int(a&15)<<8 | int(b)) - 1
			if !k || at < 0 {
				return nil, errNotClip
			}
			for ; n > 0 && len(d) < size; n-- {
				d = append(d, d[at])
				at++
			}
		}
		if !ok {
			return nil, errNotClip
		}
	}
	return d, nil
}

// yaz1 packs data the way the game does.
func yaz1(d []byte) []byte {
	out := append([]byte("Yaz1"), 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	binary.BigEndian.PutUint32(out[4:], uint32(len(d)))
	seen := map[[3]byte][]int{}
	for pos := 0; pos < len(d); {
		at := len(out)
		out = append(out, 0)
		for bit := 0; bit < 8 && pos < len(d); bit++ {
			best, from := 0, 0
			if pos+3 <= len(d) {
				list := seen[[3]byte(d[pos:])]
				for i := len(list) - 1; i >= 0 && i >= len(list)-64 && pos-list[i] <= 0x1000; i-- {
					n := 0
					for n < 273 && pos+n < len(d) && d[list[i]+n] == d[pos+n] {
						n++
					}
					if n > best {
						best, from = n, list[i]
					}
				}
			}
			if best < 3 {
				best = 1
				out[at] |= 0x80 >> bit
				out = append(out, d[pos])
			} else {
				back := pos - from - 1
				if best >= 18 {
					out = append(out, byte(back>>8), byte(back), byte(best-18))
				} else {
					out = append(out, byte(best-2)<<4|byte(back>>8), byte(back))
				}
			}
			for ; best > 0; best-- {
				if pos+3 <= len(d) {
					k := [3]byte(d[pos:])
					seen[k] = append(seen[k], pos)
				}
				pos++
			}
		}
	}
	return out
}

func text16(b []byte) string {
	var u []uint16
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.BigEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 0xFFFD || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069 {
			return -1
		}
		return r
	}, string(utf16.Decode(u))))
}

func f32(b []byte) float32 { return math.Float32frombits(binary.BigEndian.Uint32(b)) }

// parseClip reads an unpacked clip and checks that the retail game could have made it.
func parseClip(d []byte) (*clip, error) {
	be := binary.BigEndian
	if len(d) != clipSize || string(d[:4]) != "MCL." {
		return nil, errNotClip
	}
	r := d[8:]
	if be.Uint32(d[4:]) != crc32.ChecksumIEEE(r) || be.Uint32(r) != crc32.ChecksumIEEE(r[4:]) {
		return nil, errors.New("damaged clip")
	}
	id := int(int32(be.Uint32(r[8:])))
	if id < 0 || id >= len(catalog.Songs) {
		return nil, fmt.Errorf("unknown song %d", id)
	}
	c := &clip{Song: &catalog.Songs[id]}
	tempo, style, stage := int(r[0x10]), int(r[0x11]), int(r[0x13])
	if tempo >= len(c.Song.Tempo) {
		return nil, fmt.Errorf("unknown tempo %d", tempo)
	}
	c.BPM = float64(c.Song.BPM) * c.Song.Tempo[tempo]
	c.Created = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(be.Uint64(r[0x18:])/60750) * time.Millisecond)
	stageArt := 0
	for _, s := range catalog.Stages {
		if s.ID == stage {
			c.Stage, stageArt = s.Name, s.Art
		}
	}
	if stageArt == 0 {
		if stage > 10 {
			return nil, fmt.Errorf("unknown stage %d", stage)
		}
		c.Stage, stageArt = "Electro Stage", 1 // what the game falls back to
	}
	if err := c.readParts(r, style); err != nil {
		return nil, err
	}
	if err := c.readJacket(r, stageArt); err != nil {
		return nil, err
	}
	// The last motion sample falls a little after the song ends. Custom songs swapped in under a retail song's
	// number almost always have another length.
	if song := c.Song.Beats * ticksBeat; c.length != 0 && (c.length < song || c.length > song+c.Song.Intro+32*ticksBeat) {
		return nil, fmt.Errorf("%w: %d ticks long, %s is %d", errCustom, c.length, c.Song.Title, song)
	}
	c.Band = bandName(c.Parts, be.Uint32(r[0xFD3C:]))

	// The same clip gets a new checksum and a couple of new flags each time it is sent.
	h := bytes.Clone(r[8:])
	h[0xFC55-8], h[0xFD43-8] = 0, 0
	sum := sha256.Sum256(h)
	c.hash = hex.EncodeToString(sum[:])
	return c, nil
}

var errCustom = errors.New("custom song")

func (c *clip) readParts(r []byte, style int) error {
	be := binary.BigEndian
	for role := range 6 {
		t := r[trackAt+role*trackSize:][:trackSize]
		tute, empty := be.Uint32(t[0x287C:]) != 0, be.Uint32(t[0x2880:]) != 0
		if empty && !tute {
			continue
		}
		p := part{Role: role, RoleName: roleNames[role], Tute: tute, Instrument: int(t[0x74]), leader: t[0x2884]}
		if tute {
			p.Player = catalog.Tutes[role].Name
			p.Instrument = int(t[0x2885])
			if p.Instrument == 0xFF {
				if style < 1 || style > len(styleInstruments) || styleInstruments[style-1][role] < 0 {
					continue
				}
				p.Instrument = styleInstruments[style-1][role]
			}
		} else {
			p.Player, p.mii, p.female = text16(t[0xC:0x22]), cleanMii(t[0x22:0x22+74]), be.Uint32(t[0x70:]) != 0
			if p.Player == "" {
				p.Player = "Mii"
			}
			last, err := lastTick(t[0x7C:0x287C])
			if err != nil {
				return fmt.Errorf("part %d: %w", role, err)
			}
			c.length = max(c.length, last)
		}
		if p.Instrument >= len(catalog.Instruments) {
			return fmt.Errorf("%w: unknown instrument %d", errCustom, p.Instrument)
		}
		p.Name = catalog.Instruments[p.Instrument].Name
		c.Parts = append(c.Parts, p)
	}
	if len(c.Parts) == 0 {
		return errors.New("nobody plays in this clip")
	}
	return nil
}

func (c *clip) readJacket(r []byte, stageArt int) error {
	j := r[jacketAt:]
	c.jacket = jacket{Background: int(j[0xE0]), Frame: int(j[0xE1]), stageArt: stageArt}
	if c.jacket.Background > 14 || c.jacket.Frame > 14 {
		return fmt.Errorf("%w: cover %d/%d isn't in the game", errCustom, c.jacket.Background, c.jacket.Frame)
	}
	for i := range 6 {
		m := member{X: f32(j[i*12:]), Y: f32(j[i*12+4:]), Z: f32(j[i*12+8:]), Pitch: f32(j[0x48+i*12:]), Yaw: f32(j[0x48+i*12+4:]), Tilt: f32(j[0x48+i*12+8:]),
			Who: i, Head: j[0xC0+i] != 0, Pose: int(int32(binary.BigEndian.Uint32(j[0xA8+i*4:]))), Scale: f32(j[0xC8+i*4:])}
		for _, f := range []float32{m.X, m.Y, m.Z, m.Pitch, m.Yaw, m.Tilt, m.Scale} {
			if math.IsNaN(float64(f)) || math.Abs(float64(f)) > 10000 {
				return errors.New("damaged cover")
			}
		}
		if int32(binary.BigEndian.Uint32(j[0x90+i*4:])) >= 0 { // -1 is an empty part
			c.jacket.Members = append(c.jacket.Members, m)
		}
	}
	return nil
}

// lastTick walks a part's recorded moves. The layout matches read_events in engine/engine.c.
func lastTick(d []byte) (int, error) {
	pos, bad := 0, false
	bits := func(n int) (v int) {
		for ; n > 0; n-- {
			v <<= 1
			if pos < len(d)*8 {
				v |= int(d[pos>>3]>>(7-pos&7)) & 1
			} else {
				bad = true
			}
			pos++
		}
		return v
	}
	t, mode := 0, -1
	flagBits := map[int]int{2: 12, 4: 6}
	for !bad {
		prev := t
		if bits(1) == 1 {
			t += bits(3)
		} else if bits(1) == 1 {
			t += bits(4)
		} else if t = bits(15); t == 0 {
			return prev, nil
		}
		if t < prev {
			return 0, errors.New("moves out of order")
		}
		kind := 0
		for !bad && bits(1) == 0 {
			kind++
		}
		switch kind {
		case 0:
			if mode == 3 {
				bits(15)
			} else {
				bits(30)
			}
		case 1:
			bits(9)
			if mode == 0 || mode == 3 {
				bits(10)
			}
			bits(max(4, flagBits[mode]))
		case 2:
			bits(4)
		case 3:
			bits(2)
			if mode == 2 {
				bits(6)
			}
		case 4:
			bits(2)
		case 5:
			bits(5)
		case 6:
		case 7:
			bits(32)
			mode = bits(4)
			bits(6)
		default:
			bad = true
		}
	}
	return 0, errors.New("damaged moves")
}

// bandName names the band as the game does: a pattern picked by the clip's own seed and the size of the band,
// around the leader's name.
func bandName(parts []part, seed uint32) string {
	lead, second := -1, -1
	for i, p := range parts {
		if !p.Tute && p.leader == 0 {
			lead = i
		}
		if !p.Tute && p.leader == 1 {
			second = i
		}
	}
	if lead < 0 {
		lead = 0
		for i, p := range parts {
			if !p.Tute {
				lead = i
				break
			}
		}
	}
	n, choices := len(parts), 5
	if second < 0 && n == 2 {
		second = 1 - lead
	}
	switch n {
	case 2:
		choices = 3
	case 6:
		choices = 8
	}
	pick := int((seed*0x10DCD + 1) >> 16 * uint32(choices) >> 16)
	id := pick + (n-1)*5
	if n == 2 && pick == 2 && second >= 0 {
		switch a, b := parts[lead].female, parts[second].female; {
		case !a && !b:
			id = 7
		case a && b:
			id = 8
		default:
			id = 9
		}
	}
	format, ok := catalog.Bands[fmt.Sprint(id)]
	if !ok {
		format = "The %s Band"
	}
	return strings.Replace(format, "%s", parts[lead].Player, 1)
}

// cleanMii copies Mii data without what ties it to a person's console: the ID naming the console that made it,
// the creator's name and the birthday.
func cleanMii(d []byte) []byte {
	m := bytes.Clone(d)
	// 0x18 is the Mii's own ID and 0x1C its console's. They stay non-zero and depend only on the face and name.
	birthday := binary.BigEndian.Uint16(m) &^ 0x3FE0
	binary.BigEndian.PutUint16(m, birthday)
	clear(m[0x18:0x20])
	clear(m[0x36:0x4A])
	sum := sha256.Sum256(m)
	copy(m[0x18:0x20], sum[:8])
	m[0x18] = m[0x18]&0x1F | 0x80
	return m
}

// cleanClip returns the clip with every Mii cleaned and its checksums redone. This is the copy the site keeps,
// hands out and mails.
func cleanClip(d []byte) []byte {
	d = bytes.Clone(d)
	r := d[8:]
	for role := range 6 {
		t := r[trackAt+role*trackSize:]
		if bytes.Equal(t[0x22:0x22+74], make([]byte, 74)) {
			continue
		}
		m := cleanMii(t[0x22 : 0x22+74])
		copy(t[0x22:], m)
		copy(t[0:8], m[0x18:0x20])
	}
	// The audience: up to 32 Mii IDs, which carry the ID of the console each was made on.
	for i, n := 0x624, uint32(1); i+12 <= trackAt; i, n = i+12, n+1 {
		if binary.BigEndian.Uint64(r[i:]) != 0 {
			binary.BigEndian.PutUint32(r[i:], 0x80000000|n)
			binary.BigEndian.PutUint32(r[i+4:], 0x57694D75)
		}
	}
	binary.BigEndian.PutUint32(r, crc32.ChecksumIEEE(r[4:]))
	binary.BigEndian.PutUint32(d[4:], crc32.ChecksumIEEE(r))
	return d
}
