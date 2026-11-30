// Package acww builds Animal Crossing: Wild World's WFC letter (forest_mail_USA.bin on axing.nintendowifi.net).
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

// Build returns the signed letter file.
func Build(l Letter, serial uint16) ([]byte, error) {
	buf := append([]byte(nil), template...)
	if len(buf) != mailSize {
		return nil, fmt.Errorf("template is %#x bytes", len(buf))
	}
	for _, f := range []struct {
		off, size int
		text      string
	}{{0x34, 0x18, "Dear ,"}, {0x4C, 0x80, l.Body}, {0xCC, 0x20, l.Closing}} {
		if err := putText(buf[f.off:f.off+f.size], f.text); err != nil {
			return nil, err
		}
	}
	binary.LittleEndian.PutUint16(buf[0xF0:], l.Item)
	binary.LittleEndian.PutUint16(buf[mailSerial:], serial)
	clear(buf[mailHash : mailHash+hashLen])
	mac := hmac.New(md5.New, hmacKey)
	mac.Write(buf)
	copy(buf[mailHash:], mac.Sum(nil))
	return buf, nil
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

// Mailbox serves the current letter. The game ignores a letter whose serial equals the last one it saw,
// so the serial goes up by one each time a new letter starts and is kept in StatePath.
type Mailbox struct {
	StatePath string
	// OnNewLetter is called once when a new letter starts being served.
	OnNewLetter func(l Letter, serial uint16)

	mu   sync.Mutex
	date string
	file []byte
}

type state struct {
	Serial uint16 `json:"serial"`
	Date   string `json:"date"` // start date of the letter that serial belongs to
}

// Letter returns the signed file for day now.
func (mb *Mailbox) Letter(now time.Time) ([]byte, error) {
	l, start := Current(now)
	date := start.Format(time.DateOnly)

	mb.mu.Lock()
	defer mb.mu.Unlock()
	if mb.date == date {
		return mb.file, nil
	}

	var st state
	if data, err := os.ReadFile(mb.StatePath); err == nil {
		if err := json.Unmarshal(data, &st); err != nil {
			return nil, fmt.Errorf("%s: %w", mb.StatePath, err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	isNew := st.Date != date
	if isNew {
		st.Serial++
		if st.Serial == 0 {
			st.Serial = 1
		}
		st.Date = date
	}
	file, err := Build(l, st.Serial)
	if err != nil {
		return nil, err
	}
	if isNew {
		data, _ := json.Marshal(st)
		if err := os.MkdirAll(filepath.Dir(mb.StatePath), 0o755); err != nil {
			return nil, err
		}
		tmp := mb.StatePath + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, mb.StatePath); err != nil {
			return nil, err
		}
		if mb.OnNewLetter != nil {
			mb.OnNewLetter(l, st.Serial)
		}
	}
	mb.date, mb.file = date, file
	return file, nil
}
