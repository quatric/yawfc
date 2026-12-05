package rv

import (
	"fmt"
	"strings"
	"sync"
)

const (
	ProtoTicketGranting = 10
	ProtoSecure         = 11

	CoreNoError        = 0x00010001
	InvalidUsername    = 0x00030064
	CoreNotImplemented = 0x00010002
)

type Player struct {
	PID      uint32
	Name     string
	RVCID    uint32
	Password string // what the client derives its Kerberos key from
}

type Players struct {
	mu     sync.Mutex
	byName map[string]*Player
	byPID  map[uint32]*Player
	next   uint32
}

func NewPlayers() *Players {
	return &Players{byName: map[string]*Player{}, byPID: map[uint32]*Player{}, next: 1000}
}

// shortcut: players live in memory only, add a store when accounts must survive restarts.
func (p *Players) Get(name string) *Player {
	p.mu.Lock()
	defer p.mu.Unlock()
	if pl := p.byName[name]; pl != nil {
		return pl
	}
	p.next++
	pl := &Player{PID: p.next, Name: name, RVCID: p.next + 0x10000}
	p.byName[name], p.byPID[pl.PID] = pl, pl
	return pl
}

func (p *Players) Has(name string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.byName[name] != nil
}

func (p *Players) ByPID(pid uint32) *Player {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.byPID[pid]
}

// Services implements the auth + secure RMC protocols the game needs; everything else is logged.
type Services struct {
	Players    *Players
	Host       string // address clients should use for the secure server
	SecurePort uint16
	SecurePID  uint32
	Password   string // password the clients derive their Kerberos key from
	// Login, when set, maps a LoginEx (user name + custom data) to the account name and password to use.
	Login func(user string, custom *R) (name, password string, ok bool)
	// Strict makes Login refuse names that have no account (and aren't "guest"), so the game creates one.
	Strict bool
	Logf   func(int, string, ...any)
}

func (s *Services) secureURL() string {
	return fmt.Sprintf("prudps:/address=%s;port=%d;stream=3;sid=1;PID=%d;CID=1;type=2", s.Host, s.SecurePort, s.SecurePID)
}

func ok(w *W) *Result { return &Result{Body: w.Bytes()} }

func (s *Services) Handle(c *Client, r *Request) *Result {
	switch {
	case r.Proto == ProtoTicketGranting && (r.Method == 1 || r.Method == 2):
		in := &R{B: r.Params}
		user := in.Str()
		if in.Err != nil {
			return &Result{Err: InvalidUsername}
		}
		name, password := user, s.Password
		if s.Login != nil && r.Method == 2 {
			n, p, ok := s.Login(user, in)
			if !ok {
				s.Logf(1, "login rejected user=%q custom=%x", user, in.B)
				return &Result{Err: InvalidUsername}
			}
			name, password = n, p
		}
		// Rabbids Channel logs in as "<DWC user id>;<n>" and, like Travel in Time, derives its Kerberos key from the id.
		if id, _, found := strings.Cut(user, ";"); found && isDigits(id) {
			password = id
		} else if s.Strict && s.Login == nil {
			if !strings.EqualFold(user, "guest") && !s.Players.Has(name) {
				s.Logf(1, "login unknown user=%q, asking the game to create an account", user)
				return &Result{Err: InvalidUsername}
			}
		}
		pl := s.Players.Get(name)
		if pl.Password == "" || !s.Strict || password != s.Password {
			pl.Password = password
		}
		c.Player = pl
		s.Logf(1, "login user=%q account=%q pid=%d", user, name, pl.PID)
		var w W
		w.U32(CoreNoError)
		w.U32(pl.PID)
		w.Buf(KerberosTicket(pl.PID, s.SecurePID, password))
		w.Str(s.secureURL())
		w.Buf(nil)
		w.Str("")
		w.Str("")
		return ok(&w)
	case r.Proto == ProtoTicketGranting && r.Method == 3:
		in := &R{B: r.Params}
		src, dst := in.U32(), in.U32()
		password := s.Password
		if pl := s.Players.ByPID(src); pl != nil && pl.Password != "" {
			password = pl.Password
		}
		var w W
		w.U32(CoreNoError)
		w.Buf(KerberosTicket(src, dst, password))
		return ok(&w)
	case r.Proto == ProtoSecure && (r.Method == 1 || r.Method == 4):
		in := &R{B: r.Params}
		n := in.U32()
		var urls []string
		for i := uint32(0); i < n && in.Err == nil && i < 64; i++ {
			urls = append(urls, in.Str())
		}
		if len(urls) == 0 || c.Player == nil {
			return &Result{Err: CoreNotImplemented}
		}
		var w W
		w.U32(CoreNoError)
		w.U32(c.Player.RVCID)
		w.Str(publicURL(urls[len(urls)-1], c.Addr.IP.String()))
		return ok(&w)
	}
	// Proto 21 method 18 (find gatherings by description): the game dereferences the first list entry without a check,
	// so it needs one gathering named after the search.
	if r.Proto == 21 && r.Method == 18 {
		in := &R{B: r.Params}
		desc := in.Str()
		s.Logf(1, "matchmaking find %q -> one gathering", desc)
		return ok(gatheringList(desc, c.Player))
	}
	// Matchmaking Participate (11), SetState (30) and ReportStats (31) register no output with the game, so an
	// empty success is all it looks at.
	if r.Proto == 21 && (r.Method == 11 || r.Method == 30 || r.Method == 31) {
		s.Logf(1, "matchmaking proto=21 method=%d params=%x -> empty success", r.Method, r.Params)
		return ok(&W{})
	}
	// MatchMakingExt (50) method 1 is EndParticipation(gid, message), which returns a bool; the game retries the
	// whole score upload until it gets one.
	if r.Proto == 50 && r.Method == 1 {
		s.Logf(1, "matchmaking ext EndParticipation params=%x -> true", r.Params)
		w := &W{}
		w.U8(1)
		return ok(w)
	}
	// Proto 110 method 2 is the figurine list query (filter, order, offset, limit). The game reads the reply as a
	// qList<Figurine_Ids> and loops over it without indexing, so an empty list is safe until there are figurines.
	if r.Proto == 110 && r.Method == 2 {
		s.Logf(1, "figurine query params=%x -> empty list", r.Params)
		w := &W{}
		w.U32(0)
		return ok(w)
	}
	// Proto 110 method 14 downloads details for the ids the figurine query returned and fills two lists (the first
	// of strings); with no ids asked for, both come back empty.
	if r.Proto == 110 && r.Method == 14 {
		s.Logf(1, "figurine download params=%x -> two empty lists", r.Params)
		w := &W{}
		w.U32(0)
		w.U32(0)
		return ok(w)
	}
	// Matchmaking UnregisterGathering (2) returns a bool; the game sends it when leaving the score gathering to open
	// Rabbid Expo and waits on it.
	if r.Proto == 21 && r.Method == 2 {
		s.Logf(1, "matchmaking UnregisterGathering params=%x -> true", r.Params)
		w := &W{}
		w.U8(1)
		return ok(w)
	}
	// Protocols 110 and 111 are called right after login; a bare success is enough for the game to go on.
	s.Logf(1, "stub rmc proto=%d method=%d params=%x", r.Proto, r.Method, r.Params)
	if r.Proto == 110 || r.Proto == 111 {
		var w W
		w.U32(CoreNoError)
		return ok(&w)
	}
	// Anything else: a clean error, since a made-up success makes the game parse garbage and crash.
	return &Result{Err: CoreNotImplemented}
}

// publicURL rewrites a station URL to the client's observed address and type=3.
func publicURL(u, ip string) string {
	scheme, rest, ok := strings.Cut(u, ":/")
	if !ok {
		return u
	}
	var kv []string
	seen := map[string]bool{}
	for _, p := range strings.Split(rest, ";") {
		k, _, _ := strings.Cut(p, "=")
		switch k {
		case "address":
			p = "address=" + ip
		case "type":
			p = "type=3"
		}
		seen[k] = true
		kv = append(kv, p)
	}
	if !seen["address"] {
		kv = append([]string{"address=" + ip}, kv...)
	}
	return scheme + ":/" + strings.Join(kv, ";")
}

// Connect handles the secure CONNECT payload: kerberos ticket + RC4(sessionKey){pid, connID, responseCode}.
func (s *Services) Connect(c *Client, payload []byte) []byte {
	r := &R{B: payload}
	r.Buf() // ticket: shortcut, not validated
	enc := r.Buf()
	if r.Err != nil || len(enc) < 16 {
		s.Logf(1, "bad connect payload %x", payload)
		return nil
	}
	in := &R{B: RC4(SessionKey, enc[:len(enc)-16])}
	pid, _, code := in.U32(), in.U32(), in.U32()
	if in.Err != nil {
		return nil
	}
	pl := s.Players.ByPID(pid)
	if pl == nil {
		s.Logf(1, "connect from unknown pid %d", pid)
		return nil
	}
	c.Player = pl
	var w W
	w.U32(4)
	w.U32(code + 1)
	return w.Bytes()
}

func isDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return s != ""
}

// gatheringList is a list holding one Quazal Gathering (wrapped as an any-object holder) with the given description.
func gatheringList(desc string, pl *Player) *W {
	var obj W
	obj.U32(1) // idMyself
	owner := uint32(1)
	if pl != nil {
		owner = pl.PID
	}
	obj.U32(owner) // pidOwner
	obj.U32(owner) // pidHost
	obj.U16(0)     // minParticipants
	obj.U16(1000)  // maxParticipants
	obj.U32(0)     // participationPolicy
	obj.U32(0)     // policyArgument
	obj.U32(0)     // flags
	obj.U32(0)     // state
	obj.Str(desc)
	var w W
	w.U32(1)
	w.Str("Gathering")
	w.U32(uint32(obj.Len() + 4))
	w.Buf(obj.Bytes())
	return &w
}
