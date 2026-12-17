package nintendovideo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
)

// BOSS (SpotPass) container encryption for 3DS content. Layout, all big-endian
// (https://www.3dbrew.org/wiki/SpotPass#Content_Container):
//
//	0x000 outer header (0x28, plaintext)
//	0x028 content header (0x132)            -- encrypted from here on
//	0x15A payload content header (0x13C)
//	0x296 payload
const (
	outerSize         = 0x28
	contentHeaderSize = 0x132
	payloadHeaderSize = 0x13C

	// Value seen in retail Nintendo Video containers.
	datatypeNV = 0x00010001
)

// loadBossKey reads the 16-byte BOSS content AES key (3DS keyslot 0x38). It is deliberately not part of the repository:
// it comes from the NINTENDOVIDEO_BOSS_KEY environment variable or from the file at path, as 32 hex digits.
func loadBossKey(path string) ([]byte, error) {
	text := os.Getenv("NINTENDOVIDEO_BOSS_KEY")
	if text == "" && path != "" {
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		text = string(data)
	}
	key, err := hex.DecodeString(strings.Join(strings.Fields(text), ""))
	if err != nil || len(key) != 16 {
		return nil, fmt.Errorf("BOSS key missing: put 32 hex digits in %s or NINTENDOVIDEO_BOSS_KEY", path)
	}
	return key, nil
}

// ctr applies AES-CTR with the 12-byte iv followed by a 32-bit counter starting at 1, the way BOSS does.
func ctr(key, iv12, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv := make([]byte, 16)
	copy(iv, iv12)
	iv[15] = 1
	out := make([]byte, len(data))
	cipher.NewCTR(block, iv).XORKeyStream(out, data)
	return out, nil
}

// bossEncrypt wraps an already-built NVSP payload in an encrypted BOSS container. timestamp (unix seconds) goes in
// the outer header's release field; BOSS compares it to decide whether a download is new content.
func bossEncrypt(key, payload []byte, titleID uint64, nsDataID, version uint32, timestamp uint64, datatype uint32) ([]byte, error) {
	iv := make([]byte, 12)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	return bossEncryptIV(key, iv, payload, titleID, nsDataID, version, timestamp, datatype)
}

func bossEncryptIV(key, iv, payload []byte, titleID uint64, nsDataID, version uint32, timestamp uint64, datatype uint32) ([]byte, error) {
	ch := make([]byte, 0x12)
	ch[0] = 0x80
	binary.BigEndian.PutUint16(ch[0x10:], 1) // payload count
	sum := sha256.Sum256(append(append([]byte{}, ch...), 0, 0))
	contentHeader := append(append(ch, sum[:]...), make([]byte, 0x100)...)

	pch := make([]byte, 0x1C)
	binary.BigEndian.PutUint64(pch[0:], titleID)
	binary.BigEndian.PutUint32(pch[8:], 0)
	binary.BigEndian.PutUint32(pch[12:], datatype)
	binary.BigEndian.PutUint32(pch[16:], uint32(len(payload)))
	binary.BigEndian.PutUint32(pch[20:], nsDataID)
	binary.BigEndian.PutUint32(pch[24:], version)
	h := sha256.New()
	h.Write(pch)
	h.Write([]byte{0, 0})
	h.Write(payload)
	payloadHeader := append(append(append([]byte{}, pch...), h.Sum(nil)...), make([]byte, 0x100)...)

	body := append(append(contentHeader, payloadHeader...), payload...)

	outer := make([]byte, outerSize)
	copy(outer, "boss")
	binary.BigEndian.PutUint32(outer[4:], 0x10001)
	binary.BigEndian.PutUint32(outer[8:], uint32(outerSize+len(body)))
	binary.BigEndian.PutUint64(outer[12:], timestamp)
	binary.BigEndian.PutUint16(outer[20:], 1)
	binary.BigEndian.PutUint16(outer[22:], 0)
	binary.BigEndian.PutUint16(outer[24:], 2)
	binary.BigEndian.PutUint16(outer[26:], 2)
	copy(outer[28:], iv)

	enc, err := ctr(key, iv, body)
	if err != nil {
		return nil, err
	}
	return append(outer, enc...), nil
}

// bossDecrypt returns the decrypted body (content header + payload header + payload).
func bossDecrypt(key, data []byte) ([]byte, error) {
	if len(data) < outerSize || string(data[:4]) != "boss" {
		return nil, errors.New("not a BOSS container")
	}
	return ctr(key, data[0x1C:0x28], data[outerSize:])
}

// bossPayload returns just the payload of a container.
func bossPayload(key, data []byte) ([]byte, error) {
	body, err := bossDecrypt(key, data)
	if err != nil {
		return nil, err
	}
	if len(body) < contentHeaderSize+payloadHeaderSize {
		return nil, errors.New("short BOSS container")
	}
	return body[contentHeaderSize+payloadHeaderSize:], nil
}
