package nintendovideo

import (
	"bytes"
	"encoding/binary"
	"errors"
	"time"
	"unicode/utf16"
)

// The Nintendo Video payload (the plaintext inside a BOSS container). Little-endian.
//
//	header   7*u32 + u32 per banner:
//	         0, hdr_end, mv_start, mv_end, thumbnail_len, 0, num_banners, banner_offsets...
//	movie    u32 0x248, video_id[0x20], release[8], expiration[8],
//	         title utf16[0x78], selected_banner u8, 0xFF, age u8, pad[5],
//	         video_len u32, description utf16[0x190],
//	         banner_ids[0x20 * num_banners], moflex, align4
//	thumb    JPEG (starts at mv_end), align4
//	banners  u32 0x16C, id[0x20], pad[0x10], time_priority[8], url[0x100],
//	         rgba[4], text utf16[0x28], image_len u32, JPEG, align4
const (
	mvLen         = 0x248
	bannerMetaLen = 0x16C
)

type banner struct {
	id           string
	image        []byte
	url          string
	text         string
	color        [4]byte
	timePriority [8]byte
}

func newBanner(id string, image []byte) banner {
	return banner{id: id, image: image, color: [4]byte{0xff, 0xff, 0xff, 0x00}, timePriority: [8]byte{0, 1}}
}

type payload struct {
	videoID        string
	title          string
	description    string
	release        time.Time
	expiration     time.Time
	video          []byte
	thumbnail      []byte
	banners        []banner
	ageRestriction byte
}

func pad4(b []byte) []byte {
	return append(b, make([]byte, -len(b)&3)...)
}

// fixedASCII encodes s into a size-byte field, always keeping a terminator.
func fixedASCII(s string, size int) []byte {
	raw := []byte(s)
	if len(raw) > size-1 {
		raw = raw[:size-1]
	}
	return append(raw, make([]byte, size-len(raw))...)
}

// fixedUTF16 encodes s as UTF-16LE into a size-byte field, always keeping a terminator.
func fixedUTF16(s string, size int) []byte {
	raw := make([]byte, 0, size)
	for _, u := range utf16.Encode([]rune(s)) {
		raw = binary.LittleEndian.AppendUint16(raw, u)
	}
	if len(raw) > size-2 {
		raw = raw[:size-2]
		if len(raw) >= 2 {
			if u := binary.LittleEndian.Uint16(raw[len(raw)-2:]); u >= 0xD800 && u <= 0xDBFF {
				raw = raw[:len(raw)-2]
			}
		}
	}
	return append(raw, make([]byte, size-len(raw))...)
}

func readASCII(data []byte, off, size int) string {
	raw := data[off : off+size]
	if i := bytes.IndexByte(raw, 0); i >= 0 {
		raw = raw[:i]
	}
	return string(raw)
}

func readUTF16(data []byte, off, size int) string {
	raw := data[off : off+size]
	var units []uint16
	for i := 0; i+1 < size; i += 2 {
		u := binary.LittleEndian.Uint16(raw[i:])
		if u == 0 {
			break
		}
		units = append(units, u)
	}
	return string(utf16.Decode(units))
}

func packDate(t time.Time) []byte {
	t = t.UTC()
	b := make([]byte, 8)
	binary.LittleEndian.PutUint16(b, uint16(t.Year()))
	b[2], b[3], b[4], b[5], b[6] = byte(t.Month()), byte(t.Day()), byte(t.Hour()), byte(t.Minute()), byte(t.Second())
	return b
}

func readDate(data []byte, off int) time.Time {
	return time.Date(int(binary.LittleEndian.Uint16(data[off:])), time.Month(data[off+2]), int(data[off+3]),
		int(data[off+4]), int(data[off+5]), int(data[off+6]), 0, time.UTC)
}

func buildPayload(p payload) []byte {
	n := len(p.banners)
	mvStart := 7*4 + 4*n

	mv := binary.LittleEndian.AppendUint32(nil, mvLen)
	mv = append(mv, fixedASCII(p.videoID, 0x20)...)
	mv = append(mv, packDate(p.release)...)
	mv = append(mv, packDate(p.expiration)...)
	mv = append(mv, fixedUTF16(p.title, 0x78)...)
	mv = append(mv, byte(n), 0xFF, p.ageRestriction, 0, 0, 0, 0, 0)
	mv = binary.LittleEndian.AppendUint32(mv, uint32(len(p.video)))
	mv = append(mv, fixedUTF16(p.description, 0x190)...)
	for _, b := range p.banners {
		mv = append(mv, fixedASCII(b.id, 0x20)...)
	}
	mv = pad4(append(mv, p.video...)) // mvStart is 4-aligned so local alignment suffices

	mvEnd := mvStart + len(mv)
	thumb := pad4(append([]byte{}, p.thumbnail...))

	var blobs [][]byte
	offsets := make([]uint32, 0, n)
	cur := mvEnd + len(thumb)
	for _, b := range p.banners {
		blob := binary.LittleEndian.AppendUint32(nil, bannerMetaLen)
		blob = append(blob, fixedASCII(b.id, 0x20)...)
		blob = append(blob, make([]byte, 0x10)...)
		blob = append(blob, b.timePriority[:]...)
		blob = append(blob, fixedASCII(b.url, 0x100)...)
		blob = append(blob, b.color[:]...)
		blob = append(blob, fixedUTF16(b.text, 0x28)...)
		blob = binary.LittleEndian.AppendUint32(blob, uint32(len(b.image)))
		blob = pad4(append(blob, b.image...))
		offsets = append(offsets, uint32(cur))
		cur += len(blob)
		blobs = append(blobs, blob)
	}

	hdr := make([]byte, 0, mvStart)
	for _, v := range []uint32{0, uint32(mvStart), uint32(mvStart), uint32(mvEnd), uint32(len(p.thumbnail)), 0, uint32(n)} {
		hdr = binary.LittleEndian.AppendUint32(hdr, v)
	}
	for _, o := range offsets {
		hdr = binary.LittleEndian.AppendUint32(hdr, o)
	}
	out := append(hdr, mv...)
	out = append(out, thumb...)
	for _, b := range blobs {
		out = append(out, b...)
	}
	return out
}

var errBadPayload = errors.New("bad Nintendo Video payload")

func parsePayload(data []byte) (p payload, err error) {
	defer func() {
		if recover() != nil {
			p, err = payload{}, errBadPayload
		}
	}()
	le := binary.LittleEndian
	mvStart, mvEnd, thumbLen, n := int(le.Uint32(data[8:])), int(le.Uint32(data[12:])), int(le.Uint32(data[16:])), int(le.Uint32(data[24:]))
	o := mvStart
	if le.Uint32(data[o:]) != mvLen {
		return payload{}, errBadPayload
	}
	p.videoID = readASCII(data, o+4, 0x20)
	p.release, p.expiration = readDate(data, o+0x24), readDate(data, o+0x2C)
	p.title = readUTF16(data, o+0x34, 0x78)
	p.ageRestriction = data[o+0xAE]
	videoLen := int(le.Uint32(data[o+0xB4:]))
	p.description = readUTF16(data, o+0xB8, 0x190)
	vo := o + mvLen + 0x20*n
	for i := 0; i < n; i++ {
		bo := int(le.Uint32(data[28+4*i:]))
		imgLen := int(le.Uint32(data[bo+0x168:]))
		b := banner{
			id:    readASCII(data, bo+4, 0x20),
			url:   readASCII(data, bo+0x3C, 0x100),
			text:  readUTF16(data, bo+0x140, 0x28),
			image: append([]byte{}, data[bo+0x16C:bo+0x16C+imgLen]...),
		}
		copy(b.timePriority[:], data[bo+0x34:bo+0x3C])
		copy(b.color[:], data[bo+0x13C:bo+0x140])
		p.banners = append(p.banners, b)
	}
	p.video = append([]byte{}, data[vo:vo+videoLen]...)
	p.thumbnail = append([]byte{}, data[mvEnd:mvEnd+thumbLen]...)
	return p, nil
}
