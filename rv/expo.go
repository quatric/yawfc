package rv

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Rabbids Channel's Rabbid Figurine Expo. The game talks to it through its own protocol 110 and the Quazal
// PersistentStore (24): it stores a Figurine with PersistentStore InsertCustomItem, asks 110/7 for the new id,
// sends a preview with 110/8, and lists entries with SQL-like filters over an id/groupid/finalrank table.
const (
	ProtoPersistentStore = 24
	ProtoExpo            = 110

	CoreInvalidArgument = 0x0001000A

	// groupid flags the game filters on; the low 24 bits are the competition id.
	expoFeatured    = 0x02000000
	expoCompetition = 0x08000000
	expoRanked      = 0x10000000
	expoVotable     = 0x20000000

	expoContest     = 1      // the one always-open competition
	expoFirstID     = 0x1000 // figurine ids start above competition ids, which share the id space
	expoMaxData     = 256 << 10
	expoMaxPreview  = 0xFFFF // previews travel as qBuffers (u16 length); the game's are 6 KB JPEGs
	expoMaxItems    = 10000
	expoMaxVote     = 10
	expoSecondsLeft = 7 * 24 * 3600
)

const (
	expoTitle = "Free Rabbid"
	expoDesc  = "Dress up your Rabbid however you like and show it off!"
)

type expoItem struct {
	ID      uint32
	Group   uint32 // competition id, plus 0x40000000 for a non-thematic upload
	Tag     string
	Owner   string // account name
	Name    string
	Holder  []byte // the AnyDataHolder the game sent, handed back as-is by GetCustomItem
	Preview []byte
	Created int64
}

type expoState struct {
	Next  uint32
	Items []*expoItem
	Votes map[string]uint32 // "voter|id" -> points
}

type Expo struct {
	mu   sync.Mutex
	path string
	st   expoState
}

// LoadExpo reads the store at path; a missing file is an empty store.
func LoadExpo(path string) (*Expo, error) {
	e := &Expo{path: path, st: expoState{Next: expoFirstID, Votes: map[string]uint32{}}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &e.st); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if e.st.Votes == nil {
		e.st.Votes = map[string]uint32{}
	}
	e.st.Next = max(e.st.Next, expoFirstID)
	e.dedupe()
	return e, nil
}

// dedupe keeps the newest figurine of each player in each competition, for stores written before uploads replaced.
func (e *Expo) dedupe() {
	type key struct {
		owner, tag string
		group      uint32
	}
	last := map[key]*expoItem{}
	for _, it := range e.st.Items {
		last[key{it.Owner, it.Tag, it.Group}] = it
	}
	kept := e.st.Items[:0]
	for _, it := range e.st.Items {
		if last[key{it.Owner, it.Tag, it.Group}] == it {
			kept = append(kept, it)
		}
	}
	e.st.Items = kept
}

// save writes the store atomically; the caller holds mu.
func (e *Expo) save() error {
	if e.path == "" {
		return nil
	}
	data, err := json.Marshal(&e.st)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(e.path), 0o755); err != nil {
		return err
	}
	tmp := e.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, e.path)
}

func (e *Expo) byID(id uint32) *expoItem {
	for _, it := range e.st.Items {
		if it.ID == id {
			return it
		}
	}
	return nil
}

func (e *Expo) score(id uint32) uint32 {
	var s uint32
	suffix := "|" + strconv.FormatUint(uint64(id), 10)
	for k, v := range e.st.Votes {
		if strings.HasSuffix(k, suffix) {
			s += v
		}
	}
	return s
}

// contestPreview is the preview of the best-ranked figurine that has one; the caller holds mu.
func (e *Expo) contestPreview() []byte {
	var best *expoItem
	var bestScore uint32
	for _, it := range e.st.Items {
		if len(it.Preview) == 0 {
			continue
		}
		if sc := e.score(it.ID); best == nil || sc > bestScore {
			best, bestScore = it, sc
		}
	}
	if best == nil {
		return nil
	}
	return best.Preview
}

// expoRow is one line of the virtual table the game's filters run over.
type expoRow struct {
	id, group, finalrank uint32
	tag                  string
}

// rows lists every figurine (ranked by votes) and the competition itself.
func (e *Expo) rows() []expoRow {
	type scored struct {
		it *expoItem
		s  uint32
	}
	var figs []scored
	for _, it := range e.st.Items {
		// The results screen downloads every listed figurine's preview, so one whose preview never arrived stays hidden.
		if len(it.Preview) > 0 {
			figs = append(figs, scored{it, e.score(it.ID)})
		}
	}
	sort.SliceStable(figs, func(i, j int) bool {
		if figs[i].s != figs[j].s {
			return figs[i].s > figs[j].s
		}
		return figs[i].it.ID < figs[j].it.ID
	})
	var rows []expoRow
	// The results screen downloads a competition's preview without checking for one, so a competition is listed only
	// once a figurine has a preview to stand in for it.
	if e.contestPreview() != nil {
		// Its groupid carries no competition id, so "(groupid & 0x00FFFFFF) = N" lists only that competition's figurines.
		rows = append(rows, expoRow{id: expoContest, group: expoCompetition, tag: "Competition"})
	}
	for i, f := range figs {
		g := f.it.Group&0xFFFFFF | expoVotable | expoRanked | expoFeatured
		rows = append(rows, expoRow{id: f.it.ID, group: g, finalrank: uint32(i + 1), tag: f.it.Tag})
	}
	return rows
}

var expoTerm = regexp.MustCompile(`(?i)^\(?\s*groupid\s*&\s*0x([0-9a-f]+)\s*\)?\s*(?:=\s*(\d+))?$`)

// matchFilter evaluates the game's filters: terms "groupid & 0xMASK" or "(groupid & 0xMASK) = N" joined by AND.
func matchFilter(filter string, group uint32) (bool, error) {
	for _, t := range regexp.MustCompile(`(?i)\s+AND\s+`).Split(strings.TrimSpace(filter), -1) {
		m := expoTerm.FindStringSubmatch(strings.TrimSpace(t))
		if m == nil {
			return false, fmt.Errorf("unsupported filter term %q", t)
		}
		mask, _ := strconv.ParseUint(m[1], 16, 32)
		if m[2] == "" {
			if group&uint32(mask) == 0 {
				return false, nil
			}
			continue
		}
		want, _ := strconv.ParseUint(m[2], 10, 32)
		if group&uint32(mask) != uint32(want) {
			return false, nil
		}
	}
	return true, nil
}

func (e *Expo) query(filter, order string, offset, limit uint32) (*W, error) {
	var out []expoRow
	for _, r := range e.rows() {
		okRow, err := matchFilter(filter, r.group)
		if err != nil {
			return nil, err
		}
		if okRow {
			out = append(out, r)
		}
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(order)), "finalrank") {
		sort.SliceStable(out, func(i, j int) bool { return out[i].finalrank < out[j].finalrank })
	} else {
		sort.SliceStable(out, func(i, j int) bool { return out[i].id > out[j].id })
	}
	out = out[min(int(offset), len(out)):]
	out = out[:min(int(limit), len(out))]
	var w W
	w.U32(uint32(len(out)))
	for _, r := range out {
		// Figurine_Ids: the downloader passes the first field to GetCustomItem, the vote screen the third.
		w.U32(r.id)
		w.Str(r.tag)
		w.U32(r.id)
	}
	return &w, nil
}

// figurineName pulls the name out of a Figurine any-data holder: class name, two lengths, then the name string.
func figurineName(holder []byte) string {
	r := &R{B: holder}
	r.Str()
	r.U32()
	r.U32()
	name := r.Str()
	if r.Err != nil || name == "" {
		return "Rabbid"
	}
	return name
}

func (w *W) clipped(s string, n int) {
	if len(s) > n {
		s = s[:n]
	}
	w.Str(s)
}

// Handle answers the Expo calls; nil means the call isn't one of them.
func (e *Expo) Handle(c *Client, r *Request, logf func(int, string, ...any)) *Result {
	if r.Proto != ProtoExpo && r.Proto != ProtoPersistentStore {
		return nil
	}
	owner := ""
	if c != nil && c.Player != nil {
		owner = c.Player.Name
	}
	in := &R{B: r.Params}
	bad := func(what string) *Result {
		logf(1, "expo proto=%d method=%d bad %s params=%x", r.Proto, r.Method, what, r.Params)
		return &Result{Err: CoreInvalidArgument}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case r.Proto == ProtoExpo && r.Method == 1: // competition config (language)
		var w W
		w.U32(expoContest) // thematic upload competition
		w.clipped(expoTitle, 31)
		w.clipped(expoDesc, 255)
		w.U32(expoSecondsLeft) // vote competition: seconds left
		w.U32(expoContest)     // vote competition id
		w.clipped(expoTitle, 31)
		w.clipped(expoDesc, 255)
		w.U32(expoSecondsLeft) // third competition: seconds left
		w.clipped(expoTitle, 31)
		w.clipped(expoDesc, 255)
		w.U32(0)
		logf(1, "expo config -> competition %d", expoContest)
		return ok(&w)
	case r.Proto == ProtoExpo && r.Method == 11: // may this player upload to the thematic competition
		var w W
		w.U8(1)
		return ok(&w)
	case r.Proto == ProtoExpo && r.Method == 10: // per-slot counts shown on Participate; none
		var w W
		w.U32(0)
		return ok(&w)
	case r.Proto == ProtoExpo && (r.Method == 4 || r.Method == 5):
		logf(1, "expo method=%d params=%x -> 0", r.Method, r.Params)
		var w W
		w.U32(0)
		return ok(&w)
	case r.Proto == ProtoExpo && r.Method == 2: // list query: filter, order, offset, limit
		filter, order, offset, limit := in.Str(), in.Str(), in.U32(), in.U32()
		if in.Err != nil {
			return bad("query")
		}
		w, err := e.query(filter, order, offset, limit)
		if err != nil {
			logf(1, "expo query %q: %v", filter, err)
			return &Result{Err: CoreInvalidArgument}
		}
		logf(1, "expo query %q order %q -> %d bytes", filter, order, w.Len())
		return ok(w)
	case r.Proto == ProtoExpo && r.Method == 6: // list query without order: filter, offset, limit
		filter, offset, limit := in.Str(), in.U32(), in.U32()
		if in.Err != nil {
			return bad("query")
		}
		w, err := e.query(filter, "finalrank ASC", offset, limit)
		if err != nil {
			logf(1, "expo query %q: %v", filter, err)
			return &Result{Err: CoreInvalidArgument}
		}
		logf(1, "expo query6 %q -> %d bytes", filter, w.Len())
		return ok(w)
	case r.Proto == ProtoExpo && r.Method == 14: // names and descriptions for ids (list<u32>, language)
		n := in.U32()
		var names, descs W
		count := uint32(0)
		for i := uint32(0); i < n && in.Err == nil && i < 256; i++ {
			id := in.U32()
			name, desc := "Rabbid", ""
			if id == expoContest {
				name, desc = expoTitle, expoDesc
			} else if it := e.byID(id); it != nil {
				name = it.Name
			}
			names.clipped(name, 31)
			descs.clipped(desc, 255)
			count++
		}
		if in.Err != nil {
			return bad("id list")
		}
		var w W
		w.U32(count)
		w.Write(names.Bytes())
		w.U32(count)
		w.Write(descs.Bytes())
		return ok(&w)
	case r.Proto == ProtoPersistentStore && r.Method == 5: // InsertCustomItem(group, tag, any-data holder, replace)
		group, tag := in.U32(), in.Str()
		cls, l1, l2 := in.Str(), in.U32(), in.U32()
		body := in.take(int(l2))
		replace := in.U8() != 0
		if in.Err != nil || cls != "Figurine" || l1 != l2+4 || owner == "" {
			return bad("insert")
		}
		if len(body) > expoMaxData {
			return bad("oversized figurine")
		}
		var holder W
		holder.Str(cls)
		holder.U32(l1)
		holder.U32(l2)
		holder.Write(body)
		// 110/7 finds a player's figurine by (group, tag), so each player keeps one per competition whatever the
		// replace flag says (the game sends false).
		_ = replace
		var it *expoItem
		for _, x := range e.st.Items {
			if x.Owner == owner && x.Group == group && x.Tag == tag {
				it = x
			}
		}
		if it == nil {
			if len(e.st.Items) >= expoMaxItems {
				return bad("store full")
			}
			it = &expoItem{ID: e.st.Next, Group: group, Tag: tag, Owner: owner}
			e.st.Next++
			e.st.Items = append(e.st.Items, it)
		}
		it.Holder, it.Name, it.Preview, it.Created = holder.Bytes(), figurineName(holder.Bytes()), nil, time.Now().Unix()
		if err := e.save(); err != nil {
			logf(1, "expo save: %v", err)
		}
		logf(1, "expo stored figurine %d %q for %s in group %#x", it.ID, it.Name, owner, group)
		return ok(&W{})
	case r.Proto == ProtoExpo && r.Method == 7: // id of the caller's item (group, tag)
		group, tag := in.U32(), in.Str()
		if in.Err != nil {
			return bad("get id")
		}
		var id uint32 = 0x0FFFFFFE // the game's "no id" value
		for _, x := range e.st.Items {
			if x.Owner == owner && x.Group == group && x.Tag == tag {
				id = x.ID
			}
		}
		var w W
		w.U32(id)
		return ok(&w)
	case r.Proto == ProtoExpo && r.Method == 8: // preview upload (id, buffer)
		id, preview := in.U32(), in.QBuf()
		it := e.byID(id)
		if in.Err != nil || it == nil || it.Owner != owner || len(preview) > expoMaxPreview {
			return bad("preview")
		}
		it.Preview = preview
		if err := e.save(); err != nil {
			logf(1, "expo save: %v", err)
		}
		return ok(&W{})
	case r.Proto == ProtoExpo && r.Method == 9: // preview download (id)
		id := in.U32()
		var preview []byte
		if id&0xFFFFFF == expoContest {
			preview = e.contestPreview()
		} else if it := e.byID(id & 0xFFFFFF); it != nil {
			preview = it.Preview
		}
		if in.Err != nil || preview == nil {
			return bad("preview id")
		}
		var w W
		w.QBuf(preview)
		return ok(&w)
	case r.Proto == ProtoPersistentStore && r.Method == 6: // GetCustomItem(id, tag)
		id, _ := in.U32(), in.Str()
		it := e.byID(id & 0xFFFFFF)
		if in.Err != nil || it == nil {
			return bad("item id")
		}
		var w W
		w.Write(it.Holder)
		return ok(&w)
	case r.Proto == ProtoExpo && r.Method == 3: // vote (id, points)
		id, points := in.U32(), in.U32()
		if in.Err != nil || e.byID(id&0xFFFFFF) == nil || owner == "" {
			return bad("vote")
		}
		e.st.Votes[owner+"|"+strconv.FormatUint(uint64(id&0xFFFFFF), 10)] = min(points, expoMaxVote)
		if err := e.save(); err != nil {
			logf(1, "expo save: %v", err)
		}
		logf(1, "expo vote %s -> %d (%d points)", owner, id&0xFFFFFF, points)
		return ok(&W{})
	}
	return nil
}
