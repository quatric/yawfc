package main

import (
	"crypto/tls"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// capture starts a backend that records the first bytes it receives.
func capture(t *testing.T) (addr string, got chan string) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	got = make(chan string, 4)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
				var out []byte
				b := make([]byte, 8192)
				for {
					n, err := c.Read(b)
					if n > 0 {
						out = append(out, b[:n]...)
						_ = c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
					}
					if err != nil {
						break
					}
				}
				got <- string(out)
			}()
		}
	}()
	return l.Addr().String(), got
}

func freeAddr(t *testing.T) string {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	a := l.Addr().String()
	l.Close()
	return a
}

func wait(t *testing.T, ch chan string) string {
	select {
	case s := <-ch:
		return s
	case <-time.After(5 * time.Second):
		t.Fatal("backend got nothing")
		return ""
	}
}

func TestHTTPRouting(t *testing.T) {
	nas, nasGot := capture(t)
	pmd, pmdGot := capture(t)
	web, webGot := capture(t)
	front := freeAddr(t)
	go serve(front, false, nas, pmd, web)
	time.Sleep(200 * time.Millisecond)

	// a pokewii.net host goes to the pmd backend, not nas
	pmdReq := "GET /ac HTTP/1.1\r\nHost: nas.pokewii.net\r\n\r\n"
	c, _ := net.Dial("tcp", front)
	io.WriteString(c, pmdReq)
	if got := wait(t, pmdGot); got != pmdReq {
		t.Errorf("pmd must get the bytes untouched, got %q", got)
	}
	c.Close()

	dwc := "GET /SakeFileServer/download.aspx?fileid=1 HTTP/1.1\r\nHost: x.sake.gs.nintendowifi.net\r\nHost: x.sake.gs.nintendowifi.net\r\n\r\n"
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, dwc)
	if got := wait(t, nasGot); !strings.HasPrefix(got, "PROXY TCP4 127.0.0.1 ") || afterProxy(got) != dwc {
		t.Errorf("NAS must get a PROXY line, then the bytes untouched (duplicate Host kept), got %q", got)
	}
	c.Close()

	// Travel in Time's online config service is one of ours
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET /OnlineConfigService.svc/GetOnlineConfigNintendo HTTP/1.1\r\nHost: onlineconfigservice.ubi.com\r\n\r\n")
	wait(t, nasGot)
	c.Close()

	// the Mario Kart Channel's revived host (mkc.rc24.xyz, its own server is gone) is one of ours
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: mkc.rc24.xyz\r\n\r\n")
	wait(t, nasGot)
	c.Close()

	// Mario Kart Wii's WiiConnect24 downloads (maindl) go to Wiimmfi's race host, which the NAS forwards and adds special ghosts to
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET /raceservice/maindl_us_en.ashx HTTP/1.1\r\nHost: mariokartwii.race.gs.wiimmfi.de\r\n\r\n")
	wait(t, nasGot)
	c.Close()

	// duplicate Host with an unknown name is still DWC-style
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: a\r\nHost: a\r\n\r\n")
	wait(t, nasGot)
	c.Close()

	// ordinary site goes to Caddy with a PROXY v1 header
	req := "GET / HTTP/1.1\r\nHost: example.com\r\nUser-Agent: x\r\n\r\n"
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, req)
	got := wait(t, webGot)
	if !strings.HasPrefix(got, "PROXY TCP4 127.0.0.1 127.0.0.1 ") || !strings.HasSuffix(got, "\r\n"+req) {
		t.Errorf("web backend should get PROXY header then the request, got %q", got)
	}
	c.Close()

	// a lookalike host must not be routed to the NAS
	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: nintendowifi.net.evil.com\r\n\r\n")
	if got := wait(t, webGot); !strings.HasPrefix(got, "PROXY ") {
		t.Errorf("lookalike host leaked to NAS: %q", got)
	}
	c.Close()

	for _, host := range []string{"evilmariokartwii.race.gs.wiimmfi.de", "mariokartwii.race.gs.wiimmfi.de.evil.com", "race.gs.wiimmfi.de"} {
		c, _ = net.Dial("tcp", front)
		io.WriteString(c, "GET / HTTP/1.1\r\nHost: "+host+"\r\n\r\n")
		if got := wait(t, webGot); !strings.HasPrefix(got, "PROXY ") {
			t.Errorf("lookalike %s leaked to NAS: %q", host, got)
		}
		c.Close()
	}

	c, _ = net.Dial("tcp", front)
	io.WriteString(c, "GET / HTTP/1.1\r\nHost: evilmkc.rc24.xyz\r\n\r\n")
	if got := wait(t, webGot); !strings.HasPrefix(got, "PROXY ") {
		t.Errorf("lookalike mkc host leaked to NAS: %q", got)
	}
	c.Close()
}

func TestTLSRouting(t *testing.T) {
	nas, nasGot := capture(t)
	web, webGot := capture(t)
	front := freeAddr(t)
	go serve(front, true, nas, "", web)
	time.Sleep(200 * time.Millisecond)

	hello := func(sni string) {
		c, err := net.Dial("tcp", front)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		_ = tls.Client(c, &tls.Config{ServerName: sni, InsecureSkipVerify: true}).Handshake() // fails, we only need the ClientHello out
	}
	hello("naswii.nintendowifi.net")
	if got := afterProxy(wait(t, nasGot)); got == "" || got[0] != 0x16 {
		t.Errorf("NAS must get a PROXY line, then a raw ClientHello, got %q", got)
	}
	hello("example.com")
	if got := wait(t, webGot); !strings.HasPrefix(got, "PROXY TCP4 ") {
		t.Errorf("web must get PROXY header first, got %q", got[:8])
	}
}

// afterProxy returns what follows a leading PROXY v1 line, or "" if there is none.
func afterProxy(s string) string {
	if !strings.HasPrefix(s, "PROXY ") {
		return ""
	}
	_, rest, _ := strings.Cut(s, "\r\n")
	return rest
}
