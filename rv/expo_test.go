package rv

import (
	"path/filepath"
	"testing"
)

func expoCall(t *testing.T, e *Expo, c *Client, proto uint16, method uint32, params *W) *R {
	t.Helper()
	res := e.Handle(c, &Request{Proto: proto, Method: method, Params: params.Bytes()}, func(int, string, ...any) {})
	if res == nil || res.Err != 0 {
		t.Fatalf("proto %d method %d: %+v", proto, method, res)
	}
	return &R{B: res.Body}
}

func figurineHolder(name string) *W {
	var body W
	body.Str(name)
	body.U32(0)
	body.U32(0) // date
	body.Str("Monupload")
	body.U32(0)
	body.Buf([]byte("figurine"))
	body.Buf(nil)
	var h W
	h.Str("Figurine")
	h.U32(uint32(body.Len() + 4))
	h.Buf(body.Bytes())
	return &h
}

// Upload, list, name, download, vote and reload: the whole Expo round trip.
func TestExpoFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expo.json")
	e, err := LoadExpo(path)
	if err != nil {
		t.Fatal(err)
	}
	alice := &Client{Player: &Player{Name: "alice"}}
	bob := &Client{Player: &Player{Name: "bob"}}

	var hist W
	hist.Str("groupid & 0x08000000")
	hist.Str("id DESC")
	hist.U32(0)
	hist.U32(50)
	if n := expoCall(t, e, alice, 110, 2, &hist).U32(); n != 0 {
		t.Fatalf("empty store lists %d competitions; the game would fetch a preview that isn't there", n)
	}

	cfg := expoCall(t, e, alice, 110, 1, func() *W { var w W; w.U32(1); return &w }())
	if id := cfg.U32(); id != expoContest || cfg.Str() != expoTitle {
		t.Fatalf("config id %d", id)
	}

	upload := func(c *Client, name string) uint32 {
		var ins W
		ins.U32(expoContest)
		ins.Str("Monupload")
		ins.Write(figurineHolder(name).Bytes())
		ins.U8(1)
		expoCall(t, e, c, 24, 5, &ins)
		var q W
		q.U32(expoContest)
		q.Str("Monupload")
		id := expoCall(t, e, c, 110, 7, &q).U32()
		var p W
		p.U32(id)
		p.QBuf([]byte("preview-" + name))
		expoCall(t, e, c, 110, 8, &p)
		return id
	}
	a, b := upload(alice, "Ace"), upload(bob, "Bub")
	if a == b || upload(alice, "Ace2") != a {
		t.Fatalf("ids a=%d b=%d; a re-upload must replace", a, b)
	}
	if len(e.st.Items) != 2 {
		t.Fatalf("%d items after a re-upload, want 2", len(e.st.Items))
	}

	// An upload whose preview never arrives is stored but not listed.
	var orphan W
	orphan.U32(expoContest)
	orphan.Str("Monupload")
	orphan.Write(figurineHolder("NoPic").Bytes())
	orphan.U8(0)
	expoCall(t, e, &Client{Player: &Player{Name: "carol"}}, 24, 5, &orphan)

	var v W
	v.U32(b)
	v.U32(5)
	expoCall(t, e, alice, 110, 3, &v)

	list := func(filter, order string) []uint32 {
		var q W
		q.Str(filter)
		q.Str(order)
		q.U32(0)
		q.U32(50)
		r := expoCall(t, e, alice, 110, 2, &q)
		var ids []uint32
		for n := r.U32(); n > 0; n-- {
			id := r.U32()
			r.Str()
			r.U32()
			ids = append(ids, id)
		}
		if r.Err != nil || len(r.B) != 0 {
			t.Fatalf("list %q: %v, %d trailing bytes", filter, r.Err, len(r.B))
		}
		return ids
	}
	if got := list("groupid & 0x10000000 AND (groupid & 0x00FFFFFF) = 1", "finalrank ASC"); len(got) != 2 || got[0] != b {
		t.Fatalf("ranked list %v, want bob's figurine first", got)
	}
	if got := list("(groupid & 0x00FFFFFF) = 1", "finalrank ASC"); len(got) != 2 || got[0] != b {
		t.Fatalf("competition's figurines %v, want only the two figurines", got)
	}
	if got := list("groupid & 0x08000000", "id DESC"); len(got) != 1 || got[0] != expoContest {
		t.Fatalf("competition list %v", got)
	}

	var n W
	n.U32(1)
	n.U32(a)
	n.U32(1)
	names := expoCall(t, e, bob, 110, 14, &n)
	if cnt, nm := names.U32(), names.Str(); cnt != 1 || nm != "Ace2" {
		t.Fatalf("names reply: count %d name %q", cnt, nm)
	}

	var g W
	g.U32(a)
	g.Str("Monupload")
	item := expoCall(t, e, bob, 24, 6, &g)
	if item.Str() != "Figurine" || figurineName(figurineHolder("Ace2").Bytes()) != "Ace2" {
		t.Fatal("GetCustomItem holder")
	}

	e2, err := LoadExpo(path)
	if err != nil {
		t.Fatal(err)
	}
	var cp W
	cp.U32(expoContest)
	if got := string(expoCall(t, e2, alice, 110, 9, &cp).QBuf()); got != "preview-Bub" {
		t.Fatalf("competition preview %q, want the top figurine's", got)
	}
	var pv W
	pv.U32(b)
	if got := string(expoCall(t, e2, alice, 110, 9, &pv).QBuf()); got != "preview-Bub" {
		t.Fatalf("preview after reload %q", got)
	}
}

func TestMatchFilter(t *testing.T) {
	for _, c := range []struct {
		f    string
		g    uint32
		want bool
	}{
		{"groupid & 0x08000000", 0x08000001, true},
		{"groupid & 0x08000000", 0x10000001, false},
		{"groupid & 0x20000000 AND (groupid & 0x00FFFFFF) = 1", 0x20000001, true},
		{"groupid & 0x20000000 AND (groupid & 0x00FFFFFF) = 2", 0x20000001, false},
	} {
		if got, err := matchFilter(c.f, c.g); err != nil || got != c.want {
			t.Errorf("%q on %#x = %v, %v", c.f, c.g, got, err)
		}
	}
	if _, err := matchFilter("DROP TABLE", 0); err == nil {
		t.Error("unknown filter accepted")
	}
}
