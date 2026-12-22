// Package acww builds Animal Crossing: Wild World's WFC downloads: the letter (forest_mail_*.bin) and the
// bulletin board notice (forest_bbs_*.bin) of the USA and European versions, on axing.nintendowifi.net.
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
	mailSize   = 0x108
	mailSerial = 0xF4
	mailHash   = 0xF6
	hashLen    = 0x10
	nameAt     = 0xEC // where in the greeting the game inserts the player's name

	bbsSize   = 0xD2
	bbsTextSz = 0xC0
	bbsSerial = 0xC0
	bbsHash   = 0xC2
)

// HMAC-MD5 key the game checks the file with (plain ASCII in the ARM9).
var hmacKey = []byte("HNANKTMSYNKASSNK")

var encode = func() map[rune]byte {
	m := map[rune]byte{}
	for i := len(chars) - 1; i > 0; i-- { // lowest byte wins for duplicate glyphs
		if r := []rune(chars[i]); len(r) == 1 {
			m[r[0]] = byte(i)
		}
	}
	return m
}()

func putText(buf []byte, text string) error {
	clear(buf)
	n := 0
	for _, r := range text {
		if r == '\r' {
			continue
		}
		b, ok := encode[r]
		if !ok {
			return fmt.Errorf("character %q has no Wild World encoding", r)
		}
		if n == len(buf) {
			return fmt.Errorf("%q does not fit in %d bytes", text, len(buf))
		}
		buf[n] = b
		n++
	}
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

// Build returns the signed letter file. lang is "USA" or one of the European languages.
func Build(l Letter, lang string, serial uint16) ([]byte, error) {
	buf := append([]byte(nil), template...)
	if len(buf) != mailSize {
		return nil, fmt.Errorf("template is %#x bytes", len(buf))
	}
	t, err := translate(l, lang)
	if err != nil {
		return nil, err
	}
	for _, f := range []struct {
		off, size int
		text      string
	}{{0x34, 0x18, t.greeting + " ,"}, {0x4C, 0x80, t.body}, {0xCC, 0x20, t.closing}} {
		if err := putText(buf[f.off:f.off+f.size], f.text); err != nil {
			return nil, err
		}
	}
	buf[nameAt] = byte(len([]rune(t.greeting)) + 1)
	binary.LittleEndian.PutUint16(buf[0xF0:], l.Item)
	binary.LittleEndian.PutUint16(buf[mailSerial:], serial)
	return sign(buf, mailHash), nil
}

// BuildBBS returns the signed bulletin board file, which carries the same message as the letter.
func BuildBBS(l Letter, lang string, serial uint16) ([]byte, error) {
	t, err := translate(l, lang)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, bbsSize)
	if err := putText(buf[:bbsTextSz], t.body); err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint16(buf[bbsSerial:], serial)
	return sign(buf, bbsHash), nil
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
