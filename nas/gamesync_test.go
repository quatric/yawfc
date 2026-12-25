package nas

import (
	"io"
	"net"
	"testing"
	"time"
	"wwfc/common"
)

// A TLS hello from a console that is expected to Game Sync reaches the other server byte for byte, and so does
// the answer.
func TestGameSyncRelay(t *testing.T) {
	upstream, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = upstream.Close() }()
	hello := []byte{0x16, 0x03, 0x00, 0x00, 0x04, 1, 2, 3, 4}
	got := make(chan []byte, 1)
	go func() {
		c, err := upstream.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		b := make([]byte, len(hello))
		_, _ = io.ReadFull(c, b)
		got <- b
		_, _ = c.Write([]byte("server hello"))
	}()

	common.SetGameSync(upstream.Addr().String())
	defer common.SetGameSync("")
	if !common.ExpectGameSync("127.0.0.1", "IRDO", "svcloc") {
		t.Fatal("not armed")
	}

	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := &tlsListener{Listener: inner, ready: make(chan net.Conn), done: make(chan struct{})}
	go l.acceptLoop()
	defer func() { _ = inner.Close() }()

	client, err := net.Dial("tcp", inner.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	_ = client.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := client.Write(hello); err != nil {
		t.Fatal(err)
	}
	answer := make([]byte, len("server hello"))
	if _, err := io.ReadFull(client, answer); err != nil || string(answer) != "server hello" {
		t.Fatalf("answer %q: %v", answer, err)
	}
	if b := <-got; string(b) != string(hello) {
		t.Fatalf("upstream got %x", b)
	}
}
