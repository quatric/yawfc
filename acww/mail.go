// Package acww builds Animal Crossing: Wild World's WFC downloads: the letter (forest_mail_*.bin) and the
// bulletin board notice (forest_bbs_*.bin) of every version: USA and Europe on axing.nintendowifi.net,
// Japan and Korea on www.nintendo.co.jp.
package acww

import (
	"crypto/hmac"
	"crypto/md5"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Letter is one scheduled letter: sent from (Month, Day) until the next scheduled one.
type Letter struct {
	Month, Day int
	ItemName   string
	Item       uint16
	Closing    string
	Body       string
}

// A retail letter; Build keeps its sender/recipient header and replaces the text, gift and serial.
//
//go:embed template_mail_USA.bin
var template []byte

const (
	hashLen = 0x10
)

// HMAC-MD5 key the game checks the file with (plain ASCII in the ARM9).
var hmacKey = []byte("HNANKTMSYNKASSNK")

func byteCodes(table [256]string) map[rune]uint16 {
	m := map[rune]uint16{}
	for i := len(table) - 1; i > 0; i-- { // lowest byte wins for duplicate glyphs
		if r := []rune(table[i]); len(r) == 1 {
			m[r[0]] = uint16(i)
		}
	}
	return m
}

var western, japanese = byteCodes(chars), byteCodes(jpChars)

// The game's Japanese punctuation is half width or ASCII.
func init() {
	for full, half := range map[rune]rune{'！': '!', '？': '?', '・': '･', '～': '~', '　': ' ', '「': '｢', '」': '｣'} {
		japanese[full] = japanese[half]
	}
}

// format is one version's file layout; offsets are bytes. A letter is a header with the sender and
// recipient, the greeting, body and closing, four bytes starting with the position in the greeting
// where the game inserts the player's name, the gift, two more bytes, the serial and the hash.
type format struct {
	codes                   map[rune]uint16 // nil: the text is UTF-16
	greeting, body, closing int
	nameAt, size            int
	bbsText                 int // size of the board notice's text
}

// Offsets from the game's letter routines: USA 0x20653f4 and 0x20659a0, Japan 0x2065654 and 0x2065c10,
// Korea 0x2065db8 and 0x20663d4.
var (
	westernFormat  = format{western, 0x34, 0x4C, 0xCC, 0xEC, 0x108, 0xC0}
	japaneseFormat = format{japanese, 0x2C, 0x36, 0x76, 0x86, 0xA0, 0x60}
	koreanFormat   = format{nil, 0x44, 0x58, 0xD8, 0xF8, 0x114, 0xC0}
)

func formatOf(lang string) format {
	switch lang {
	case "JPN":
		return japaneseFormat
	case "KOR":
		return koreanFormat
	}
	return westernFormat
}

func (f format) put(buf []byte, text string) error {
	clear(buf)
	width := 1
	if f.codes == nil {
		width = 2
	}
	n := 0
	for _, r := range text {
		if r == '\r' {
			continue
		}
		c, ok := uint16(r), r <= 0xFFFF
		if f.codes != nil {
			c, ok = f.codes[r]
		}
		if !ok {
			return fmt.Errorf("character %q has no Wild World encoding", r)
		}
		if n == len(buf) {
			return fmt.Errorf("%q does not fit in %d bytes", text, len(buf))
		}
		if width == 2 {
			binary.LittleEndian.PutUint16(buf[n:], c)
		} else {
			buf[n] = byte(c)
		}
		n += width
	}
	return nil
}

// header fills in the sender and recipient of a Japanese or Korean letter, with the ids and flags of
// the retail USA letter the western template comes from.
func (f format) header(buf []byte, town, sender string) error {
	ref := (f.greeting - 0x0C) / 4 // u16 id, then the name
	at := 4
	put := func(id uint16, name string) error {
		binary.LittleEndian.PutUint16(buf[at:], id)
		err := f.put(buf[at+2:at+ref], name)
		at += ref
		return err
	}
	flags := func(a, b uint16) {
		binary.LittleEndian.PutUint16(buf[at:], a)
		binary.LittleEndian.PutUint16(buf[at+2:], b)
		at += 4
	}
	for _, p := range []struct {
		id    uint16
		name  string
		a, b  uint16
		after bool
	}{{0xC1BD, town, 0, 0, false}, {0x5C04, "", 0, 3, true}, {0xC1BD, town, 0, 0, false}, {0x81D4, sender, 1, 2, true}} {
		if err := put(p.id, p.name); err != nil {
			return err
		}
		if p.after {
			flags(p.a, p.b)
		}
	}
	copy(buf[f.nameAt:], template[westernFormat.nameAt:westernFormat.size-0x14]) // paper and font bytes
	return nil
}

// sign fills in the HMAC at buf[off:], computed with those bytes zeroed.
func sign(buf []byte, off int) []byte {
	clear(buf[off : off+hashLen])
	mac := hmac.New(md5.New, hmacKey)
	mac.Write(buf)
	copy(buf[off:], mac.Sum(nil))
	return buf
}

// Build returns the signed letter file. lang is "USA", "JPN", "KOR" or one of the European languages.
func Build(l Letter, lang string, serial uint16) ([]byte, error) {
	t, err := translate(l, lang)
	if err != nil {
		return nil, err
	}
	f := formatOf(lang)
	var buf []byte
	if lang == "JPN" || lang == "KOR" {
		buf = make([]byte, f.size)
		if err := f.header(buf, t.town, t.sender); err != nil {
			return nil, err
		}
	} else {
		buf = append(buf, template...)
		if len(buf) != f.size {
			return nil, fmt.Errorf("template is %#x bytes", len(buf))
		}
	}
	for _, x := range []struct {
		from, to int
		text     string
	}{{f.greeting, f.body, t.greeting}, {f.body, f.closing, t.body}, {f.closing, f.nameAt, t.closing}} {
		if err := f.put(buf[x.from:x.to], x.text); err != nil {
			return nil, err
		}
	}
	buf[f.nameAt] = byte(t.nameAt)
	binary.LittleEndian.PutUint16(buf[f.nameAt+4:], l.Item)
	binary.LittleEndian.PutUint16(buf[f.size-0x14:], serial)
	return sign(buf, f.size-0x12), nil // two unused bytes follow the hash
}

// BuildBBS returns the signed bulletin board file, which carries the same message as the letter.
func BuildBBS(l Letter, lang string, serial uint16) ([]byte, error) {
	t, err := translate(l, lang)
	if err != nil {
		return nil, err
	}
	f := formatOf(lang)
	buf := make([]byte, f.bbsText+2+hashLen) // text, serial, hash
	if err := f.put(buf[:f.bbsText], t.body); err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint16(buf[f.bbsText:], serial)
	return sign(buf, f.bbsText+2), nil
}

// Current returns the letter being distributed on day now and the date it started.
func Current(now time.Time) (Letter, time.Time) {
	y, m, d := now.Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	var best Letter
	var bestDate time.Time
	for _, l := range schedule {
		start := time.Date(y, time.Month(l.Month), l.Day, 0, 0, 0, 0, time.UTC)
		if start.After(today) {
			start = start.AddDate(-1, 0, 0)
		}
		if start.After(bestDate) {
			best, bestDate = l, start
		}
	}
	return best, bestDate
}

// Mailbox serves the current letter and notice. The game ignores a file whose serial equals the last one it saw,
// so the serial goes up by one each time a new letter starts and is kept in StatePath.
type Mailbox struct {
	StatePath string
	// OnNewLetter is called once when a new letter starts being served.
	OnNewLetter func(l Letter, serial uint16)

	mu     sync.Mutex
	date   string
	serial uint16
}

type state struct {
	Serial uint16 `json:"serial"`
	Date   string `json:"date"` // start date of the letter that serial belongs to
}

// Letter returns the signed USA letter file for day now.
func (mb *Mailbox) Letter(now time.Time) ([]byte, error) { return mb.File(false, "USA", now) }

// File returns the signed letter file, or the board notice if bbs is set, for day now.
func (mb *Mailbox) File(bbs bool, lang string, now time.Time) ([]byte, error) {
	l, start := Current(now)
	serial, err := mb.advance(l, start.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	if bbs {
		return BuildBBS(l, lang, serial)
	}
	return Build(l, lang, serial)
}

// advance returns the serial of the letter l that started on date.
func (mb *Mailbox) advance(l Letter, date string) (uint16, error) {
	mb.mu.Lock()
	defer mb.mu.Unlock()
	if mb.date == date {
		return mb.serial, nil
	}

	var st state
	if data, err := os.ReadFile(mb.StatePath); err == nil {
		if err := json.Unmarshal(data, &st); err != nil {
			return 0, fmt.Errorf("%s: %w", mb.StatePath, err)
		}
	} else if !os.IsNotExist(err) {
		return 0, err
	}
	if st.Date != date {
		st.Serial++
		if st.Serial == 0 {
			st.Serial = 1
		}
		st.Date = date
		data, _ := json.Marshal(st)
		if err := os.MkdirAll(filepath.Dir(mb.StatePath), 0o755); err != nil {
			return 0, err
		}
		tmp := mb.StatePath + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return 0, err
		}
		if err := os.Rename(tmp, mb.StatePath); err != nil {
			return 0, err
		}
		if mb.OnNewLetter != nil {
			mb.OnNewLetter(l, st.Serial)
		}
	}
	mb.date, mb.serial = date, st.Serial
	return st.Serial, nil
}
