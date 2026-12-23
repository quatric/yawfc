package sake

import (
	"bytes"
	"crypto/rc4"
	"encoding/binary"
	"strings"
	"testing"
)

func TestDefaultBandBrosInfo(t *testing.T) {
	r := defaultBandBrosInfo(1443, 5, "serialid = -294967296")
	if r.Fields["serialid"].Value != "-294967296" || r.Fields["stat"].Value != "1" || r.TableId != "bbdx_info" {
		t.Fatalf("%+v", r)
	}
	if !isBandBros("bandbrosEUds") || isBandBros("mariokartwii") {
		t.Fatal("isBandBros")
	}
}

func TestBandBrosSongName(t *testing.T) {
	for _, n := range []string{"S0437070499.bin", "S0437070499_PR.bin"} {
		if !bandBrosSongRe.MatchString(n) {
			t.Fatal(n)
		}
	}
	if bandBrosSongRe.MatchString("../S0437070499.bin") || bandBrosSongRe.MatchString("S1.bin") {
		t.Fatal("matched a bad name")
	}
}

func TestBandBrosEncode(t *testing.T) {
	if got := bandBrosEncode("o"); got != "@o" {
		t.Fatal(got)
	}
	if got := bandBrosEncode("Summer Holiday"); got != "S0@um0m0@er0  H0@ol0@id0@ay0" {
		t.Fatal(got)
	}
}

func TestBandBrosDownload(t *testing.T) {
	song := make([]byte, 0x7F00)
	copy(song, "aaaaa")
	for i := 200; i < 3000; i++ {
		song[i] = byte(i * 7 % 251)
	}
	out, ok := bandBrosDownload(song, 350363102)
	if !ok {
		t.Fatal("download not built")
	}
	if int(binary.LittleEndian.Uint32(out)) != len(out) {
		t.Fatal("bad length field")
	}
	c, _ := rc4.NewCipher([]byte("0350363102"))
	body := out[4 : len(out)-128]
	c.XORKeyStream(body, body)
	got := []byte{}
	p := 4
	for len(got) < len(song) {
		flags := body[p]
		p++
		for b := 0; b < 8 && len(got) < len(song); b++ {
			if flags&(0x80>>b) == 0 {
				got = append(got, body[p])
				p++
			} else {
				n := int(body[p]>>4) + 3
				d := (int(body[p]&15)<<8 | int(body[p+1])) + 1
				p += 2
				for ; n > 0; n-- {
					got = append(got, got[len(got)-d])
				}
			}
		}
	}
	if !bytes.Equal(got[:len(song)], song) {
		t.Fatal("round trip mismatch")
	}
}

func TestBandBrosOpen(t *testing.T) {
	song := []byte(strings.Repeat("band brothers ", 200))
	file, ok := bandBrosDownload(song, 1282)
	if !ok {
		t.Fatal("no download")
	}
	got, ok := bandBrosOpen(file, 1282)
	if !ok || !bytes.Equal(got, song) {
		t.Fatal("song changed in the round trip", ok, len(got))
	}
	if _, ok := bandBrosOpen(file[:200], 1282); ok {
		t.Fatal("opened a cut off file")
	}
}
