package nas

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

// Special ghosts for Mario Kart Wii.
//
// The game's WiiConnect24 download maindl_<region>_<lang>.ashx (from the race host, e.g.
// mariokartwii.race.gs.wiimmfi.de) is a distmap.bin: the competition, the Time Trial rankings and, optionally, a list of
// Special Ghosts. Nintendo's own files carried that list; Wiimmfi's has none. A routed client's maindl is answered by
// the upstream, so this adds the list on its way through: every .rkg in the specialghosts/ folder next to wwfc, named
// <id>.rkg (a non-zero number), becomes one list entry, at most ten, in ID order. A raw or Yaz0/Yaz1-compressed RKG both
// work. An entry holds the ID, the finish time in milliseconds, the driver's Mii with its CRC-16 and the course; the
// ghost itself is fetched by the game afterwards (see the Special Ghost sections of rksys.dat and distmap.bin on
// wiki.tockdom.com). With no folder, or an empty one, maindl passes through untouched.
const (
	specialGhostDir = "specialghosts"

	distmapMaxSize   = 0xBC00 // the largest distmap.bin the game accepts
	distmapListPtr   = 0x7F0  // offset (from the file start) and size of the Special Ghost list
	specialEntrySize = 0x80
	specialMaxCount  = 10
	rkgHeaderSize    = 0x88
)

// mainDLPath matches the WC24 download of the competition data, whatever region and language it names.
var mainDLPath = regexp.MustCompile(`^/raceservice/maindl_[a-z]+_[a-z]+\.ashx$`)

func isMarioKartMainDL(host, path string) bool {
	return isRaceServiceHost(host) && mainDLPath.MatchString(strings.ToLower(path))
}

// isRaceServiceHost reports whether host is Mario Kart Wii's race service, which the console asks for downloads, not for its login.
func isRaceServiceHost(host string) bool {
	return strings.HasPrefix(strings.ToLower(host), "mariokartwii.race.gs.")
}

var errBadRKG = errors.New("invalid RKG")

func bitsAt(buf []byte, start, n int) uint32 {
	var v uint32
	for i := 0; i < n; i++ {
		p := start + i
		v = v<<1 | uint32(buf[p/8]>>(7-p%8)&1)
	}
	return v
}

func crc16XModem(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// yaz0Decode decodes a Yaz0 or Yaz1 stream, the same format.
func yaz0Decode(data []byte) ([]byte, error) {
	if len(data) < 16 || (string(data[:4]) != "Yaz0" && string(data[:4]) != "Yaz1") {
		return nil, fmt.Errorf("%w: input data is not Yaz0/Yaz1", errBadRKG)
	}
	size := int(binary.BigEndian.Uint32(data[4:8]))
	if size > 1<<20 {
		return nil, fmt.Errorf("%w: input data too large", errBadRKG)
	}
	out := make([]byte, 0, size)
	src := 16
	corrupt := fmt.Errorf("%w: corrupt Yaz0 stream", errBadRKG)
	for len(out) < size {
		if src >= len(data) {
			return nil, corrupt
		}
		code := data[src]
		src++
		for bit := 0; bit < 8 && len(out) < size; bit++ {
			if code&(0x80>>bit) != 0 {
				if src >= len(data) {
					return nil, corrupt
				}
				out = append(out, data[src])
				src++
				continue
			}
			if src+1 >= len(data) {
				return nil, corrupt
			}
			b1, b2 := int(data[src]), int(data[src+1])
			src += 2
			dist := ((b1&0x0F)<<8 | b2) + 1
			n := b1 >> 4
			if n == 0 {
				if src >= len(data) {
					return nil, corrupt
				}
				n = int(data[src]) + 0x12
				src++
			} else {
				n += 2
			}
			if dist > len(out) {
				return nil, corrupt
			}
			for i := 0; i < n && len(out) < size; i++ {
				out = append(out, out[len(out)-dist])
			}
		}
	}
	return out, nil
}

// rkgRaw returns the RKG with its input data uncompressed (header followed by the raw inputs).
func rkgRaw(rkg []byte) ([]byte, error) {
	if len(rkg) < rkgHeaderSize+8 || string(rkg[:4]) != "RKGD" {
		return nil, fmt.Errorf("%w: no RKGD header", errBadRKG)
	}
	if rkg[0x0C]&0x08 == 0 {
		return rkg, nil
	}
	clen := int(binary.BigEndian.Uint32(rkg[rkgHeaderSize:]))
	if rkgHeaderSize+4+clen > len(rkg) {
		return nil, fmt.Errorf("%w: compressed data is truncated", errBadRKG)
	}
	inputs, err := yaz0Decode(rkg[rkgHeaderSize+4 : rkgHeaderSize+4+clen])
	if err != nil {
		return nil, err
	}
	raw := append(append([]byte{}, rkg[:rkgHeaderSize]...), inputs...)
	raw[0x0C] &^= 0x08
	return raw, nil
}

// specialGhost is one Special Ghost: its ID and its 0x80-byte list entry.
type specialGhost struct {
	id    uint32
	entry []byte
}

// specialGhostEntry builds the list entry for the RKG saved as ID id. The game's loader (StaticR.rel, the function that
// reads distmap.bin offsets 0x7F0 and 0x7F4) lays the list out as the count, then count IDs (4 bytes each), then
// count entries of 0x80 bytes. An entry is the finish time in ms (4), the Mii (0x4A) with its CRC-16 (2), then
// five bytes at 0x50 to 0x54 of which 0x53 is the course; the rest is unused. (The wiki shows an ID in front of each
// entry, which is the same bytes only when there is a single ghost.)
func specialGhostEntry(id uint32, rkg []byte) (specialGhost, error) {
	raw, err := rkgRaw(rkg)
	if err != nil {
		return specialGhost{}, err
	}
	inLen := int(binary.BigEndian.Uint16(raw[0x0E:]))
	counts := int(binary.BigEndian.Uint16(raw[rkgHeaderSize:])) + int(binary.BigEndian.Uint16(raw[rkgHeaderSize+2:])) +
		int(binary.BigEndian.Uint16(raw[rkgHeaderSize+4:]))
	if 8+2*counts != inLen || len(raw) < rkgHeaderSize+inLen {
		return specialGhost{}, fmt.Errorf("%w: input counts do not match its length", errBadRKG)
	}
	mii := raw[0x3C:0x86]
	miiCRC := binary.BigEndian.Uint16(raw[0x86:])
	if crc16XModem(mii) != miiCRC {
		return specialGhost{}, fmt.Errorf("%w: Mii CRC-16 mismatch", errBadRKG)
	}
	timeMS := (bitsAt(raw, 32, 7)*60+bitsAt(raw, 39, 7))*1000 + bitsAt(raw, 46, 10)

	e := make([]byte, specialEntrySize)
	binary.BigEndian.PutUint32(e[0x00:], timeMS)
	copy(e[0x04:], mii)
	binary.BigEndian.PutUint16(e[0x4E:], miiCRC)
	e[0x53] = byte(bitsAt(raw, 56, 6))
	return specialGhost{id, e}, nil
}

// addSpecialGhosts appends the Special Ghost list to a distmap.bin and points the header at it, replacing a list that
// already ends the file. A list anywhere else is left alone (an error), as the sections after it would have to move.
func addSpecialGhosts(distmap []byte, ghosts []specialGhost) ([]byte, error) {
	if len(ghosts) == 0 || len(ghosts) > specialMaxCount {
		return nil, fmt.Errorf("need 1 to %d ghosts, have %d", specialMaxCount, len(ghosts))
	}
	if len(distmap) < 0x800 || distmap[2] != 2 {
		return nil, errors.New("not a distmap.bin")
	}
	out := append([]byte{}, distmap...)
	if off, size := binary.BigEndian.Uint32(out[distmapListPtr:]), binary.BigEndian.Uint32(out[distmapListPtr+4:]); size != 0 {
		if uint64(off)+uint64(size) != uint64(len(out)) {
			return nil, errors.New("distmap already has a Special Ghost list that does not end the file")
		}
		out = out[:off]
	}
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	off := len(out)
	list := binary.BigEndian.AppendUint32(nil, uint32(len(ghosts)))
	for _, g := range ghosts {
		list = binary.BigEndian.AppendUint32(list, g.id)
	}
	for _, g := range ghosts {
		list = append(list, g.entry...)
	}
	out = append(out, list...)
	if len(out) >= distmapMaxSize { // the game refuses a list whose end is not below 0xBC00
		return nil, fmt.Errorf("result is %#x bytes, not under the %#x limit", len(out), distmapMaxSize)
	}
	binary.BigEndian.PutUint32(out[distmapListPtr:], uint32(off))
	binary.BigEndian.PutUint32(out[distmapListPtr+4:], uint32(len(list)))
	return out, nil
}

// specialGhostSet is the list entries built from the specialghosts/ folder, reloaded when the folder changes.
type specialGhostSet struct {
	dir string

	mu     sync.Mutex
	sig    string
	ghosts []specialGhost
}

var specialGhosts = &specialGhostSet{dir: specialGhostDir}

type ghostFile struct {
	id   uint32
	path string
}

func (s *specialGhostSet) files() ([]ghostFile, string) {
	dirEntries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, ""
	}
	var files []ghostFile
	var sig strings.Builder
	for _, de := range dirEntries {
		name := de.Name()
		if de.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".rkg") {
			continue
		}
		id, err := strconv.ParseUint(strings.TrimSuffix(name, name[len(name)-4:]), 10, 32)
		if err != nil || id == 0 {
			continue
		}
		info, err := de.Info()
		if err != nil {
			continue
		}
		files = append(files, ghostFile{uint32(id), filepath.Join(s.dir, name)})
		fmt.Fprintf(&sig, "%s:%d:%d;", name, info.Size(), info.ModTime().UnixNano())
	}
	sort.Slice(files, func(i, j int) bool { return files[i].id < files[j].id })
	return files, sig.String()
}

// Ghosts returns the current special ghosts (nil when there are none), rebuilding them if the folder changed.
func (s *specialGhostSet) Ghosts(module string) []specialGhost {
	files, sig := s.files()
	s.mu.Lock()
	defer s.mu.Unlock()
	if sig == s.sig {
		return s.ghosts
	}
	var ghosts []specialGhost
	for _, f := range files {
		if len(ghosts) == specialMaxCount {
			logging.Warn(module, "More than", aurora.Cyan(specialMaxCount), "special ghosts in", aurora.Cyan(s.dir), "; ignoring", aurora.Cyan(filepath.Base(f.path)), "and later ones")
			break
		}
		data, err := os.ReadFile(f.path)
		if err == nil {
			var g specialGhost
			if g, err = specialGhostEntry(f.id, data); err == nil {
				ghosts = append(ghosts, g)
				continue
			}
		}
		logging.Error(module, "Skipping special ghost", aurora.Cyan(f.path), "error:", err)
	}
	s.sig, s.ghosts = sig, ghosts
	logging.Info(module, "Loaded", aurora.Cyan(len(ghosts)), "special ghosts from", aurora.Cyan(s.dir))
	return ghosts
}

// addSpecialGhostsToMainDL is the reverse proxy's ModifyResponse for Mario Kart Wii's maindl download: it adds the
// special ghosts to a good answer and leaves everything else (errors, other paths, compressed bodies) as it came.
func addSpecialGhostsToMainDL(set *specialGhostSet, r *http.Request, resp *http.Response) error {
	if r.Method != http.MethodGet || resp.StatusCode != http.StatusOK || !isMarioKartMainDL(r.Host, r.URL.Path) {
		return nil
	}
	module := getModuleName(r)
	ghosts := set.Ghosts(module)
	if len(ghosts) == 0 {
		return nil
	}
	if resp.Header.Get("Content-Encoding") != "" {
		logging.Warn(module, "maindl is", aurora.Cyan(resp.Header.Get("Content-Encoding")), "encoded; passing it through unchanged")
		return nil
	}
	orig := resp.Body
	body, err := io.ReadAll(io.LimitReader(orig, distmapMaxSize+1))
	if err != nil {
		orig.Close()
		return err
	}
	if len(body) > distmapMaxSize {
		// Not a distmap the game would take anyway; hand on what was read together with the rest.
		resp.Body = readCloser{io.MultiReader(bytes.NewReader(body), orig), orig}
		return nil
	}
	orig.Close()
	out := body
	if modified, err := addSpecialGhosts(body, ghosts); err != nil {
		logging.Warn(module, "maindl passed through unchanged:", err)
	} else {
		out = modified
		logging.Info(module, "maindl now lists", aurora.Cyan(len(ghosts)), "special ghosts")
	}
	resp.Body = io.NopCloser(bytes.NewReader(out))
	resp.ContentLength = int64(len(out))
	resp.Header.Set("Content-Length", strconv.Itoa(len(out)))
	return nil
}

type readCloser struct {
	io.Reader
	io.Closer
}
