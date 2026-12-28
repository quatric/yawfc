package nas

import (
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

func TestOwnWriteLimit(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	c := &nasInConn{Conn: server}
	defer server.Close()

	// Nobody reads: the handler's limit must end the write, not the longer one per chunk.
	_ = c.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
	started := time.Now()
	if _, err := c.Write([]byte("x")); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("expected the deadline, got", err)
	}
	if time.Since(started) > 5*time.Second {
		t.Fatal("the handler's limit was replaced")
	}

	// The next request drops it, so the passed deadline no longer counts.
	_ = c.SetWriteDeadline(time.Time{})
	go func() { _, _ = client.Read(make([]byte, 1)) }()
	if _, err := c.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
}
