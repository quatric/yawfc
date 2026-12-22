// l4front sits on ports 80/443 in front of Caddy and splits traffic by peeking at the first bytes:
// Nintendo/GameSpy hosts (and any request with duplicate Host headers, which only DWC sends and Go's
// HTTP server rejects) go raw to the WFC server; everything else goes to Caddy with a PROXY protocol v1
// header so Caddy still sees the real client address. Stdlib only.
package main

import (
	"bytes"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	peekTimeout = 3 * time.Second
	maxPeek     = 16 << 10
)

var nasHost = regexp.MustCompile(`(?i)((^|\.)nintendowifi\.net|(^|\.)gamespy\.com|nas\.quatricsoftware\.com|nas\.yawfc\.com|naswii\.wiimmfi\.de|(^|\.)onlineconfigservice\.ubi\.com|(^|\.)gs1\.motoheroz\.com|(^|\.)bbxserver\.ea\.com|(^|\.)wf001\.wifi\.square-enix\.com|(^|\.)gold\.gameloft\.com|(^|\.)blastworksdepot\.com|(^|\.)mkc\.rc24\.xyz|(^|\.)mariokartwii\.race\.gs\.wiimmfi\.de)$`)
var pmdHost = regexp.MustCompile(`(?i)pokewii\.net$`)

// peekHTTP reads until the end of the request headers (or limits) and returns what it read.
func peekHTTP(c net.Conn) []byte {
	_ = c.SetReadDeadline(time.Now().Add(peekTimeout))
	defer func() { _ = c.SetReadDeadline(time.Time{}) }()
	var buf []byte
	tmp := make([]byte, 4096)
	for len(buf) < maxPeek {
		n, err := c.Read(tmp)
		buf = append(buf, tmp[:n]...)
		if bytes.Contains(buf, []byte("\r\n\r\n")) || bytes.Contains(buf, []byte("\n\n")) || err != nil {
			break
		}
	}
	return buf
}

// routeHTTP returns the raw backend to send this HTTP request to ("nas", "pmd",
// or "" for Caddy): pmd wins on a pokewii.net Host match, nas wins on a
// Nintendo/GameSpy Host match, and an unrecognized duplicated Host header
// (only DWC sends that, Go's HTTP server rejects it) falls back to nas, the
// original single-backend behavior, to avoid changing it for existing clients.
func routeHTTP(head []byte, nas, pmd string) string {
	hosts := 0
	for _, line := range strings.Split(string(head), "\n")[1:] {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			break
		}
		if len(line) > 5 && strings.EqualFold(line[:5], "host:") {
			hosts++
			h := strings.TrimSpace(line[5:])
			if i := strings.LastIndex(h, ":"); i > 0 && !strings.Contains(h[i:], "]") {
				h = h[:i]
			}
			if pmd != "" && pmdHost.MatchString(h) {
				return pmd
			}
			if nas != "" && nasHost.MatchString(h) {
				return nas
			}
		}
	}
	if hosts > 1 && nas != "" {
		return nas
	}
	return ""
}

// peekTLS reads one full TLS record (the ClientHello).
func peekTLS(c net.Conn) []byte {
	_ = c.SetReadDeadline(time.Now().Add(peekTimeout))
	defer func() { _ = c.SetReadDeadline(time.Time{}) }()
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(c, hdr); err != nil {
		return hdr[:0]
	}
	if hdr[0] != 0x16 {
		return hdr
	}
	n := int(hdr[3])<<8 | int(hdr[4])
	if n > maxPeek {
		return hdr
	}
	body := make([]byte, n)
	m, _ := io.ReadFull(c, body)
	return append(hdr, body[:m]...)
}

// sniOf extracts the SNI from a ClientHello by letting crypto/tls parse it.
func sniOf(hello []byte) string {
	var sni string
	srv := tls.Server(&replayConn{r: bytes.NewReader(hello)}, &tls.Config{
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			sni = h.ServerName
			return nil, io.EOF // abort the handshake once we have the name
		},
	})
	_ = srv.Handshake()
	return sni
}

type replayConn struct {
	r io.Reader
}

func (c *replayConn) Read(b []byte) (int, error)       { return c.r.Read(b) }
func (c *replayConn) Write(b []byte) (int, error)      { return len(b), nil }
func (c *replayConn) Close() error                     { return nil }
func (c *replayConn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *replayConn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *replayConn) SetDeadline(time.Time) error      { return nil }
func (c *replayConn) SetReadDeadline(time.Time) error  { return nil }
func (c *replayConn) SetWriteDeadline(time.Time) error { return nil }

func proxyHeader(c net.Conn) string {
	src, ok1 := c.RemoteAddr().(*net.TCPAddr)
	dst, ok2 := c.LocalAddr().(*net.TCPAddr)
	if !ok1 || !ok2 {
		return "PROXY UNKNOWN\r\n"
	}
	fam := "TCP4"
	if src.IP.To4() == nil {
		fam = "TCP6"
	}
	return fmt.Sprintf("PROXY %s %s %s %d %d\r\n", fam, src.IP, dst.IP, src.Port, dst.Port)
}

func pipe(client net.Conn, backend string, withProxy bool, head []byte) {
	defer client.Close()
	b, err := net.DialTimeout("tcp", backend, 5*time.Second)
	if err != nil {
		log.Printf("dial %s: %v", backend, err)
		return
	}
	defer b.Close()
	if withProxy {
		if _, err := io.WriteString(b, proxyHeader(client)); err != nil {
			return
		}
	}
	if _, err := b.Write(head); err != nil {
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(b, client)
		if tc, ok := b.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(client, b)
		if tc, ok := client.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
}

func serve(listen string, tlsMode bool, nas, pmd, web string) error {
	return serveListener(listen, tlsMode, nas, pmd, web, false)
}

// serveListener is serve with an extra forceNAS option: when true, every connection goes straight
// to nas with no routing check at all (used by -nas-tls-extra, where simply reaching this
// listener's own dedicated address already identifies the intended host).
func serveListener(listen string, tlsMode bool, nas, pmd, web string, forceNAS bool) error {
	l, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	log.Printf("listening on %s (tls=%v) nas=%s pmd=%s web=%s forceNAS=%v", listen, tlsMode, nas, pmd, web, forceNAS)
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		go func() {
			if forceNAS {
				// Transparent relay, no peeking: the upstream l4front hop that routed traffic
				// here already peeked the real client's ClientHello and prepended its own PROXY
				// v1 header for it (see the main nas-tls routing below, which always does this
				// for anything bound to nas). Peeking and re-wrapping here would both misparse
				// that already-prepended PROXY line as if it were the start of a fresh TLS
				// record, and double-wrap it, corrupting the stream wwfc receives.
				pipe(c, nas, false, nil)
				return
			}
			var head []byte
			backend := ""
			if tlsMode {
				head = peekTLS(c)
				sni := sniOf(head)
				// A real DS/Wii SSLv3 ClientHello has no SNI extension at all, but it's
				// identifiable by its record-layer version (0x03 0x00 = SSLv3); every
				// modern client negotiates at least TLS 1.0 (0x03 0x01+). Route that case
				// to the NAS exploit TLS even with no SNI match. There's no pmd-tls backend
				// yet: a pokewii.net SNI falls through to nas below if it's empty, same as
				// before this routed anything beyond a single NAS backend.
				isSSLv3 := len(head) >= 3 && ((head[1] == 0x03 && head[2] == 0x00) || head[0] == 0x80) // 0x80 = SSLv2-framed hello, as Wii games like Call of Duty send
				if nas != "" && (nasHost.MatchString(sni) || (sni == "" && isSSLv3)) {
					backend = nas
				}
			} else {
				head = peekHTTP(c)
				backend = routeHTTP(head, nas, pmd)
			}
			if backend != "" {
				// wwfc reads the PROXY header for the real client IP (per-game routing); pmdungeon can't.
				pipe(c, backend, backend == nas, head)
			} else {
				pipe(c, web, true, head)
			}
		}()
	}
}

func main() {
	httpL := flag.String("http", ":80", "plain HTTP listen address(es), comma separated")
	httpsL := flag.String("https", ":443", "TLS listen address(es), comma separated")
	nasHTTP := flag.String("nas-http", "", "WFC server HTTP backend (host:port)")
	nasTLS := flag.String("nas-tls", "", "WFC server TLS backend (host:port), empty = send all TLS to Caddy")
	pmdHTTP := flag.String("pmd-http", "", "pmdungeon server HTTP backend (host:port), matched on a pokewii.net Host header")
	webHTTP := flag.String("web-http", "127.0.0.1:8080", "Caddy HTTP backend (PROXY protocol v1)")
	webTLS := flag.String("web-tls", "127.0.0.1:8443", "Caddy HTTPS backend (PROXY protocol v1)")
	nasTLSExtra := flag.String("nas-tls-extra", "", "extra WFC TLS listen address=backend pairs, comma separated "+
		"(listen:port=host:port,...); each gets its own listener, routed the same as -nas-tls but to its own "+
		"backend - for a host needing its own cert on the DS-exploit path, which carries no SNI to pick by")
	flag.Parse()
	errc := make(chan error, 8)
	for _, a := range strings.Split(*httpL, ",") {
		if a = strings.TrimSpace(a); a != "" {
			go func() { errc <- serve(a, false, *nasHTTP, *pmdHTTP, *webHTTP) }()
		}
	}
	for _, a := range strings.Split(*httpsL, ",") {
		if a = strings.TrimSpace(a); a != "" {
			go func() { errc <- serve(a, true, *nasTLS, "", *webTLS) }()
		}
	}
	for _, pair := range strings.Split(*nasTLSExtra, ",") {
		if pair = strings.TrimSpace(pair); pair == "" {
			continue
		}
		listenAddr, backend, ok := strings.Cut(pair, "=")
		if !ok || listenAddr == "" || backend == "" {
			log.Fatalf("-nas-tls-extra: bad pair %q, want listen:port=host:port", pair)
		}
		go func() { errc <- serveListener(listenAddr, true, backend, "", *webTLS, true) }()
	}
	log.Fatal(<-errc)
}
