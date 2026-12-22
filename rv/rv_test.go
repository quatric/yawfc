package rv

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPacketRoundTrip(t *testing.T) {
	for _, src := range []byte{0x2F, 0x3F} { // auth (plain) and secure (RC4)
		in := &Packet{Src: src, Dst: 0x21, Type: TypeDATA, Flags: FlagReliable | FlagNeedACK, Session: 7, Sig: 0xAABBCCDD,
			Seq: 9, Part: 0, Payload: bytes.Repeat([]byte("hello rabbids "), 40), Compressed: true}
		raw := in.Marshal(AccessKeySum("M5Wruj2j"))
		out, err := Parse(raw)
		if err != nil || !bytes.Equal(out.Payload, in.Payload) || out.Seq != 9 || out.Sig != 0xAABBCCDD || out.Consumed != len(raw) {
			t.Fatalf("src %02x round trip failed: %v %+v", src, err, out)
		}
	}
}

func TestChecksumSeedOnlyOnSecure(t *testing.T) {
	d := []byte{0x21, 1, 2, 3, 4, 5}
	s := d[:]
	if Checksum(s, 0x55) != Checksum(s, 0x00) {
		t.Fatal("auth stream must ignore access key")
	}
	sec := []byte{0x31, 1, 2, 3, 4, 5}
	if Checksum(sec, 0x55) == Checksum(sec, 0x00) {
		t.Fatal("secure stream must use access key")
	}
}

type tclient struct {
	t    *testing.T
	c    *net.UDPConn
	key  byte
	id   uint32 // server-assigned signature we must send
	seq  uint16
	dsrc byte
}

func (c *tclient) send(p *Packet) {
	c.c.Write(p.Marshal(c.key))
}

func (c *tclient) recv() *Packet {
	c.c.SetReadDeadline(time.Now().Add(2 * time.Second))
	b := make([]byte, 4096)
	n, err := c.c.Read(b)
	if err != nil {
		c.t.Fatal("recv:", err)
	}
	p, err := Parse(b[:n])
	if err != nil {
		c.t.Fatal("parse:", err)
	}
	return p
}

func dial(t *testing.T, port uint16, vport byte) *tclient {
	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: int(port)})
	if err != nil {
		t.Fatal(err)
	}
	c := &tclient{t: t, c: conn, key: AccessKeySum("M5Wruj2j"), dsrc: vport}
	c.send(&Packet{Src: vport, Dst: 0x21, Type: TypeSYN, Flags: FlagNeedACK})
	r := c.recv()
	c.id = r.ConnSig
	return c
}

func (c *tclient) connect(payload []byte) *Packet {
	c.send(&Packet{Src: c.dsrc, Dst: 0x21, Type: TypeCONNECT, Flags: FlagNeedACK, Sig: c.id, ConnSig: 0xCAFE, Payload: payload, Compressed: true})
	return c.recv()
}

// rmc sends a call and returns the response body (after callID/method header).
func (c *tclient) rmc(proto byte, method uint32, params []byte) (body []byte, ok bool) {
	var w W
	w.U8(proto | 0x80)
	w.U32(42)
	w.U32(method)
	w.Write(params)
	var m W
	m.U32(uint32(w.Len()))
	m.Write(w.Bytes())
	c.seq++
	c.send(&Packet{Src: c.dsrc, Dst: 0x21, Type: TypeDATA, Flags: FlagReliable | FlagNeedACK, Sig: c.id, Seq: c.seq, Payload: m.Bytes(), Compressed: true})
	if a := c.recv(); !a.Has(FlagACK) {
		c.t.Fatalf("expected ACK, got %+v", a)
	}
	r := c.recv()
	in := &R{B: r.Payload}
	in.U32()
	in.U8()
	if in.U8() != 1 {
		return nil, false
	}
	in.U32()
	in.U32()
	return in.B, true
}

func TestLoginAndSecureFlow(t *testing.T) {
	logf := func(int, string, ...any) {}
	svc := &Services{Players: NewPlayers(), Host: "127.0.0.1", SecurePID: 2, Password: NetZGuestPassword, Logf: logf}
	auth := NewServer("auth", 1, 0, "M5Wruj2j", svc, logf)
	sec := NewServer("secure", 2, 0, "M5Wruj2j", svc, logf)
	for _, s := range []*Server{auth, sec} {
		if err := s.Listen("127.0.0.1"); err != nil {
			t.Fatal(err)
		}
		defer s.Close()
	}
	svc.SecurePort = sec.Port
	for _, s := range []*Server{auth, sec} {
		go s.Serve()
	}

	// 1. Login on the auth server.
	c := dial(t, auth.Port, 0x2F)
	c.connect(nil)
	var p W
	p.Str("rabbid-001")
	body, ok := c.rmc(ProtoTicketGranting, 1, p.Bytes())
	if !ok {
		t.Fatal("login failed")
	}
	r := &R{B: body}
	if r.U32() != CoreNoError {
		t.Fatal("retVal")
	}
	pid := r.U32()
	ticket := r.Buf()
	url := r.Str()
	if r.Err != nil || pid == 0 || len(url) == 0 {
		t.Fatalf("bad login reply pid=%d url=%q err=%v", pid, url, r.Err)
	}
	// ticket = RC4(derivedKey){sessionKey, serverPID, buf} + HMAC
	key := DeriveKey(pid, NetZGuestPassword)
	enc, mac := ticket[:len(ticket)-16], ticket[len(ticket)-16:]
	h := hmac.New(md5.New, key)
	h.Write(enc)
	if !bytes.Equal(h.Sum(nil), mac) {
		t.Fatal("ticket hmac mismatch")
	}
	tr := &R{B: RC4(key, enc)}
	if !bytes.Equal(tr.take(16), SessionKey) || tr.U32() != 2 {
		t.Fatal("ticket content")
	}

	// 2. Secure CONNECT with ticket + RC4(sessionKey){pid, cid, code}, then Register.
	s := dial(t, sec.Port, 0x3F)
	var inner W
	inner.U32(pid)
	inner.U32(7)
	inner.U32(1000)
	var cp W
	cp.Buf(TicketData)
	cp.Buf(append(RC4(SessionKey, inner.Bytes()), make([]byte, 16)...))
	rep := s.connect(cp.Bytes())
	rr := &R{B: rep.Payload}
	if rr.U32() != 4 || rr.U32() != 1001 {
		t.Fatalf("connect reply %x", rep.Payload)
	}
	var reg W
	reg.U32(1)
	reg.Str("prudp:/address=192.168.1.5;port=1234;stream=3;sid=1;PID=2;CID=1;type=2")
	body, ok = s.rmc(ProtoSecure, 1, reg.Bytes())
	if !ok {
		t.Fatal("register failed")
	}
	rb := &R{B: body}
	if rb.U32() != CoreNoError || rb.U32() == 0 || rb.Str() != "prudp:/address=127.0.0.1;port=1234;stream=3;sid=1;PID=2;CID=1;type=3" {
		t.Fatalf("register reply %x", body)
	}
}

// Travel in Time: LoginEx with the svcloc token as NintendoToken; the ticket key comes from the DWC user id.
func TestTravelNintendoLogin(t *testing.T) {
	logf := func(int, string, ...any) {}
	svc := &Services{Players: NewPlayers(), Host: "127.0.0.1", SecurePID: 2, Password: NetZGuestPassword, Login: nintendoLogin, Logf: logf}
	auth := NewServer("tit-auth", 1, 0, TravelAccessKey, svc, logf)
	if err := auth.Listen("127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	go auth.Serve()
	defer auth.Close()

	login := func(token string) (uint32, []byte, bool) {
		c := dial(t, auth.Port, 0x2F)
		c.connect(nil)
		var data W
		data.Str(token)
		var p W
		p.Str("DummyNintendo@quazal.com")
		p.Str("NintendoToken")
		p.U32(uint32(data.Len() + 4))
		p.U32(uint32(data.Len()))
		p.Write(data.Bytes())
		body, ok := c.rmc(ProtoTicketGranting, 2, p.Bytes())
		r := &R{B: body}
		if !ok || r.U32() != CoreNoError {
			return 0, nil, false
		}
		pid := r.U32()
		return pid, r.Buf(), r.Err == nil
	}

	pid, ticket, ok := login(TravelServiceToken(4444333322221, []byte("SR4E")))
	if !ok {
		t.Fatal("login with a valid token failed")
	}
	key := DeriveKey(pid, "4444333322221")
	enc, mac := ticket[:len(ticket)-16], ticket[len(ticket)-16:]
	h := hmac.New(md5.New, key)
	h.Write(enc)
	if !bytes.Equal(h.Sum(nil), mac) {
		t.Fatal("ticket is not keyed by the user id")
	}
	if pid2, _, _ := login(TravelServiceToken(4444333322221, []byte("SR4E"))); pid2 != pid {
		t.Fatalf("same user got pids %d and %d", pid, pid2)
	}
	if _, _, ok := login("NDSforged"); ok {
		t.Fatal("forged token accepted")
	}
}

func TestOnlineConfig(t *testing.T) {
	onlineConfigURL = "prudp:/address=1.2.3.4;port=21170"
	rec := httptest.NewRecorder()
	HandleOnlineConfig(rec, httptest.NewRequest("GET", "http://onlineconfigservice.ubi.com/OnlineConfigService.svc/GetOnlineConfigNintendo?onlineConfigID=x&target=client&nintendoTicket=y", nil))
	if got := rec.Body.String(); !strings.Contains(got, `"Name":"SandboxUrlWII","Values":["prudp:/address=1.2.3.4;port=21170"]`) {
		t.Fatalf("config %s", got)
	}
}

// A console reuses its UDP source port: a new SYN after a CONNECT must start a new session, but a SYN retransmitted
// before the CONNECT must keep the client it already got.
func TestSYNFromReusedAddressStartsNewSession(t *testing.T) {
	s := NewServer("auth", 1, 0, "M5Wruj2j", &Services{Players: NewPlayers()}, func(int, string, ...any) {})
	if err := s.Listen("127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	from := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 9103}
	syn := &Packet{Src: 0x3f, Dst: 0x31, Type: TypeSYN}
	s.handle(syn, from)
	first := s.byAddr[from.String()]
	s.handle(syn, from)
	if s.byAddr[from.String()] != first {
		t.Fatal("a retransmitted SYN replaced a client that had not connected")
	}
	first.IDsend, first.lastSeq = 0xc36b8ac2, 2 // as after a CONNECT and a delivered login
	s.handle(syn, from)
	second := s.byAddr[from.String()]
	if second == first || second.lastSeq != -1 || s.byID[first.IDrecv] != nil {
		t.Fatal("a SYN after CONNECT reused the old session")
	}
}

func TestGatheringList(t *testing.T) {
	b := gatheringList("RGH_PLAYER_XSSCORE", &Player{PID: 1001}).Bytes()
	r := &R{B: b}
	if r.U32() != 1 || r.Str() != "Gathering" {
		t.Fatal("bad list header")
	}
	l1, l2 := r.U32(), r.U32()
	if l1 != l2+4 || int(l2) != len(r.B) {
		t.Fatalf("bad lengths %d %d", l1, l2)
	}
}

// A large reply goes out sendWindow fragments at a time, ACKs let the next ones out, and an unACKed one is resent.
func TestSendWindowAndResend(t *testing.T) {
	logf := func(int, string, ...any) {}
	s := NewServer("t", 2, 0, "M5Wruj2j", nil, logf)
	if err := s.Listen("127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	go s.Serve()
	peer, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	c := &Client{IDrecv: 1, Addr: peer.LocalAddr().(*net.UDPAddr), lastSeq: -1, last: time.Now()}
	s.mu.Lock()
	s.byID[1] = c
	s.mu.Unlock()

	read := func(wait time.Duration, limit int) []uint16 {
		var seqs []uint16
		buf := make([]byte, 4096)
		for len(seqs) < limit {
			peer.SetReadDeadline(time.Now().Add(wait))
			n, _, err := peer.ReadFromUDP(buf)
			if err != nil {
				return seqs
			}
			p, err := Parse(buf[:n])
			if err != nil {
				t.Fatal(err)
			}
			seqs = append(seqs, p.Seq)
		}
		return seqs
	}
	s.sendData(c, &Packet{Src: 0x31, Dst: 0x3F}, make([]byte, fragMax*20))
	first := read(50*time.Millisecond, 100)
	if len(first) != sendWindow {
		t.Fatalf("sent %d fragments before any ACK, want %d", len(first), sendWindow)
	}
	for _, q := range first[1:4] { // ACK three, leave the first unACKed
		s.acked(c, q)
	}
	if got := read(50*time.Millisecond, 100); len(got) != 3 {
		t.Fatalf("%d fragments after 3 ACKs, want 3", len(got))
	}
	if got := read(resendAfter+300*time.Millisecond, 1); len(got) == 0 || got[0] != first[0] {
		t.Fatalf("resent %v, want seq %d first", got, first[0])
	}
}

type recorder struct{ got [][]byte }

func (r *recorder) Handle(_ *Client, req *Request) *Result {
	r.got = append(r.got, append([]byte(nil), req.Params...))
	return &Result{Skip: true}
}
func (r *recorder) Connect(*Client, []byte) []byte { return nil }

// A fragment sent again after a lost ACK is ACKed but not added twice, and one that arrives after a lost fragment is
// left for the client to send again.
func TestFragmentsResentAndLost(t *testing.T) {
	h := &recorder{}
	s := NewServer("t", 2, 0, "M5Wruj2j", h, func(int, string, ...any) {})
	if err := s.Listen("127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	peer, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	from := peer.LocalAddr().(*net.UDPAddr)
	for _, start := range []uint16{2, 0xFFFE} { // the second numbering wraps in mid-message
		h.got = nil
		c := &Client{IDrecv: 1, Addr: from, lastSeq: int(start) - 1, last: time.Now()}
		s.byID[1] = c
		var m W
		m.U32(9 + 6)
		m.U8(0x80 | 24)
		m.U32(7)
		m.U32(5)
		m.Write([]byte("abcdef"))
		b := m.Bytes()
		parts := [][]byte{b[:5], b[5:14], b[14:16], b[16:]}
		send := func(i int) (acked bool) {
			part := byte(i + 1)
			if i == len(parts)-1 {
				part = 0
			}
			s.handle(&Packet{Src: 0x3F, Dst: 0x31, Type: TypeDATA, Flags: FlagReliable | FlagNeedACK, Sig: 1, Seq: start + uint16(i),
				Part: part, Payload: parts[i]}, from)
			_ = peer.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
			_, _, err := peer.ReadFromUDP(make([]byte, 2048))
			return err == nil
		}
		for _, step := range []struct {
			part int
			ack  bool
		}{{0, true}, {0, true}, {2, false}, {1, true}, {0, true}, {2, true}, {1, true}, {3, true}, {3, true}, {2, true}} {
			if got := send(step.part); got != step.ack {
				t.Fatalf("start %#x: fragment %d ACKed %v, want %v", start, step.part, got, step.ack)
			}
		}
		if len(h.got) != 1 || string(h.got[0]) != "abcdef" {
			t.Fatalf("start %#x: delivered %q, want one \"abcdef\"", start, h.got)
		}
	}
}
