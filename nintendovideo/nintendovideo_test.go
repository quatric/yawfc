package nintendovideo

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testKey = bytes.Repeat([]byte{0x11}, 16)

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func goldenPayload(title, description string) payload {
	video := append(func() []byte {
		b := make([]byte, 0, 771)
		for range 3 {
			for i := 0; i < 256; i++ {
				b = append(b, byte(i))
			}
		}
		return b
	}(), "xyz"...)
	return payload{
		videoID:     "MDESE120110722",
		title:       title,
		description: description,
		release:     time.Date(2026, 12, 17, 17, 29, 3, 0, time.UTC),
		expiration:  time.Date(2026, 12, 24, 17, 29, 3, 0, time.UTC),
		video:       video,
		thumbnail:   []byte("thumb!"),
		banners:     []banner{newBanner("IDESE120110722", []byte("bannerimg12"))},
	}
}

// The expected hashes come from the Python server (nvsp.py, boss.py, server.py) given the same inputs.
func TestPayloadMatchesPython(t *testing.T) {
	for _, tc := range []struct{ name, title, desc, want string }{
		{"ascii", "Sunday Jog", "Sunday Jog\nOriginally released 2011-07-22.",
			"26669137a31217078ac1054c758113c5698bd33e1204457cccd12494f7efba6b"},
		{"japanese", "ふらふら街歩き京都　道", "ふらふら街歩き京都　道\nOriginally released 2011-07-23.",
			"9634c6fcca6e4e1fc7968f03d950fcec1db9ce2e54fabdf7705a2f7520886dc4"},
		{"long", strings.Repeat("T", 200), strings.Repeat("D", 500),
			"b0cbb7c022fc19c9d994d172797747e561fdda73fd3f7ea33c6f6b4c0a070874"},
	} {
		if got := sum(buildPayload(goldenPayload(tc.title, tc.desc))); got != tc.want {
			t.Errorf("%s: payload sha256 = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestBossMatchesPython(t *testing.T) {
	pl := buildPayload(goldenPayload("Sunday Jog", "d"))
	iv := make([]byte, 12)
	for i := range iv {
		iv[i] = byte(i + 1)
	}
	c, err := bossEncryptIV(testKey, iv, pl, 0x000400000004AA00, 1, 2026121700, 1797528543, datatypeNV)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sum(c), "8b63aeafe1deed83ffa1d9081e74e7a9d5179dab52798037e90127c5f411cf51"; got != want {
		t.Errorf("container sha256 = %s, want %s", got, want)
	}
	back, err := bossPayload(testKey, c)
	if err != nil || !bytes.Equal(back, pl) {
		t.Errorf("payload did not survive the round trip: %v", err)
	}
}

func TestPayloadRoundTrip(t *testing.T) {
	in := goldenPayload("ふらふら街歩き京都　道", "line one\nline two")
	out, err := parsePayload(buildPayload(in))
	if err != nil {
		t.Fatal(err)
	}
	if out.title != in.title || out.description != in.description || out.videoID != in.videoID ||
		!out.release.Equal(in.release) || !out.expiration.Equal(in.expiration) ||
		!bytes.Equal(out.video, in.video) || !bytes.Equal(out.thumbnail, in.thumbnail) ||
		len(out.banners) != 1 || out.banners[0].id != "IDESE120110722" || !bytes.Equal(out.banners[0].image, []byte("bannerimg12")) {
		t.Errorf("round trip changed the payload: %+v", out)
	}
	if _, err := parsePayload([]byte("short")); err == nil {
		t.Error("garbage parsed")
	}
}

func TestPolicylistMatchesPython(t *testing.T) {
	publicURL = defaultPublicURL
	if got, want := sum(policylist()), "798d42c8b9752656de78aead3c0c849287583cf94afb0b095d906e3d0940f764"; got != want {
		t.Errorf("policylist sha256 = %s, want %s", got, want)
	}
}

func TestHostRe(t *testing.T) {
	for _, h := range []string{"video.mariocube.com", "video.mariocube.com:443", "pubus-p.est.c.app.nintendowifi.net",
		"pubus-p.est.c.app.pretendo.cc", "nppl.c.app.nintendowifi.net", "npul.c.app.nintendowifi.net",
		"npdl.c.app.nintendowifi.net", "npdl.cdn.nintendowifi.net", "npvk.app.nintendo.net", "npvk.app.pretendo.cc"} {
		if !HostRe.MatchString(h) {
			t.Errorf("%s not routed to Nintendo Video", h)
		}
	}
	for _, h := range []string{"pubeu-p.est.c.app.nintendowifi.net", "pubeu-p.est.c.app.pretendo.cc"} {
		if !HostRe.MatchString(h) {
			t.Errorf("%s not routed to Nintendo Video", h)
		}
	}
	for _, h := range []string{"nas.nintendowifi.net", "pubsa-p.est.c.app.pretendo.cc", "mariocube.com", "evil-video.mariocube.com", "npvk.app.nintendo.net.evil.com"} {
		if HostRe.MatchString(h) {
			t.Errorf("%s wrongly routed to Nintendo Video", h)
		}
	}
}

func TestMatchesPath(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		want         bool
	}{
		{"GET", "/p01/nppl/x/policylist.xml", true},
		{"GET", "/policylist", true},
		{"GET", "/1/1/1/ESE_MD1", true},
		{"HEAD", "/1/1/1/ESJ_MD4/", true},
		{"POST", "/1/1/1/ESE_MD1", false},
		{"GET", "/ac", false},
		{"GET", "/SakeStorageServer/StorageServer.asmx", false},
		{"GET", "/", false},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if got := MatchesPath(r); got != tc.want {
			t.Errorf("MatchesPath(%s %s) = %v, want %v", tc.method, tc.path, got, tc.want)
		}
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// testLibrary makes a data directory with two ESE_MD1 episodes (and one re-upload of the first) and returns it with a clock.
func testLibrary(t *testing.T) (*Library, *time.Time) {
	t.Helper()
	root := t.TempDir()
	slot := filepath.Join(root, "content", "ESE_MD", "slot1")
	writeFile(t, filepath.Join(slot, "ESE_MD1.2011-07-22.49.1.moflex"), []byte("first video"))
	writeFile(t, filepath.Join(slot, "ESE_MD1.2011-07-29.49.1.moflex"), []byte("second video!"))
	writeFile(t, filepath.Join(slot, "ESE_MD1.2011-08-05.50.1.moflex"), []byte("first video")) // same title and size as the first
	writeFile(t, filepath.Join(slot, "notes.txt"), []byte("ignored"))
	writeFile(t, filepath.Join(root, "content", "ESE_MD", "titles.txt"),
		[]byte("ESE_MD1.2011-07-22.49.1.boss: Sunday Jog\nESE_MD1.2011-07-29.49.1.boss: Dinosaur Office\nESE_MD1.2011-08-05.50.1.boss: Sunday Jog\n"))
	writeFile(t, filepath.Join(root, "assets", "thumbnail.jpg"), []byte("thumb"))
	writeFile(t, filepath.Join(root, "assets", "banner.jpg"), []byte("banner"))
	writeFile(t, filepath.Join(root, "assets", "banners", "ESE_MD1.2011-07-29.49.1.jpg"), []byte("own banner"))

	lib := &Library{root: root, key: testKey}
	now := time.Date(2026, 12, 17, 17, 29, 3, 0, time.UTC)
	lib.now = func() time.Time { return now }
	return lib, &now
}

func TestLibraryRotation(t *testing.T) {
	lib, now := testLibrary(t)

	eps := lib.episodes("ESE_MD1")
	if len(eps) != 2 || eps[0].date != "2011-07-22" || eps[1].title != "Dinosaur Office" {
		t.Fatalf("episodes = %+v, want the two distinct ones, oldest first", eps)
	}

	if changed, err := lib.Tick(); err != nil || !changed {
		t.Fatalf("first tick: changed=%v err=%v", changed, err)
	}
	st := lib.loadState()
	if st["ESE_MD1"].File != "ESE_MD1.2011-07-22.49.1.moflex" || st["ESE_MD1"].Since != now.Unix() {
		t.Errorf("after the first tick: %+v", st["ESE_MD1"])
	}
	if _, ok := st["ESE_MD2"]; ok {
		t.Error("a task with no content got an entry")
	}

	*now = now.Add(6 * 24 * time.Hour)
	if changed, _ := lib.Tick(); changed {
		t.Error("rotated before a week")
	}
	*now = now.Add(24 * time.Hour)
	if changed, _ := lib.Tick(); !changed {
		t.Error("did not rotate after a week")
	}
	if got := lib.loadState()["ESE_MD1"].File; got != "ESE_MD1.2011-07-29.49.1.moflex" {
		t.Errorf("rotated to %s", got)
	}
	*now = now.Add(7 * 24 * time.Hour)
	_, _ = lib.Tick()
	if got := lib.loadState()["ESE_MD1"].File; got != "ESE_MD1.2011-07-22.49.1.moflex" {
		t.Errorf("did not wrap to the oldest, got %s", got)
	}
}

func TestContainerForAndVerify(t *testing.T) {
	lib, now := testLibrary(t)
	if p, err := lib.ContainerFor("ESE_MD1"); err != nil || p != "" {
		t.Fatalf("container before any rotation = %q, %v", p, err)
	}
	if _, err := lib.Tick(); err != nil {
		t.Fatal(err)
	}
	path, err := lib.ContainerFor("ESE_MD1")
	if err != nil || path == "" {
		t.Fatalf("ContainerFor: %q, %v", path, err)
	}
	if !strings.HasSuffix(path, "ESE_MD1.1797528543.boss") {
		t.Errorf("cache path = %s", path)
	}
	again, _ := lib.ContainerFor("ESE_MD1")
	if again != path {
		t.Error("second call built another container")
	}
	data, _ := os.ReadFile(path)
	inner, err := bossPayload(testKey, data)
	if err != nil {
		t.Fatal(err)
	}
	p, err := parsePayload(inner)
	if err != nil {
		t.Fatal(err)
	}
	if p.title != "Sunday Jog" || p.videoID != "MDESE120110722" || string(p.video) != "first video" ||
		string(p.thumbnail) != "thumb" || string(p.banners[0].image) != "banner" ||
		!p.expiration.Equal(p.release.Add(7*24*time.Hour)) {
		t.Errorf("served payload wrong: %+v", p)
	}
	if _, err := lib.Verify("ESE_MD1"); err != nil {
		t.Errorf("verify: %v", err)
	}

	// The 2011-07-29 episode has its own banner image. A container is named for the moment its episode went live.
	*now = now.Add(time.Minute)
	if err := lib.Set("ESE_MD1", "ESE_MD1.2011-07-29.49.1.moflex"); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(lib.cacheDir(), "*")); len(left) != 0 {
		t.Errorf("stale cache not pruned: %v", left)
	}
	path, _ = lib.ContainerFor("ESE_MD1")
	data, _ = os.ReadFile(path)
	inner, _ = bossPayload(testKey, data)
	p, _ = parsePayload(inner)
	if string(p.banners[0].image) != "own banner" || p.title != "Dinosaur Office" {
		t.Errorf("pinned episode payload wrong: title %q banner %q", p.title, p.banners[0].image)
	}
	if err := lib.Set("ESE_MD1", "nope.moflex"); err == nil {
		t.Error("pinned an episode that does not exist")
	}
}

func TestHandler(t *testing.T) {
	lib, _ := testLibrary(t)
	if _, err := lib.Tick(); err != nil {
		t.Fatal(err)
	}
	library.Store(lib)
	defer library.Store(nil)

	get := func(method, path string, hdr map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.RemoteAddr = "203.0.113.5:1234"
		for k, v := range hdr {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		Handler(w, r)
		return w
	}

	if w := get("GET", "/p01/nppl/x/policylist.xml", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "<policylist") {
		t.Errorf("policylist: %d %q", w.Code, w.Body.String())
	}
	if w := get("GET", "/p01/nsavlru9ZBRLJNiPwcm/ESP_CNF/EU_CONFIG?tm=4", nil); w.Code != 404 {
		t.Errorf("EU_CONFIG = %d, want 404", w.Code)
	}
	if w := get("GET", "/1/1/1/CHECK", nil); w.Code != 404 {
		t.Errorf("CHECK = %d, want 404", w.Code)
	}
	if w := get("GET", "/", nil); w.Code != 200 {
		t.Errorf("/ = %d", w.Code)
	}
	if w := get("POST", "/reports", nil); w.Code != 200 {
		t.Errorf("POST = %d", w.Code)
	}
	if w := get("GET", "/something/else", nil); w.Code != 404 {
		t.Errorf("unhandled = %d, want 404", w.Code)
	}
	if w := get("GET", "/1/1/1/ESE_MD2", nil); w.Code != 404 {
		t.Errorf("task without content = %d, want 404", w.Code)
	}
	if w := get("PUT", "/x", nil); w.Code != http.StatusNotImplemented {
		t.Errorf("PUT = %d", w.Code)
	}

	full := get("GET", "/1/1/1/ESE_MD1", nil)
	if full.Code != 200 || full.Header().Get("Content-Type") != "application/octet-stream" ||
		full.Header().Get("Accept-Ranges") != "bytes" || !bytes.HasPrefix(full.Body.Bytes(), []byte("boss")) {
		t.Fatalf("task download: %d %v len %d", full.Code, full.Header(), full.Body.Len())
	}
	part := get("GET", "/1/1/1/ESE_MD1", map[string]string{"Range": "bytes=4-11"})
	body, _ := io.ReadAll(part.Body)
	if part.Code != 206 || !bytes.Equal(body, full.Body.Bytes()[4:12]) || !strings.HasPrefix(part.Header().Get("Content-Range"), "bytes 4-11/") {
		t.Errorf("range: %d %q %v", part.Code, body, part.Header())
	}
	if head := get("HEAD", "/1/1/1/ESE_MD1", nil); head.Code != 200 || head.Body.Len() != 0 {
		t.Errorf("HEAD: %d with %d body bytes", head.Code, head.Body.Len())
	}
}
