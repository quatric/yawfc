package nas

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"wwfc/common"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

type httpListener struct {
	net.Listener
}

type nasInConn struct {
	net.Conn
	in     io.Reader
	ready  chan struct{} // closed once remote is known (after reading an optional PROXY header)
	remote net.Addr
	// ownLimit is set while a handler has a write deadline of its own.
	ownLimit atomic.Bool
}

func (c *nasInConn) Read(b []byte) (int, error) { return c.in.Read(b) }

// RemoteAddr is first called from net/http's per-connection goroutine, so waiting here never blocks Accept.
func (c *nasInConn) RemoteAddr() net.Addr {
	if c.ready != nil {
		<-c.ready
	}
	if c.remote != nil {
		return c.remote
	}
	return c.Conn.RemoteAddr()
}

// Write gives a client that has stopped reading a minute per chunk, not for ever, unless the handler set a limit of
// its own. Downloads stay unlimited in size.
func (c *nasInConn) Write(b []byte) (int, error) {
	if !c.ownLimit.Load() {
		_ = c.Conn.SetWriteDeadline(time.Now().Add(time.Minute))
	}
	return c.Conn.Write(b)
}

// SetWriteDeadline notes a handler's own limit; the zero time returns to the limit per chunk.
func (c *nasInConn) SetWriteDeadline(t time.Time) error {
	c.ownLimit.Store(!t.IsZero())
	return c.Conn.SetWriteDeadline(t)
}

var (
	webConnections = common.NewConnLimiter(64, 4000)
	// New encrypted connections cost an RSA operation each.
	handshakeRate = common.NewRateLimiter(5, 60)
)

// limitedConn gives back its place when closed.
type limitedConn struct {
	net.Conn
	release func()
}

func (c *limitedConn) Close() error {
	c.release()
	return c.Conn.Close()
}

// acceptLimited accepts the next connection that has a place.
func acceptLimited(l net.Listener) (net.Conn, error) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return nil, err
		}
		release, ok := webConnections.Acquire(conn.RemoteAddr().String())
		if !ok {
			_ = conn.Close()
			continue
		}
		return &limitedConn{Conn: conn, release: sync.OnceFunc(release)}, nil
	}
}

func (c *nasInConn) Close() error {
	err := c.Conn.Close()
	if closer, ok := c.in.(io.Closer); ok {
		_ = closer.Close()
	}
	return err
}

// dropOnPanic is deferred by the goroutines that read what a stranger sends. Nothing else recovers there, so a panic
// would take the whole server down instead of one connection.
func dropOnPanic(conn net.Conn, pw *io.PipeWriter) {
	if r := recover(); r != nil {
		logging.Error("NAS:"+conn.RemoteAddr().String(), "Panic while reading the connection:", r)
		if pw != nil {
			_ = pw.CloseWithError(io.ErrUnexpectedEOF)
		}
		_ = conn.Close()
	}
}

func (l *httpListener) Accept() (net.Conn, error) {
	conn, err := acceptLimited(l.Listener)
	if err != nil {
		return nil, err
	}

	pr, pw := io.Pipe()
	c := &nasInConn{Conn: conn, in: pr, ready: make(chan struct{})}
	go func() {
		defer dropOnPanic(conn, pw)
		pc := withProxyHeader(conn)
		c.remote = pc.RemoteAddr()
		close(c.ready)
		r := pc.r
		if err := filterDuplicateHost(pw, r); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_, err := io.Copy(pw, r)
		_ = pw.CloseWithError(err)
	}()
	return c, nil
}

func listenAndServe() {
	logging.Notice("NAS", "Starting HTTP server on", aurora.BrightCyan(server.Addr))

	l, err := net.Listen("tcp", server.Addr)
	common.ShouldNotError(err)
	listener := &httpListener{Listener: l}

	err = server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}

// pmdAddress is where the NAS also listens for Pokémon Mystery Dungeon, or "" when that is turned off. The games
// name the port themselves (naswii.pokewii.net:81).
func pmdAddress(host, port, nasPort string) string {
	if port == "" {
		port = "81"
	}
	if port == "0" || port == nasPort {
		return ""
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), port)
}

// listenAndServePMD serves the NAS on the games' port as well. A port that cannot be taken is reported and left, so
// that it does not stop the other games.
func listenAndServePMD(srv *http.Server) {
	l, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		logging.Error("NAS", "Pokemon Mystery Dungeon port:", err)
		return
	}
	logging.Notice("NAS", "Starting HTTP server on", aurora.BrightCyan(srv.Addr))
	if err := srv.Serve(&httpListener{Listener: l}); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logging.Error("NAS", "Pokemon Mystery Dungeon port:", err)
	}
}

type tlsListener struct {
	net.Listener
	ready    chan net.Conn
	done     chan struct{}
	startRun sync.Once
}

// acceptLoop keeps pulling raw connections off the underlying listener and, for each one, starts
// its crypto handshake in its own goroutine so a slow or stalled handshake (real DS/Wii hardware
// doing 1024-bit RSA in software, several at once) never blocks accepting the next connection.
func (l *tlsListener) acceptLoop() {
	for {
		conn, err := acceptLimited(l.Listener)
		if err != nil {
			close(l.done)
			return
		}

		go func() {
			defer dropOnPanic(conn, nil)
			pc := withProxyHeader(conn)
			// A NoSSL-patched game speaks plain HTTP to the same host and port; a request starts with an upper-case
			// method letter, a TLS (0x16) or SSLv2-style (0x80) hello never does.
			if b, err := pc.r.Peek(1); err == nil && b[0] >= 'A' && b[0] <= 'Z' {
				pr, pw := io.Pipe()
				go func() {
					defer dropOnPanic(pc, pw)
					if err := filterDuplicateHost(pw, pc.r); err != nil {
						_ = pw.CloseWithError(err)
						return
					}
					_, err := io.Copy(pw, pc.r)
					_ = pw.CloseWithError(err)
				}()
				select {
				case l.ready <- &nasInConn{Conn: pc, in: pr, remote: pc.RemoteAddr()}:
				case <-l.done:
					_ = pc.Close()
				}
				return
			}
			// A client pinned to another revival gets its TLS connection passed through untouched, as its GameSpy
			// connections are (a Wiimmfi-patched game expects Wiimmfi's own certificate). The connection names no host,
			// so use the last one the client asked for over HTTP (ca.nas.wiimmfi.de, then main.nas.wiimmfi.de on the same
			// server). A DS handed to Wiimmfi is terminated here instead, see TLSPassthroughHost.
			clientIP := common.HostOf(pc.RemoteAddr().String())
			// Game Sync goes where this console's service token request went, see common/gamesync.go.
			if up := common.GameSyncTarget(clientIP); up != "" {
				module := "NAS-TLS:" + pc.RemoteAddr().String()
				logging.Info(module, "Relaying Game Sync to", aurora.Cyan(up))
				sent, received, err := common.PipeTCPStats(pc, up)
				logging.Info(module, "Game Sync relay ended:", sent, "bytes sent,", received, "received, error:", err)
				return
			}
			if common.ClientUpstream(clientIP) == "" {
				// The pin is gone (the game ran on past its 30 minutes and retried its login without another CA download),
				// but the DNS server just saw the console look up a Wiimmfi NAS name: its TLS is Wiimmfi's.
				if host := common.WiimmfiDNSHost(clientIP); host != "" {
					if pin := common.WiimmfiHostPin(host); pin != "" {
						logging.Info("NAS-TLS:"+pc.RemoteAddr().String(), "Pinning to Wiimmfi: its DNS lookup of", aurora.Cyan(host), "just came in")
						common.SetClientUpstream(clientIP, pin)
						common.SetClientHost(clientIP, host)
					}
				}
			}
			if pin := common.ClientUpstream(clientIP); pin != "" {
				host := common.TLSPassthroughHost(pin, common.ClientHost(clientIP), common.GetConfig().FallbackDNS, common.GetConfig().FallbackDNSDS)
				if up := common.UpstreamFor(pin, host); host != "" && up != "" {
					module := "NAS-TLS:" + pc.RemoteAddr().String()
					logging.Info(module, "Forwarding TLS to", aurora.Cyan(up), "for", aurora.Cyan(host))
					sent, received, err := common.PipeTCPStats(pc, net.JoinHostPort(up, "443"))
					logging.Info(module, "TLS forward ended:", sent, "bytes sent,", received, "received, error:", err)
					return
				}
			}
			if !handshakeRate.Allow(pc.RemoteAddr().String()) {
				_ = conn.Close()
				return
			}
			tlsConn := tlsConnection{
				Conn: pc,
			}

			// Do the crypto handshake here, before this connection is ever handed to net/http's
			// Serve() loop. net/http's own connReader sets/re-arms read deadlines on the raw
			// socket in the background for its own idle/timeout bookkeeping, independently of
			// anything we do once a request is being handled - that raced against (and silently
			// undid) an attempt to clear the deadline from within the handshake itself. Finishing
			// the handshake up front, the same way crypto/tls.Listener does, means net/http never
			// sees the connection until our custom protocol is done with it.
			if err := tlsConn.handleTLSHandshake(); err != nil {
				logging.Warn("NAS-TLS:"+tlsConn.RemoteAddr().String(), "TLS handshake failed:", err)
				_ = conn.Close()
				return
			}

			pr, pw := io.Pipe()
			go func() {
				defer dropOnPanic(conn, pw)
				r := bufio.NewReader(&tlsConn)
				if err := filterDuplicateHost(pw, r); err != nil {
					_ = pw.CloseWithError(err)
					return
				}
				_, err := io.Copy(pw, r)
				_ = pw.CloseWithError(err)
			}()
			select {
			case l.ready <- &nasInConn{
				Conn: &tlsConn,
				in:   pr,
			}:
			case <-l.done:
				_ = tlsConn.Close()
			}
		}()
	}
}

func (l *tlsListener) Accept() (net.Conn, error) {
	l.startRun.Do(func() {
		l.ready = make(chan net.Conn)
		l.done = make(chan struct{})
		go l.acceptLoop()
	})
	select {
	case c := <-l.ready:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func listenAndServeTLS() {
	logging.Notice("NAS", "Starting HTTPS server on", aurora.BrightCyan(tlsServer.Addr))

	l, err := net.Listen("tcp", tlsServer.Addr)
	common.ShouldNotError(err)
	listener := &tlsListener{Listener: l}

	defer func() {
		common.ShouldNotError(listener.Close())
	}()

	err = tlsServer.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}

// readLine is ReadString('\n') for a line of at most maxNASHeaderBytes.
func readLine(r *bufio.Reader) (string, error) {
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		line = append(line, part...)
		if len(line) > maxNASHeaderBytes {
			return "", errors.New("line too long")
		}
		if !errors.Is(err, bufio.ErrBufferFull) {
			return string(line), err
		}
	}
}

// filterDuplicateHost wraps a net.Conn and filters out duplicate Host headers from the HTTP request,
// making the invalid requests sent by DWC acceptable to the standard library's HTTP server.
func filterDuplicateHost(w *io.PipeWriter, r *bufio.Reader) error {
	// Read the first line of the HTTP request
	line, err := readLine(r)
	_, errPipe := w.Write([]byte(line))
	if err != nil || errPipe != nil {
		return errPipe
	}

	// Is this an HTTP request we handle?
	if !strings.HasSuffix(line, "HTTP/1.1\r\n") {
		return nil
	}

	// Iterate through the HTTP headers and remove any duplicate Host headers
	hostSeen := false
	for errPipe == nil {
		line, err = readLine(r)
		if err != nil || line == "\r\n" || line == "\n" {
			_, errPipe = w.Write([]byte(line))
			break
		}

		if strings.HasPrefix(strings.ToLower(line), "host:") {
			if hostSeen {
				continue
			}
			hostSeen = true
		}
		_, errPipe = w.Write([]byte(line))
	}
	return errPipe
}
