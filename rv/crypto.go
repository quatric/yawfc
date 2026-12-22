package rv

import (
	"bytes"
	"compress/zlib"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rc4"
	"fmt"
	"io"
)

const (
	KeyDATA           = "CD&ML" // ancient Quazal packet RC4 key (secure stream)
	NetZGuestPassword = "h7fyctiuucf"
)

// SessionKey/TicketData are fixed like the reference server.
// shortcut: static session key for every client, per-session keys when more than a hobby server needs them.
var (
	SessionKey = []byte{0x9C, 0xB0, 0x1D, 0x7A, 0x2C, 0x5A, 0x6C, 0x5B, 0xED, 0x12, 0x68, 0x45, 0x69, 0xAE, 0x09, 0x0D}
	TicketData = []byte{0x76, 0x21, 0x4B, 0xA6, 0x21, 0x96, 0xD3, 0xF3, 0x9A, 0x8C, 0x7A, 0x27, 0x0D, 0xD9, 0xB3, 0xFA, 0x21, 0x0E,
		0xED, 0xAF, 0x42, 0x63, 0x92, 0x95, 0xC1, 0x16, 0x54, 0x08, 0xEE, 0x6E, 0x69, 0x17, 0x35, 0x78, 0x2E, 0x6E}
)

// RC4 is symmetric; a fresh cipher is used per call, like Quazal.
func RC4(key, data []byte) []byte {
	c, err := rc4.NewCipher(key)
	if err != nil {
		return data
	}
	out := make([]byte, len(data))
	c.XORKeyStream(out, data)
	return out
}

func zip(b []byte) []byte {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	_, _ = w.Write(b) // a bytes.Buffer takes everything
	_ = w.Close()
	return buf.Bytes()
}

const maxInflateSize = 1 << 20

func unzip(b []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out, err := io.ReadAll(io.LimitReader(r, maxInflateSize+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxInflateSize {
		return nil, fmt.Errorf("rv: inflated payload exceeds %d bytes", maxInflateSize)
	}
	return out, nil
}

// DeriveKey is Quazal's Kerberos key: MD5 iterated 65000+pid%1024 times.
func DeriveKey(pid uint32, password string) []byte {
	b := []byte(password)
	for i := uint32(0); i < 65000+pid%1024; i++ {
		s := md5.Sum(b)
		b = s[:]
	}
	return b
}

// KerberosTicket builds the encrypted login ticket (session key, server pid, ticket blob) + HMAC-MD5.
func KerberosTicket(userPID, serverPID uint32, password string) []byte {
	var w W
	w.Write(SessionKey)
	w.U32(serverPID)
	w.Buf(TicketData)
	key := DeriveKey(userPID, password)
	enc := RC4(key, w.Bytes())
	h := hmac.New(md5.New, key)
	h.Write(enc)
	return append(enc, h.Sum(nil)...)
}
