// Package wpf builds the WiiConnect24 files of the PMD: Adventure Squad WiiWare games
// (nwcs.wapp.wii.com/wpf/): the monthly legendary event (massproduction.enc) and the
// Wii Message Board letters announcing it (message_wp{f,h,a}{j,e}.enc).
package wpf

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

//go:embed data
var data embed.FS

// Built-in events 1-4 (Mew, Darkrai, Jirachi, Palkia), one per month from January.
var rotation = [4]int{2, 3, 4, 1}

// Event returns the event of the given month.
func Event(m time.Month) int { return rotation[(int(m)-1)%len(rotation)] }

// Period returns when the event of now's month runs.
func Period(now time.Time) (start, end time.Time) {
	y, m, _ := now.Date()
	start = time.Date(y, m, 1, 0, 0, 0, 0, now.Location())
	end = time.Date(y, m+1, 0, 23, 58, 0, 0, now.Location())
	return
}

// The event file holds one 27.25 byte record per dungeon; these are the bit positions of
// the first one's start date and the distance to the next.
const (
	dateBit    = 122
	recordBits = 218
	endBit     = 48 // end date, relative to the start date
)

func putBits(buf []byte, off, width, v int) {
	for i := 0; i < width; i++ {
		mask := byte(1) << ((off + i) % 8)
		buf[(off+i)/8] &^= mask
		if v>>i&1 != 0 {
			buf[(off+i)/8] |= mask
		}
	}
}

// eventData returns the unsigned massproduction data.
func eventData(event int, start, end time.Time) ([]byte, error) {
	buf, err := data.ReadFile(fmt.Sprintf("data/event%d.bin", event))
	if err != nil {
		return nil, err
	}
	for r := 0; r < 3; r++ {
		for i, t := range []time.Time{start, end} {
			off := dateBit + r*recordBits + i*endBit
			putBits(buf, off, 6, t.Minute())
			putBits(buf, off+8, 5, t.Hour())
			putBits(buf, off+16, 5, t.Day())
			putBits(buf, off+24, 4, int(t.Month())-1)
			putBits(buf, off+32, 12, t.Year())
		}
	}
	return buf, nil
}

// Title ID letters in X-Wii-AppID: WPF, WPH, WPA.
var appIDs = map[byte]string{'f': "5750464A", 'h': "5750484A", 'a': "5750414A"}

// letter returns the unsigned Message Board letter for one game and language ('j' or 'e').
func letter(event int, game, lang byte, start, end time.Time) ([]byte, error) {
	name := fmt.Sprintf("data/mail%d%c", event, lang)
	eml, err := data.ReadFile(name + ".eml")
	if err != nil {
		return nil, err
	}
	txt, err := data.ReadFile(name + ".txt")
	if err != nil {
		return nil, err
	}
	const layout = "2006/01/02 15:04"
	s, e := start.Format(layout), end.Format(layout)
	if lang == 'j' && event == 2 {
		s, e = strings.Replace(s, " ", "\u3000", 1), strings.Replace(e, " ", "\u3000", 1)
	}
	text := strings.NewReplacer("{{START}}", s, "{{END}}", e).Replace(string(txt))

	var u []byte
	for _, c := range utf16.Encode([]rune(text)) {
		u = binary.BigEndian.AppendUint16(u, c)
	}
	b64 := base64.StdEncoding.EncodeToString(u)
	var lines []string
	for len(b64) > 76 {
		lines, b64 = append(lines, b64[:76]), b64[76:]
	}
	eml = bytes.Replace(eml, []byte("{{BODY}}"), []byte(strings.Join(append(lines, b64), "\r\n")), 1)
	return bytes.Replace(eml, []byte("3-"+appIDs['f']), []byte("3-"+appIDs[game]), 1), nil
}

// seal signs and encrypts plain into the WiiConnect24 container.
func seal(plain, aesKey []byte, key *rsa.PrivateKey) ([]byte, error) {
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum(plain)
	sig, err := rsa.SignPKCS1v15(nil, key, crypto.SHA1, sum[:])
	if err != nil {
		return nil, err
	}
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	out := make([]byte, 48, 48+len(iv)+len(sig)+len(plain))
	copy(out, "WC24")
	out[7] = 1  // version
	out[12] = 1 // encrypted
	out = append(append(out, iv...), sig...)
	body := make([]byte, len(plain))
	cipher.NewOFB(block, iv).XORKeyStream(body, plain) //nolint:staticcheck // the format is AES-OFB
	return append(out, body...), nil
}

// Server builds the files. KeyDir holds pkmndungeon.bin (AES) and pkmndungeon.pem (RSA).
type Server struct {
	KeyDir string

	mu    sync.Mutex
	month string
	files map[string][]byte // cached, so the bytes don't change within a month
}

func (s *Server) keys() ([]byte, *rsa.PrivateKey, error) {
	aesKey, err := os.ReadFile(filepath.Join(s.KeyDir, "pkmndungeon.bin"))
	if err != nil {
		return nil, nil, err
	}
	raw, err := os.ReadFile(filepath.Join(s.KeyDir, "pkmndungeon.pem"))
	if err != nil {
		return nil, nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, nil, fmt.Errorf("pkmndungeon.pem: not PEM")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	return aesKey, key, err
}

func plain(name string, start, end time.Time) ([]byte, error) {
	event := Event(start.Month())
	if name == "massproduction.enc" {
		return eventData(event, start, end)
	}
	var game, lang byte
	if n, _ := fmt.Sscanf(name, "message_wp%c%c.enc", &game, &lang); n != 2 ||
		name != fmt.Sprintf("message_wp%c%c.enc", game, lang) || appIDs[game] == "" || (lang != 'j' && lang != 'e') {
		return nil, os.ErrNotExist
	}
	return letter(event, game, lang, start, end)
}

// File returns the named file for day now and when it last changed. Unknown names give os.ErrNotExist.
func (s *Server) File(name string, now time.Time) ([]byte, time.Time, error) {
	start, end := Period(now)
	month := start.Format("2006-01")

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.month != month {
		s.month, s.files = month, map[string][]byte{}
	}
	if f, ok := s.files[name]; ok {
		return f, start, nil
	}
	p, err := plain(name, start, end)
	if err != nil {
		return nil, start, err
	}
	aesKey, key, err := s.keys()
	if err != nil {
		return nil, start, fmt.Errorf("keys: %v", err) // %v: a missing key is not a missing file
	}
	f, err := seal(p, aesKey, key)
	if err != nil {
		return nil, start, err
	}
	s.files[name] = f
	return f, start, nil
}
