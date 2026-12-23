package sake

import (
	"crypto/rc4"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/database"
)

func isBandBros(name string) bool {
	return strings.EqualFold(name, "bandbrosds") || strings.EqualFold(name, "bandbrosEUds")
}

var bandBrosSerialRe = regexp.MustCompile(`serialid\s*=\s*(-?\d+)`)

// defaultBandBrosInfo is the bbdx_info record for the console named in the search filter. The documented fields
// (serialid, stat, message) have unknown defaults, so stat is 1 and message is empty.
func defaultBandBrosInfo(gameID int, owner int32, filter string) database.SakeRecord {
	serial := "0"
	if m := bandBrosSerialRe.FindStringSubmatch(filter); m != nil {
		serial = m[1]
	}
	return database.SakeRecord{GameId: gameID, OwnerId: owner, TableId: "bbdx_info", Fields: map[string]database.SakeField{
		"serialid": {Type: database.SakeFieldTypeInt, Value: serial},
		"stat":     {Type: database.SakeFieldTypeInt, Value: "1"}, // 0 makes the game report a communication error
		"message":  {Type: database.SakeFieldTypeUnicodeString, Value: ""},
	}}
}

var bandBrosSongRe = regexp.MustCompile(`^S(\d{10})(_PR)?\.bin$`)

// BandBrosSongFile returns the uploaded song for a DLS1 file name S<record id>[_PR].bin. The original backend
// mirrored every uploaded song to DLS1 under its bbdx_scores record id; the preview (_PR) is the same file.
func BandBrosSongFile(name string) ([]byte, bool) {
	m := bandBrosSongRe.FindStringSubmatch(name)
	if m == nil {
		return nil, false
	}
	id, err := strconv.ParseInt(m[1], 10, 32)
	if err != nil {
		return nil, false
	}
	records, err := db.GetSakeRecords(common.GetGameIDOrPanic("bandbrosEUds"), nil, "bbdx_scores", []int32{int32(id)}, nil, "")
	if err != nil || len(records) == 0 {
		return nil, false
	}
	fileID := strings.TrimSpace(records[0].Fields["filestore"].Value)
	if _, err := strconv.ParseUint(fileID, 10, 32); err != nil {
		return nil, false
	}
	data, err := os.ReadFile(filepath.Join(mvdkFileDir, fileID))
	if err != nil {
		return nil, false
	}
	return bandBrosDownload(data, int32(id))
}

// BandBrosRawSong returns a song as the game saves it, for the song site's player. Players' uploads are in the
// file store; Nintendo's songs are the encrypted downloads under dlcDir.
func BandBrosRawSong(id int32, dlcDir string) ([]byte, bool) {
	records, err := db.GetSakeRecords(common.GetGameIDOrPanic("bandbrosEUds"), nil, "bbdx_scores", []int32{id}, nil, "")
	if err != nil || len(records) == 0 {
		return nil, false
	}
	if fileID := strings.TrimSpace(records[0].Fields["filestore"].Value); fileID != "" {
		if _, err := strconv.ParseUint(fileID, 10, 32); err == nil {
			if data, err := os.ReadFile(filepath.Join(mvdkFileDir, fileID)); err == nil {
				return data, true
			}
		}
	}
	data, err := os.ReadFile(filepath.Join(dlcDir, fmt.Sprintf("S%010d.bin", id)))
	if err != nil {
		return nil, false
	}
	return bandBrosOpen(data, id)
}

// bandBrosOpen undoes bandBrosDownload.
func bandBrosOpen(data []byte, id int32) ([]byte, bool) {
	if len(data) < 4+128+4 {
		return nil, false
	}
	body := append([]byte(nil), data[4:len(data)-128]...)
	c, err := rc4.NewCipher([]byte(fmt.Sprintf("%010d", id)))
	if err != nil {
		return nil, false
	}
	c.XORKeyStream(body, body)
	return lz10Decompress(body)
}

func lz10Decompress(src []byte) ([]byte, bool) {
	if len(src) < 4 || src[0] != 0x10 {
		return nil, false
	}
	n := int(src[1]) | int(src[2])<<8 | int(src[3])<<16
	if n > 1<<16 {
		return nil, false
	}
	out := make([]byte, 0, n)
	for i := 4; len(out) < n; {
		if i >= len(src) {
			return nil, false
		}
		flags := src[i]
		i++
		for bit := 0; bit < 8 && len(out) < n; bit++ {
			if flags&(0x80>>bit) == 0 {
				if i >= len(src) {
					return nil, false
				}
				out = append(out, src[i])
				i++
				continue
			}
			if i+1 >= len(src) {
				return nil, false
			}
			length, back := int(src[i]>>4)+3, (int(src[i]&0x0F)<<8|int(src[i+1]))+1
			i += 2
			if back > len(out) {
				return nil, false
			}
			for range length {
				out = append(out, out[len(out)-back])
			}
		}
	}
	return out[:n], true
}

// bandBrosDownload turns an uploaded song into the file the game downloads: [u32 length][RC4(LZ10(song))][128 byte
// signature slot]. The game keys RC4 with the record id as ten digits. A real signature needs the original server's
// private key, so the slot is zeroed and the game needs a patched signature check.
func bandBrosDownload(song []byte, id int32) ([]byte, bool) {
	body := lz10Compress(song)
	if len(body)+4+128 > 0x7F00 {
		return nil, false
	}
	c, err := rc4.NewCipher([]byte(fmt.Sprintf("%010d", id)))
	if err != nil {
		return nil, false
	}
	c.XORKeyStream(body, body)
	out := make([]byte, 4, 4+len(body)+128)
	binary.LittleEndian.PutUint32(out, uint32(4+len(body)+128))
	out = append(out, body...)
	return append(out, make([]byte, 128)...), true
}

// lz10Compress is a greedy Nintendo LZ77 (type 0x10) compressor.
func lz10Compress(src []byte) []byte {
	out := []byte{0x10, byte(len(src)), byte(len(src) >> 8), byte(len(src) >> 16)}
	heads := map[[3]byte][]int{}
	for i := 0; i < len(src); {
		flagAt := len(out)
		out = append(out, 0)
		for bit := 0; bit < 8 && i < len(src); bit++ {
			bestLen, bestDisp := 0, 0
			if i+3 <= len(src) {
				key := [3]byte{src[i], src[i+1], src[i+2]}
				cands := heads[key]
				for k := len(cands) - 1; k >= 0 && k >= len(cands)-64; k-- {
					j := cands[k]
					if i-j > 4096 {
						break
					}
					n := 3
					for n < 18 && i+n < len(src) && src[j+n] == src[i+n] {
						n++
					}
					if n > bestLen {
						bestLen, bestDisp = n, i-j
					}
				}
			}
			step := 1
			if bestLen >= 3 {
				out[flagAt] |= 0x80 >> bit
				out = append(out, byte((bestLen-3)<<4|(bestDisp-1)>>8), byte(bestDisp-1))
				step = bestLen
			} else {
				out = append(out, src[i])
			}
			for e := i; e < i+step && e+3 <= len(src); e++ {
				key := [3]byte{src[e], src[e+1], src[e+2]}
				heads[key] = append(heads[key], e)
			}
			i += step
		}
	}
	return out
}

// bandBrosCodes holds the two-character code the game uses for each ASCII character 0x20..0x7e in the song
// title and creator name fields (from the lookup table in the game's overlay 18); the game decodes the stored
// string two characters at a time.
var bandBrosCodes = [95]string{
	"  ", "!0", "$1", "#0", "$0", "$2", "&0", "$3",
	"(0", ")0", "*0", "+0", "Co", "M1", ".0", "$4",
	"@0", "@1", "@2", "@3", "@4", "@5", "@6", "@7",
	"@8", "@9", ":0", ";0", "<0", "$5", ">0", "?0",
	">1", "@A", "B0", "C0", "D0", "@E", "F0", "G0",
	"H0", "@I", "J0", "K0", "L0", "M0", "N0", "@O",
	"P0", "Q0", "R0", "S0", "T0", "@U", "V0", "W0",
	"X0", "Y0", "Z0", "K3", "$6", "K4", "$7", "$8",
	"$9", "@a", "b0", "c0", "d0", "@e", "f0", "g0",
	"h0", "@i", "j0", "k0", "l0", "m0", "n0", "@o",
	"p0", "q0", "r0", "s0", "t0", "@u", "v0", "w0",
	"x0", "y0", "z0", "{0", "|0", "}0", "~0",
}

// bandBrosEncode returns s in the game's two-character-per-letter form, skipping characters it has no code for.
func bandBrosEncode(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r <= 0x7e {
			b.WriteString(bandBrosCodes[r-0x20])
		}
	}
	return b.String()
}

// fillBandBrosNames sets an empty song_name from the title the game stores at the start of the uploaded song
// (the game itself sends it empty; the original backend filled it in).
func fillBandBrosNames(game, table string, fields map[string]database.SakeField) {
	if !isBandBros(game) || table != "bbdx_scores" || fields["song_name"].Value != "" {
		return
	}
	fileID := strings.TrimSpace(fields["filestore"].Value)
	if _, err := strconv.ParseUint(fileID, 10, 32); err != nil {
		return
	}
	data, err := os.ReadFile(filepath.Join(mvdkFileDir, fileID))
	if err != nil {
		return
	}
	title, _, _ := strings.Cut(string(data[:min(len(data), 32)]), "\x00")
	fields["song_name"] = database.SakeField{Type: database.SakeFieldTypeAsciiString, Value: bandBrosEncode(title)}
}

var bandBrosDecodeMap = func() map[string]byte {
	m := make(map[string]byte, len(bandBrosCodes))
	for i, c := range bandBrosCodes {
		m[c] = byte(0x20 + i)
	}
	return m
}()

// BandBrosDecode is the reverse of bandBrosEncode. Pairs it does not know are dropped.
func BandBrosDecode(s string) string {
	var b strings.Builder
	for i := 0; i+1 < len(s); i += 2 {
		if c, ok := bandBrosDecodeMap[s[i:i+2]]; ok {
			b.WriteByte(c)
		}
	}
	return b.String()
}
