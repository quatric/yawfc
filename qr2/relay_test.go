package qr2

import (
	"bytes"
	"net"
	"testing"
	"time"
	"wwfc/common"
)

const testClientIP = "127.0.0.1"

func testUDP(t *testing.T) *net.UDPConn {
	t.Helper()
	c, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func readUDP(t *testing.T, c *net.UDPConn) ([]byte, *net.UDPAddr) {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	n, from, err := c.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("no packet: %v", err)
	}
	return buf[:n], from
}

// pointRelayAt aims the relay at a local socket and pins the test client to "an upstream".
func pointRelayAt(t *testing.T, upstream *net.UDPConn) {
	t.Helper()
	_, port, _ := net.SplitHostPort(upstream.LocalAddr().String())
	old := relayPort
	relayPort = port
	common.SetClientUpstream(testClientIP, "127.0.0.1")
	t.Cleanup(func() {
		relayPort = old
		common.SetClientUpstream(testClientIP, "")
		closeRelays()
		waitGroup.Wait()
	})
}

func TestRelayPinnedClient(t *testing.T) {
	upstream, master, client := testUDP(t), testUDP(t), testUDP(t)
	pointRelayAt(t, upstream)
	caddr := *client.LocalAddr().(*net.UDPAddr)

	// The client's packet reaches the upstream's master server untouched.
	hb := []byte{HeartbeatRequest, 1, 2, 3, 4, 'x'}
	if !tryRelay(master, caddr, hb) {
		t.Fatal("a pinned client's packet was not relayed")
	}
	got, from := readUDP(t, upstream)
	if !bytes.Equal(got, hb) {
		t.Fatalf("upstream got %v, want %v", got, hb)
	}

	// The upstream's answer reaches the client from our QR2 port, where the game expects it.
	if _, err := upstream.WriteToUDP([]byte("pong"), from); err != nil {
		t.Fatal(err)
	}
	reply, replyFrom := readUDP(t, client)
	if string(reply) != "pong" {
		t.Fatalf("client got %q, want pong", reply)
	}
	if replyFrom.Port != master.LocalAddr().(*net.UDPAddr).Port {
		t.Fatalf("reply came from port %d, want our QR2 port", replyFrom.Port)
	}

	// The same client keeps one relay (one upstream source port), even once its pin has expired.
	common.SetClientUpstream(testClientIP, "")
	q := []byte{QueryRequest, 5, 6, 7, 8}
	if !tryRelay(master, caddr, q) {
		t.Fatal("a client with a running relay lost it when its pin went")
	}
	got, from2 := readUDP(t, upstream)
	if !bytes.Equal(got, q) {
		t.Fatalf("upstream got %v, want %v", got, q)
	}
	if from2.Port != from.Port {
		t.Fatalf("second packet used a new upstream port %d, want %d", from2.Port, from.Port)
	}
}

func TestRelayUnpinnedClientIsServedHere(t *testing.T) {
	upstream, master, client := testUDP(t), testUDP(t), testUDP(t)
	pointRelayAt(t, upstream)
	common.SetClientUpstream(testClientIP, "")

	if tryRelay(master, *client.LocalAddr().(*net.UDPAddr), []byte{HeartbeatRequest, 1, 2, 3, 4}) {
		t.Fatal("a client with no pin was relayed")
	}
	_ = upstream.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	if n, _, err := upstream.ReadFromUDP(make([]byte, 64)); err == nil {
		t.Fatalf("upstream received %d bytes for an unpinned client", n)
	}
}

func TestCloseRelays(t *testing.T) {
	upstream, master, client := testUDP(t), testUDP(t), testUDP(t)
	pointRelayAt(t, upstream)
	caddr := *client.LocalAddr().(*net.UDPAddr)

	if !tryRelay(master, caddr, []byte{AvailableRequest, 0, 0, 0, 0}) {
		t.Fatal("not relayed")
	}
	readUDP(t, upstream)

	closeRelays()
	deadline := time.Now().Add(2 * time.Second)
	for hasRelay(caddr.String()) {
		if time.Now().After(deadline) {
			t.Fatal("relay still registered after closeRelays")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
