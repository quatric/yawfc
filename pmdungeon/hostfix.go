package main

import (
	"bytes"
	"net"
	"net/http"
)

// The Wii's SDK sends two Host headers ("Host: naswii.pokewii.net" and "Host: naswii.pokewii.net:81"), which
// net/http rejects with 400 Bad Request (the game's error 23400). dupHostListener drops the extra ones.
type dupHostListener struct{ net.Listener }

func (l dupHostListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &dupHostConn{Conn: c}, nil
}

// dupHostConn rewrites the header block of the first request on a connection. shortcut: later requests on the same
// connection are passed through unchanged, because the Wii closes the connection after each request.
type dupHostConn struct {
	net.Conn
	buf  []byte
	err  error
	done bool
}

func (c *dupHostConn) Read(p []byte) (int, error) {
	if !c.done {
		var raw []byte
		tmp := make([]byte, 4096)
		for !bytes.Contains(raw, []byte("\r\n\r\n")) && len(raw) < 16<<10 {
			n, err := c.Conn.Read(tmp)
			raw = append(raw, tmp[:n]...)
			if err != nil {
				c.err = err
				break
			}
		}
		c.done = true
		c.buf = dropExtraHosts(raw)
	}
	if len(c.buf) > 0 {
		n := copy(p, c.buf)
		c.buf = c.buf[n:]
		return n, nil
	}
	if c.err != nil {
		return 0, c.err
	}
	return c.Conn.Read(p)
}

// dropExtraHosts keeps only the first Host header of the request head at the start of raw.
func dropExtraHosts(raw []byte) []byte {
	end := bytes.Index(raw, []byte("\r\n\r\n"))
	if end < 0 {
		return raw
	}
	lines := bytes.Split(raw[:end], []byte("\r\n"))
	out := lines[:1:1]
	seen := false
	for _, l := range lines[1:] {
		if len(l) >= 5 && bytes.EqualFold(l[:5], []byte("host:")) {
			if seen {
				continue
			}
			seen = true
		}
		out = append(out, l)
	}
	return append(bytes.Join(out, []byte("\r\n")), raw[end:]...)
}

func listenAndServe(srv *http.Server) error {
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	return srv.Serve(dupHostListener{ln})
}
