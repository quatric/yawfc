package nas

import (
	"crypto/rc4"
	"net"
	"testing"
)

// Lengths near the top of uint16 once wrapped around the size check and crashed the server.
func TestConsoleTLSReadRefusesOversizeRecords(t *testing.T) {
	for _, length := range []uint16{0x0FFC, 0x1000, 0xFFFB, 0xFFFF} {
		a, b := net.Pipe()
		cipher, _ := rc4.NewCipher([]byte("k"))
		c := &consoleTLSConn{Conn: a, ClientCipher: cipher, Version: VersionSSL30}
		go func() {
			_, _ = b.Write([]byte{0x17, 0x03, 0x00, byte(length >> 8), byte(length)})
			_ = b.Close()
		}()
		if _, err := c.Read(make([]byte, 16)); err == nil || err.Error() != "invalid record length" {
			t.Errorf("length %#x: %v", length, err)
		}
		_ = a.Close()
	}
}

func TestDropOnPanic(t *testing.T) {
	a, b := net.Pipe()
	defer b.Close()
	func() {
		defer dropOnPanic(a, nil)
		panic("boom")
	}()
	if _, err := a.Write([]byte{0}); err == nil {
		t.Error("connection left open")
	}
}
