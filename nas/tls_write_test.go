package nas

import (
	"crypto/rc4"
	"io"
	"net"
	"testing"
)

// A payload larger than maxConsoleRecord must be split into several records.
func TestConsoleTLSWriteSplitsRecords(t *testing.T) {
	a, b := net.Pipe()
	cipher, _ := rc4.NewCipher([]byte("k"))
	c := &consoleTLSConn{Conn: a, MacFn: macMD5(VersionTLS10, make([]byte, 16)), Cipher: cipher, Version: VersionTLS10}
	go func() {
		n, err := c.Write(make([]byte, 60000))
		if err != nil || n != 60000 {
			t.Error(n, err)
		}
		a.Close()
	}()
	data, _ := io.ReadAll(b)
	records, total := 0, 0
	for len(data) >= 5 {
		l := int(data[3])<<8 | int(data[4])
		if l > maxConsoleRecord+16 {
			t.Fatalf("record %d bytes", l)
		}
		records++
		total += l - 16
		data = data[5+l:]
	}
	if records != 15 || total != 60000 {
		t.Fatalf("records=%d plaintext=%d", records, total)
	}
}
