package common

import (
	"net"
	"net/rpc"
	"testing"
)

type echoSvc struct{}

func (echoSvc) Ping(a string, r *string) error { *r = a; return nil }

func TestRPCHandshake(t *testing.T) {
	configLoaded = true
	config.RPCSecret = "test-secret"
	srv := rpc.NewServer()
	if err := srv.RegisterName("Echo", echoSvc{}); err != nil {
		t.Fatal(err)
	}
	_ = srv // RPCServe uses the default server; register there too.
	if err := rpc.RegisterName("Echo", echoSvc{}); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go RPCServe(c)
		}
	}()

	c, err := RPCDial(l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var out string
	if err := c.Call("Echo.Ping", "hi", &out); err != nil || out != "hi" {
		t.Fatalf("authenticated call failed: %v %q", err, out)
	}

	// A raw client without the preamble must be rejected.
	raw, err := rpc.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := raw.Call("Echo.Ping", "hi", &out); err == nil {
		t.Fatal("unauthenticated call succeeded")
	}
}
