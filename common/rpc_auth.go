package common

import (
	"crypto/hmac"
	"crypto/sha256"
	"net"
	"net/rpc"
	"time"
)

const rpcHandshakeTimeout = 5 * time.Second

// rpcToken derives the preamble both RPC peers must present. It uses the
// dedicated rpcSecret when set, otherwise the database credentials, which
// only the server's own processes can read from config.xml.
func rpcToken(c Config) []byte {
	key := c.RPCSecret
	if key == "" {
		key = c.Username + "\x00" + c.Password
	}
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("wwfc-rpc-v1"))
	return m.Sum(nil)
}

// RPCDial connects to an RPC server and sends the authentication preamble.
func RPCDial(addr string) (*rpc.Client, error) {
	conn, err := net.DialTimeout("tcp", addr, rpcHandshakeTimeout)
	if err != nil {
		return nil, err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(rpcHandshakeTimeout))
	if _, err := conn.Write(rpcToken(GetConfig())); err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetWriteDeadline(time.Time{})
	return rpc.NewClient(conn), nil
}

// RPCServe verifies the preamble and then serves the connection. Peers that
// fail the handshake are dropped before any RPC method can be reached.
func RPCServe(conn net.Conn) {
	want := rpcToken(GetConfig())
	got := make([]byte, len(want))
	_ = conn.SetReadDeadline(time.Now().Add(rpcHandshakeTimeout))
	n := 0
	for n < len(got) {
		m, err := conn.Read(got[n:])
		n += m
		if err != nil {
			break
		}
	}
	if n != len(got) || !hmac.Equal(got, want) {
		_ = conn.Close()
		return
	}
	_ = conn.SetReadDeadline(time.Time{})
	rpc.ServeConn(conn)
}
