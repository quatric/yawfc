package nas

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rc4"
	"encoding/binary"
	"net"
	"testing"
)

// The MACs here are computed from the SSL 3.0 and TLS 1.0 definitions, not with the server's helpers.
func TestConsoleRecordMAC(t *testing.T) {
	secret, data := []byte("0123456789abcdef"), []byte("POST / HTTP/1.1")
	for name, v := range map[string]struct {
		version uint16
		minor   byte
		mac     func(seq uint64) []byte
	}{
		"DS": {VersionSSL30, 0, func(seq uint64) []byte { return ssl3MACAt(secret, data, seq) }},
		"Wii": {VersionTLS10, 1, func(seq uint64) []byte {
			h := hmac.New(md5.New, secret)
			h.Write(binary.BigEndian.AppendUint64(nil, seq))
			h.Write([]byte{0x17, 0x03, 0x01, 0, byte(len(data))})
			h.Write(data)
			return h.Sum(nil)
		}},
	} {
		for _, tamper := range []bool{false, true} {
			record := append(append([]byte{}, data...), v.mac(1)...)
			if tamper {
				record[0] ^= 1
			}
			send, _ := rc4.NewCipher([]byte("k"))
			receive, _ := rc4.NewCipher([]byte("k"))
			send.XORKeyStream(record, record)

			a, b := net.Pipe()
			c := &consoleTLSConn{Conn: a, ClientCipher: receive, ClientMacFn: macMD5(v.version, secret), ClientSeq: 1, Version: v.version}
			go func() {
				_, _ = b.Write(append([]byte{0x17, 0x03, v.minor, 0, byte(len(record))}, record...))
				_ = b.Close()
			}()
			got := make([]byte, 64)
			n, err := c.Read(got)
			if !tamper && (err != nil || string(got[:n]) != string(data)) {
				t.Error(name, "good record refused:", err)
			}
			if tamper && err == nil {
				t.Error(name, "changed record accepted")
			}
			_ = a.Close()
		}
	}
}
