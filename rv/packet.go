package rv

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Packet types and flags (Quazal PRUDP, pre-NEX layout).
const (
	TypeSYN, TypeCONNECT, TypeDATA, TypeDISCONNECT, TypePING, TypeNATPING = 0, 1, 2, 3, 4, 5

	FlagACK, FlagReliable, FlagNeedACK, FlagHasSize = 1, 2, 4, 8

	StreamDO, StreamAuth, StreamSecure, StreamNAT = 1, 2, 3, 5
)

type Packet struct {
	Src, Dst   byte // vport: stream type<<4 | port
	Type       byte
	Flags      byte
	Session    byte
	Sig        uint32
	Seq        uint16
	ConnSig    uint32
	Part       byte
	Payload    []byte
	Compressed bool
	Consumed   int
}

func (p *Packet) Has(f byte) bool { return p.Flags&f != 0 }

// Checksum port of QNetZ: word sum plus tail bytes, seeded by the access key sum for the secure stream.
func Checksum(data []byte, accessKeySum byte) byte {
	setting := byte(0)
	if len(data) > 0 && data[0]>>4 == StreamSecure {
		setting = accessKeySum
	}
	var tmp uint32
	for i := 0; i < len(data)/4; i++ {
		tmp += binary.LittleEndian.Uint32(data[i*4:])
	}
	left := len(data) & 3
	pos := len(data) - left
	var t2, t3, t4 byte
	processed := 0
	if left >= 2 {
		processed = 2
		t2, t3 = data[pos], data[pos+1]
		pos += 2
	}
	if processed >= left {
		t4 = setting
	} else {
		t4 = setting + data[pos]
	}
	return byte(tmp>>24) + byte(tmp>>16) + byte(tmp>>8) + byte(tmp) + t2 + t3 + t4
}

func AccessKeySum(key string) (s byte) {
	for _, c := range []byte(key) {
		s += c
	}
	return
}

// payloadProcessed reports whether the payload carries the compression marker (and RC4 on the secure stream).
func (p *Packet) payloadProcessed() bool {
	return p.Type != TypeSYN && p.Src>>4 != StreamNAT
}

// Parse decodes one packet from the head of data (datagrams may hold several).
func Parse(data []byte) (*Packet, error) {
	if len(data) < 10 {
		return nil, errors.New("rv: packet too short")
	}
	p := &Packet{Src: data[0], Dst: data[1], Type: data[2] & 7, Flags: data[2] >> 3, Session: data[3]}
	p.Sig = binary.LittleEndian.Uint32(data[4:])
	p.Seq = binary.LittleEndian.Uint16(data[8:])
	o := 10
	need := func(n int) error {
		if len(data) < o+n {
			return errors.New("rv: truncated packet")
		}
		return nil
	}
	if p.Type == TypeSYN || p.Type == TypeCONNECT {
		if err := need(4); err != nil {
			return nil, err
		}
		p.ConnSig = binary.LittleEndian.Uint32(data[o:])
		o += 4
	}
	if p.Type == TypeDATA {
		if err := need(1); err != nil {
			return nil, err
		}
		p.Part = data[o]
		o++
	}
	var size int
	if p.Has(FlagHasSize) {
		if err := need(2); err != nil {
			return nil, err
		}
		size = int(binary.LittleEndian.Uint16(data[o:]))
		o += 2
	} else {
		size = len(data) - o - 1
	}
	if size < 0 {
		return nil, errors.New("rv: bad size")
	}
	if err := need(size + 1); err != nil {
		return nil, err
	}
	p.Payload = append([]byte(nil), data[o:o+size]...)
	o += size
	p.Consumed = o + 1 // checksum byte not verified (reference server doesn't either)
	p.Compressed = true
	if len(p.Payload) > 0 && p.payloadProcessed() {
		if p.Src>>4 == StreamSecure {
			p.Payload = RC4([]byte(KeyDATA), p.Payload)
		}
		marker, body := p.Payload[0], p.Payload[1:]
		p.Compressed = marker != 0
		if p.Compressed {
			var err error
			if body, err = unzip(body); err != nil {
				return nil, fmt.Errorf("rv: inflate: %w", err)
			}
		}
		p.Payload = body
	}
	return p, nil
}

// Marshal encodes the packet; compression marker is the ratio byte like the reference.
func (p *Packet) Marshal(keySum byte) []byte {
	pl := p.Payload
	if len(pl) > 0 && p.payloadProcessed() {
		if p.Compressed {
			z := zip(pl)
			cnt := byte(len(pl) / len(z))
			if len(pl)%len(z) != 0 {
				cnt++
			}
			pl = append([]byte{cnt}, z...)
		} else {
			pl = append([]byte{0}, pl...)
		}
		if p.Src>>4 == StreamSecure {
			pl = RC4([]byte(KeyDATA), pl)
		}
	}
	b := []byte{p.Src, p.Dst, p.Type | p.Flags<<3, p.Session}
	b = binary.LittleEndian.AppendUint32(b, p.Sig)
	b = binary.LittleEndian.AppendUint16(b, p.Seq)
	if p.Type == TypeSYN || p.Type == TypeCONNECT {
		b = binary.LittleEndian.AppendUint32(b, p.ConnSig)
	}
	if p.Type == TypeDATA {
		b = append(b, p.Part)
	}
	if p.Has(FlagHasSize) {
		b = binary.LittleEndian.AppendUint16(b, uint16(len(pl)))
	}
	b = append(b, pl...)
	return append(b, Checksum(b, keySum))
}
