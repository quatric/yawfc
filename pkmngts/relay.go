package pkmngts

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"wwfc/common"
	"wwfc/logging"
)

const (
	upstreamHost    = "gamestats2.gs.nintendowifi.net"
	setProfilePath  = "/pokemondpds/common/setProfile.asp"
	resultPath      = "/pokemondpds/worldexchange/result.asp"
	postFinishPath  = "/pokemondpds/worldexchange/post_finish.asp"
	codeLifetime    = 24 * time.Hour
	maxAttempts     = 5
	mailsPerAddress = 3  // registration codes a day to one Wii
	mailsPerClient  = 10 // and from one IP address

	// The second value of setProfile's answer. The first is always 0 here.
	authOK         = 0 // confirmed (and the normal answer outside registration)
	authSent       = 1 // the registration code is on its way
	authSendFailed = 2
	authWrongCode  = 3
)

var (
	hostPattern    = regexp.MustCompile(`(?i)^gamestats2?\.gs\.nintendowifi\.net(:\d+)?$`)
	addressPattern = regexp.MustCompile(`^w\d{16}@rc24\.xyz$`)
)

// Mailer sends a plain text message.
type Mailer func(to, subject string, lines []string) error

type relay struct {
	upstream *url.URL
	store    Store
	mail     Mailer
	client   *http.Client
	proxy    *httputil.ReverseProxy
	secret   []byte
	now      func() time.Time

	mu   sync.Mutex // guards read-modify-write of records, and sent
	sent map[string][]time.Time
}

func newRelay(upstream *url.URL, store Store, mail Mailer) *relay {
	r := &relay{
		upstream: upstream,
		store:    store,
		mail:     mail,
		client:   &http.Client{Timeout: 8 * time.Second},
		secret:   make([]byte, 32),
		now:      time.Now,
		sent:     map[string][]time.Time{},
	}
	_, _ = rand.Read(r.secret)
	r.proxy = &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(upstream)
			p.Out.Host = upstreamHost
		},
		ModifyResponse: r.observe,
	}
	return r
}

func (s *relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == setProfilePath {
		s.setProfile(w, r)
		return
	}
	s.proxy.ServeHTTP(w, r)
}

// useDNS looks the upstream up with the given DNS server, so that a name this server answers for (such as
// gamestats2.gs.nintendowifi.net) leads to the other revival and not back here.
func (s *relay) useDNS(server string) {
	if _, _, err := net.SplitHostPort(server); err != nil {
		server = net.JoinHostPort(server, "53")
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second, Resolver: &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, server)
		},
	}}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = dialer.DialContext
	s.client.Transport = transport
	s.proxy.Transport = transport
}

// update changes one player's record. change returns false to leave it alone.
func (s *relay) update(pid uint32, change func(r *Record, found bool) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, found, err := s.store.Get(pid)
	if err == nil && change(&rec, found) {
		err = s.store.Put(rec)
	}
	if err != nil {
		logging.Error("PKGTS", "Database:", err)
	}
}

// observe watches relayed answers for what decides whether a player's deposit is still to be watched.
func (s *relay) observe(resp *http.Response) error {
	req := resp.Request
	pid64, err := strconv.ParseUint(req.URL.Query().Get("pid"), 10, 32)
	if err != nil || resp.StatusCode != http.StatusOK || req.URL.Query().Get("data") == "" {
		return nil
	}
	pid := uint32(pid64)
	switch {
	case strings.HasSuffix(req.URL.Path, postFinishPath):
		s.update(pid, func(r *Record, found bool) bool {
			r.Watching = true
			return found
		})
	case strings.HasSuffix(req.URL.Path, resultPath):
		// The player is looking at a traded Pokemon themselves: no message needed for it.
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return err
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))
		if len(body) == recordLen {
			s.update(pid, func(r *Record, found bool) bool {
				r.LastTrade, r.Watching = tradeHash(body), false
				return found
			})
		}
	}
	return nil
}

func tradeHash(record []byte) string {
	h := sha256.Sum256(record)
	return hex.EncodeToString(h[:])
}

// token is the challenge for a setProfile.asp request, which is answered here and not by the upstream.
func (s *relay) token(pid string) string {
	h := sha256.Sum256(append([]byte(pid+"\n"), s.secret...))
	return base64.URLEncoding.EncodeToString(h[:])[:32]
}

func (s *relay) setProfile(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pidText := query.Get("pid")
	pid64, err := strconv.ParseUint(pidText, 10, 32)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	if query.Get("data") == "" && query.Get("hash") == "" {
		reply(w, []byte(s.token(pidText)))
		return
	}
	if subtle.ConstantTimeCompare([]byte(query.Get("hash")), []byte(requestHash(s.token(pidText)))) != 1 {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	pid, body, err := decodeData(query.Get("data"))
	if err != nil || pid != uint32(pid64) || len(body) != profileLen {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	address := string(bytes.TrimRight(body[offAddress:offAddress+addressLen], "\x00"))
	// The game builds w<Wii number>@wii.com; Wii mail is delivered through rc24.xyz.
	if name, ok := strings.CutSuffix(address, "@wii.com"); ok {
		address = name + "@rc24.xyz"
	}
	client := int(int16(binary.LittleEndian.Uint16(body[offClient:])))
	password := int(int16(binary.LittleEndian.Uint16(body[offPassword:])))

	// Registration, first step: the game has no password yet and asks for a code by Wii message.
	if password == -1 && address != "" {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		replyAuth(w, s.register(pid, host, address, client))
		return
	}

	// Registration, second step: the code comes back in the password field.
	if auth, ok := s.confirm(pid, address, client, password); ok {
		replyAuth(w, auth)
		return
	}

	// An ordinary visit to the GTS.
	s.update(pid, func(rec *Record, found bool) bool {
		if !found || rec.Address == "" {
			return false
		}
		rec.Enabled = body[offNotify] != 0 && address == rec.Address
		rec.Watching = true
		return true
	})

	// The upstream sends no mail, so it has no need for the player's Wii number or codes.
	clear(body[offAddress : offNotify+1])
	clear(body[offClient:])
	answer, err := s.request(r.Context(), setProfilePath, pid, body)
	if err != nil {
		logging.Error("PKGTS", "Upstream setProfile:", err)
		http.Error(w, "Bad gateway", http.StatusBadGateway)
		return
	}
	reply(w, answer)
}

// allow counts a registration mail against the address and the client that asked for it.
func (s *relay) allow(address, client string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := s.now().Add(-24 * time.Hour)
	for key, times := range s.sent {
		for len(times) > 0 && times[0].Before(cutoff) {
			times = times[1:]
		}
		if len(times) == 0 {
			delete(s.sent, key)
		} else {
			s.sent[key] = times
		}
	}
	if len(s.sent[address]) >= mailsPerAddress || len(s.sent[client]) >= mailsPerClient {
		return false
	}
	s.sent[address] = append(s.sent[address], s.now())
	s.sent[client] = append(s.sent[client], s.now())
	return true
}

func (s *relay) register(pid uint32, clientIP, address string, client int) uint32 {
	// Only a real Wii number (checksum included): anything else would let a forged request mail a stranger.
	if !addressPattern.MatchString(address) || common.BadWiiAddress(address) || !s.allow(address, clientIP) {
		return authSendFailed
	}
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return authSendFailed
	}
	code := 1000 + int(n.Int64())

	stored := false
	s.update(pid, func(r *Record, _ bool) bool {
		r.PendingAddress, r.PendingCode, r.PendingClient = address, code, client
		r.PendingUntil, r.Attempts = s.now().Add(codeLifetime), 0
		stored = true
		return true
	})
	if !stored {
		return authSendFailed
	}
	if err := s.mail(address, "GTS registration code", []string{
		"Someone asked to be told about Pokemon GTS trades on this Wii.",
		fmt.Sprintf("Your registration code is %04d", code),
		"Type these four digits into your game. If this was not you, ignore this message.",
	}); err != nil {
		logging.Error("PKGTS", "Registration mail:", err)
		return authSendFailed
	}
	return authSent
}

// confirm checks a typed code. ok is false when the request is not part of a registration.
func (s *relay) confirm(pid uint32, address string, client, password int) (auth uint32, ok bool) {
	s.update(pid, func(r *Record, found bool) bool {
		if !found || r.PendingAddress == "" || r.PendingAddress != address || r.PendingClient != client {
			return false
		}
		ok = true
		if r.Attempts >= maxAttempts || s.now().After(r.PendingUntil) || password != r.PendingCode {
			r.Attempts++
			auth = authWrongCode
			return true
		}
		auth = authOK
		r.Address, r.Enabled, r.Watching = r.PendingAddress, true, true
		r.PendingAddress, r.PendingCode, r.PendingClient, r.Attempts = "", 0, 0, 0
		return true
	})
	return auth, ok
}

// request performs both halves of a gamestats2 request against the upstream.
func (s *relay) request(ctx context.Context, path string, pid uint32, body []byte) ([]byte, error) {
	get := func(query url.Values) ([]byte, error) {
		u := s.upstream.JoinPath(path)
		u.RawQuery = query.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Host = upstreamHost
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("%s: %s", path, resp.Status)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 4096))
	}

	query := url.Values{"pid": {strconv.FormatUint(uint64(pid), 10)}}
	token, err := get(query)
	if err != nil {
		return nil, err
	}
	query.Set("hash", requestHash(string(token)))
	query.Set("data", encodeData(pid, body))
	return get(query)
}

// poll asks the upstream about every watched player and mails those whose Pokemon was traded.
func (s *relay) poll(ctx context.Context, pause time.Duration) {
	records, err := s.store.Watching()
	if err != nil {
		logging.Error("PKGTS", "Database:", err)
		return
	}
	for _, rec := range records {
		answer, err := s.request(ctx, resultPath, rec.PID, nil)
		switch {
		case err != nil:
			logging.Warn("PKGTS", "Upstream result:", err)
		case len(answer) == 2 && answer[0] == 5: // nothing deposited
			s.update(rec.PID, func(r *Record, found bool) bool {
				r.Watching = false
				return found
			})
		case len(answer) == recordLen:
			s.notify(rec.PID, tradeHash(answer))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}
	}
}

func (s *relay) notify(pid uint32, trade string) {
	s.mu.Lock()
	rec, found, err := s.store.Get(pid)
	s.mu.Unlock()
	if err != nil || !found || !rec.Enabled || rec.Address == "" {
		return
	}
	if rec.LastTrade != trade {
		if err := s.mail(rec.Address, "Your Pokemon was traded!", []string{
			"A Pokemon you offered on the GTS has been traded.",
			"Visit the GTS in your game to receive your new Pokemon.",
		}); err != nil {
			logging.Error("PKGTS", "Trade mail:", err)
			return // still watched: tried again next round
		}
	}
	s.update(pid, func(r *Record, found bool) bool {
		r.LastTrade, r.Watching = trade, false
		return found
	})
}

func reply(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = w.Write(body)
}

func replyAuth(w http.ResponseWriter, auth uint32) {
	answer := make([]byte, 8)
	binary.LittleEndian.PutUint32(answer[4:], auth)
	reply(w, answer)
}
