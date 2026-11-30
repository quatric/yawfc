//go:build integration

package rv

// Checks a running server answers the PRUDP handshake:  RV_LIVE=host:21005 go test -tags integration -run Live ./rv

import (
	"net"
	"os"
	"testing"
)

func TestLiveSYN(t *testing.T) {
	addr := os.Getenv("RV_LIVE")
	if addr == "" {
		t.Skip("set RV_LIVE=host:port")
	}
	ua, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.DialUDP("udp", nil, ua)
	if err != nil {
		t.Fatal(err)
	}
	c := &tclient{t: t, c: conn, key: AccessKeySum("M5Wruj2j"), dsrc: 0x3f}
	c.send(&Packet{Src: 0x3f, Dst: 0x21, Type: TypeSYN, Flags: FlagNeedACK})
	if r := c.recv(); r.Type != TypeSYN || r.ConnSig == 0 {
		t.Fatalf("expected SYN with a connection signature, got %+v", r)
	}
}
