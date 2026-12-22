package rv

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"
)

// The game holds at most ~127 fragments of one message (a 128-fragment reply
// never gets its last part ACKed); its recv buffer is 4096 bytes, so send
// bigger fragments while staying under a typical 1500-byte MTU.
const fragMax = 1300

// Reliable packets we send wait in a per-client queue until the client ACKs them. Only sendWindow are in flight at a
// time, because a Wii drops a burst of fragments (a 120 KB figurine is ~130 of them), and lost ones are resent.
const (
	sendWindow  = 8
	resendAfter = 400 * time.Millisecond
	maxTries    = 25
)

type outPkt struct {
	p     *Packet
	sent  time.Time
	tries int
}

// Request is one decoded RMC call.
type Request struct {
	Proto        uint16
	Call, Method uint32
	Params       []byte
	SrcVPort     byte
}

// Result is a handler's reply. Err != 0 sends an RMC error; Skip sends only the ACK.
type Result struct {
	Body []byte
	Err  uint32
	Skip bool
}

type Handler interface {
	Handle(c *Client, r *Request) *Result
	// Connect validates a secure CONNECT payload and returns the reply payload.
	Connect(c *Client, payload []byte) []byte
}

type Client struct {
	IDrecv, IDsend uint32
	Addr           *net.UDPAddr
	SeqOut         uint16
	Session        byte
	SPID           uint32
	SPort          uint16
	Player         *Player
	frag           []byte
	out            []*outPkt // reliable packets not yet ACKed, oldest first; guarded by Server.mu
	lastSeq        int       // of the newest reliable packet taken in, -1 before the first
	last           time.Time
}

type Server struct {
	Name      string
	PID       uint32
	Port      uint16
	Key       string
	Handler   Handler
	Logf      func(level int, format string, a ...any)
	conn      *net.UDPConn
	mu        sync.Mutex
	byID      map[uint32]*Client
	byAddr    map[string]*Client
	next      uint32
	keySum    byte
	done      chan struct{}
	closeOnce sync.Once
}

func NewServer(name string, pid uint32, port uint16, accessKey string, h Handler, logf func(int, string, ...any)) *Server {
	return &Server{Name: name, PID: pid, Port: port, Key: accessKey, Handler: h, Logf: logf,
		byID: map[uint32]*Client{}, byAddr: map[string]*Client{}, next: 0x12345678, keySum: AccessKeySum(accessKey),
		done: make(chan struct{})}
}

func (s *Server) Listen(bind string) error {
	a, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", bind, s.Port))
	if err != nil {
		return err
	}
	s.conn, err = net.ListenUDP("udp", a)
	if err == nil && s.Port == 0 {
		s.Port = uint16(s.conn.LocalAddr().(*net.UDPAddr).Port)
	}
	return err
}

func (s *Server) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		if s.conn != nil {
			_ = s.conn.Close()
		}
	})
}

func (s *Server) Serve() error {
	go s.resendLoop()
	buf := make([]byte, 65536)
	for {
		n, from, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			return err
		}
		s.process(append([]byte(nil), buf[:n]...), from)
		s.reap()
	}
}

// resendLoop resends reliable packets whose ACK is overdue until Close.
func (s *Server) resendLoop() {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-t.C:
			s.mu.Lock()
			for _, c := range s.byID {
				s.pump(c)
			}
			s.mu.Unlock()
		}
	}
}

// queue sends a reliable packet through the client's window.
func (s *Server) queue(c *Client, p *Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.out = append(c.out, &outPkt{p: p})
	s.pump(c)
}

// acked drops the queued packet the client ACKed and lets the next ones out; the caller must not hold mu.
func (s *Server) acked(c *Client, seq uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, o := range c.out {
		if o.p.Seq == seq {
			c.out = append(c.out[:i], c.out[i+1:]...)
			break
		}
	}
	s.pump(c)
}

// pump sends never-sent and overdue packets inside the window; the caller holds mu.
func (s *Server) pump(c *Client) {
	now := time.Now()
	for i, o := range c.out {
		if i >= sendWindow {
			break
		}
		if o.tries > 0 && now.Sub(o.sent) < resendAfter {
			continue
		}
		if o.tries >= maxTries {
			s.Logf(1, "[%s] %v never ACKed seq %d, dropping %d queued packets", s.Name, c.Addr, o.p.Seq, len(c.out))
			c.out = nil
			return
		}
		o.tries++
		o.sent = now
		s.send(o.p, c.Addr)
	}
}

func (s *Server) send(p *Packet, to *net.UDPAddr) {
	b := p.Marshal(s.keySum)
	s.Logf(5, "[%s] -> %v type=%d flags=%02x seq=%d len=%d", s.Name, to, p.Type, p.Flags, p.Seq, len(p.Payload))
	s.Logf(10, "[%s] -> %x", s.Name, b)
	if _, err := s.conn.WriteToUDP(b, to); err != nil {
		s.Logf(5, "[%s] send to %v: %v", s.Name, to, err)
	}
}

func (s *Server) ack(p *Packet, c *Client) *Packet {
	return &Packet{Src: p.Dst, Dst: p.Src, Type: p.Type, Flags: FlagACK | FlagHasSize, Session: p.Session,
		Sig: c.IDsend, Seq: p.Seq, ConnSig: p.ConnSig, Part: p.Part}
}

func (s *Server) reap() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, c := range s.byID {
		if time.Since(c.last) > 60*time.Second {
			delete(s.byID, id)
			delete(s.byAddr, c.Addr.String())
		}
	}
}

func (s *Server) process(data []byte, from *net.UDPAddr) {
	for len(data) > 0 {
		p, err := Parse(data)
		if err != nil {
			s.Logf(1, "[%s] bad packet from %v: %v (%x)", s.Name, from, err, data)
			return
		}
		s.Logf(5, "[%s] <- %v type=%d flags=%02x src=%02x dst=%02x seq=%d part=%d len=%d", s.Name, from, p.Type, p.Flags, p.Src, p.Dst, p.Seq, p.Part, len(p.Payload))
		s.Logf(10, "[%s] <- %x", s.Name, data[:p.Consumed])
		s.handle(p, from)
		data = data[p.Consumed:]
	}
}

func (s *Server) client(sig uint32) *Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byID[sig]
}

func (s *Server) handle(p *Packet, from *net.UDPAddr) {
	var c *Client
	if p.Type == TypeSYN {
		s.mu.Lock()
		// A Wii reuses its UDP source port, so a SYN from an address that already connected (IDsend set by its
		// CONNECT) is a new session: reusing the old one drops the new login as a retransmit of its last message.
		// A SYN from one that has not connected yet is a retransmit of the same handshake and keeps its client.
		if c = s.byAddr[from.String()]; c == nil || c.IDsend != 0 {
			if c != nil {
				delete(s.byID, c.IDrecv)
			}
			s.next++
			c = &Client{IDrecv: s.next, Addr: from, SPID: s.PID, SPort: s.Port, lastSeq: -1}
			s.byID[c.IDrecv], s.byAddr[from.String()] = c, c
			s.Logf(2, "[%s] new client %v id=%08x", s.Name, from, c.IDrecv)
		}
		s.mu.Unlock()
		c.last = time.Now()
		r := s.ack(p, c)
		r.ConnSig = c.IDrecv
		s.send(r, from)
		return
	}
	if p.Type == TypeNATPING {
		return // shortcut: NAT traversal pings ignored, add if clients need NAT punch-through
	}
	if c = s.client(p.Sig); c == nil {
		s.Logf(2, "[%s] unknown client sig %08x from %v", s.Name, p.Sig, from)
		return
	}
	c.last = time.Now()
	switch p.Type {
	case TypeCONNECT:
		if p.Has(FlagACK) {
			return
		}
		if c.IDsend != p.ConnSig { // a new connection numbers its packets afresh
			c.lastSeq, c.frag = -1, nil
		}
		c.IDsend = p.ConnSig
		r := s.ack(p, c)
		if len(p.Payload) > 0 {
			r.Payload = s.Handler.Connect(c, p.Payload)
			r.Compressed = true
		}
		s.send(r, from)
	case TypeDISCONNECT:
		s.send(s.ack(p, c), from)
		s.mu.Lock()
		delete(s.byID, c.IDrecv)
		delete(s.byAddr, from.String())
		s.mu.Unlock()
	case TypePING:
		s.send(s.ack(p, c), from)
	case TypeDATA:
		if p.Has(FlagACK) {
			s.acked(c, p.Seq)
			return
		}
		ahead := 1 // how far past the newest packet this one is; the numbers wrap
		if p.Has(FlagReliable) && c.lastSeq >= 0 {
			ahead = int(int16(p.Seq - uint16(c.lastSeq)))
		}
		if ahead > 1 && len(c.frag) > 0 {
			return // a fragment before this one was lost: without an ACK the client sends this one again after it
		}
		if p.Has(FlagNeedACK) || p.Has(FlagReliable) {
			s.send(s.ack(p, c), from)
		}
		if p.Has(FlagReliable) {
			if ahead <= 0 {
				return // sent again because our ACK was lost
			}
			c.lastSeq = int(p.Seq)
			if len(c.frag)+len(p.Payload) > maxInflateSize {
				s.Logf(1, "[%s] fragment buffer overflow from %v", s.Name, c.Addr)
				c.frag = nil
				return
			}
			c.frag = append(c.frag, p.Payload...)
			if p.Part != 0 {
				return
			}
			p.Payload, c.frag = c.frag, nil
		}
		s.dispatch(c, p)
	}
}

func (s *Server) dispatch(c *Client, p *Packet) {
	r := &R{B: p.Payload}
	r.U32() // size
	b := r.U8()
	if b>>7 == 0 {
		return // a response to one of our calls
	}
	req := &Request{Proto: uint16(b & 0x7F), SrcVPort: p.Src}
	if b&0x7F == 0x7F {
		req.Proto = r.U16()
	}
	req.Call, req.Method = r.U32(), r.U32()
	if r.Err != nil {
		s.Logf(1, "[%s] malformed RMC from %v: %x", s.Name, c.Addr, p.Payload)
		return
	}
	req.Params = r.B
	c.Session = p.Session
	s.Logf(2, "[%s] RMC proto=%d method=%d call=%d params=%x", s.Name, req.Proto, req.Method, req.Call, req.Params)
	res := s.Handler.Handle(c, req)
	if res == nil || res.Skip {
		return
	}
	var w W
	w.U8(byte(req.Proto))
	if req.Proto >= 0x7F {
		w.Reset()
		w.U8(0x7F)
		w.U16(req.Proto)
	}
	if res.Err == 0 {
		w.U8(1)
		w.U32(req.Call)
		w.U32(req.Method | 0x8000)
		w.Write(res.Body)
	} else {
		w.U8(0)
		w.U32(res.Err | 0x80000000)
		w.U32(req.Call)
	}
	body := binary.LittleEndian.AppendUint32(nil, uint32(w.Len()))
	s.sendData(c, p, append(body, w.Bytes()...))
}

func (s *Server) sendData(c *Client, req *Packet, data []byte) {
	part := byte(1)
	multi := len(data) > fragMax
	for len(data) > 0 {
		n := len(data)
		if n <= fragMax {
			part = 0
		} else {
			n = fragMax
		}
		c.SeqOut++
		f := FlagNeedACK | FlagReliable
		if multi {
			f |= FlagHasSize
		}
		s.queue(c, &Packet{Src: req.Dst, Dst: req.Src, Type: TypeDATA, Flags: byte(f), Session: req.Session, Sig: c.IDsend,
			Seq: c.SeqOut, Part: part, Payload: data[:n], Compressed: true})
		data = data[n:]
		part++
	}
}
