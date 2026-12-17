package nas

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"wwfc/sake"
)

// A pool of two ghosts in a temporary folder: 1001 saved raw, 1002 Yaz0-compressed.
func downloadTestSet(t *testing.T) (set *specialGhostSet, raw, compressed []byte) {
	t.Helper()
	dir := t.TempDir()
	raw = testRKG(1, 2, 3, 4)
	compressed = compressRKG(testRKG(2, 3, 4, 5))
	writeGhost(t, dir, "1001.rkg", raw)
	writeGhost(t, dir, "1002.rkg", compressed)
	return &specialGhostSet{dir: dir}, raw, compressed
}

func ghostDownloadRequest(method, host, path string) *http.Request {
	r := httptest.NewRequest(method, "http://"+host+path, nil)
	r.Host = host
	r.RemoteAddr = "203.0.113.60:4000"
	return r
}

func TestSpecialGhostDownloadServesPool(t *testing.T) {
	set, raw, compressed := downloadTestSet(t)
	for _, tc := range []struct {
		id   string
		path string
		want []byte
	}{
		{"1001", "/SakeFileServer/download.asmx?gameid=1687&pid=5&fileid=1001", raw},
		{"1002", "/SakeFileServer/download.aspx?fileid=1002&gameid=1687&pid=5", compressed},
		{"1002", "/sakefileserver/DOWNLOAD.ASMX?fileid=1002", compressed},
	} {
		rec := httptest.NewRecorder()
		r := ghostDownloadRequest(http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", tc.path)
		if !serveSpecialGhostDownload(set, rec, r) {
			t.Errorf("%s: not served", tc.path)
			continue
		}
		body := rec.Body.Bytes()
		if len(body) != 0x200+len(tc.want) || !bytes.Equal(body[0x200:], tc.want) {
			t.Errorf("%s: body is %d bytes, want a 0x200 header and the %d-byte ghost", tc.path, len(body), len(tc.want))
			continue
		}
		if !bytes.Equal(body[:0x200], sake.DownloadedGhostFile(nil)) {
			t.Errorf("%s: header differs from a downloaded ghost file's", tc.path)
		}
		if got := rec.Header().Get(sake.SakeFileResultHeader); got != strconv.Itoa(sake.SakeFileResultSuccess) {
			t.Errorf("%s: %s = %q, want success", tc.path, sake.SakeFileResultHeader, got)
		}
		if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(len(body)) {
			t.Errorf("%s: Content-Length = %q, want %d", tc.path, got, len(body))
		}
	}
}

func TestSpecialGhostDownloadLeavesOthersAlone(t *testing.T) {
	set, _, _ := downloadTestSet(t)
	for _, tc := range []struct {
		name, method, host, path string
	}{
		{"not in the pool", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=1003"},
		{"a real Sake file", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=7"},
		{"no file ID", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx"},
		{"zero file ID", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=0"},
		{"file ID not a number", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=abc"},
		{"another game's host", http.MethodGet, "gokuidsi.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=1001"},
		{"a lookalike host", http.MethodGet, "xmariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=1001"},
		{"the ghost-race download", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/ghostdownload.aspx?fileid=1001"},
		{"the storage server", http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeStorageServer/StorageServer.asmx?fileid=1001"},
		{"an upload", http.MethodPost, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=1001"},
	} {
		rec := httptest.NewRecorder()
		if serveSpecialGhostDownload(set, rec, ghostDownloadRequest(tc.method, tc.host, tc.path)) {
			t.Errorf("%s: served here, want it left for the upstream", tc.name)
		}
		if rec.Body.Len() != 0 || len(rec.Header()) != 0 {
			t.Errorf("%s: wrote a response", tc.name)
		}
	}
	// With no folder there is nothing to serve.
	rec := httptest.NewRecorder()
	empty := &specialGhostSet{dir: t.TempDir() + "/missing"}
	if serveSpecialGhostDownload(empty, rec, ghostDownloadRequest(http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", "/SakeFileServer/download.asmx?fileid=1001")) {
		t.Error("served a ghost from an empty pool")
	}
}

// A routed client's request for a special ghost never reaches the upstream, whose answer is error 98020; a download of
// anything else still does.
func TestRoutedSakeDownloadAnswersSpecialGhostHere(t *testing.T) {
	var upstreamPaths []string
	useUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		upstreamPaths = append(upstreamPaths, r.Host+r.URL.RequestURI())
		_, _ = io.WriteString(w, "upstream file")
	})
	noLocalNAS(t)
	set, raw, _ := downloadTestSet(t)
	old := specialGhosts
	specialGhosts = set
	t.Cleanup(func() { specialGhosts = old })

	const ip = "203.0.113.61"
	login, _ := nasLogin(ip, "RMCJ") // pins the client to the upstream
	if !forwardRoutedGame(httptest.NewRecorder(), login) {
		t.Fatal("login not forwarded")
	}
	upstreamPaths = nil

	get := func(path string) *httptest.ResponseRecorder {
		r := ghostDownloadRequest(http.MethodGet, "mariokartwii.sake.gs.wiimmfi.de", path)
		r.RemoteAddr = ip + ":4001"
		rec := httptest.NewRecorder()
		if !forwardRoutedGame(rec, r) {
			t.Fatalf("%s: not handled", path)
		}
		return rec
	}

	rec := get("/SakeFileServer/download.asmx?fileid=1001&gameid=1687&pid=5")
	if len(upstreamPaths) != 0 {
		t.Errorf("a special ghost went to the upstream: %v", upstreamPaths)
	}
	if body := rec.Body.Bytes(); rec.Code != 200 || len(body) != 0x200+len(raw) || !bytes.Equal(body[0x200:], raw) {
		t.Errorf("special ghost reply = %d, %d bytes", rec.Code, len(body))
	}

	rec = get("/SakeFileServer/download.asmx?fileid=7&gameid=1687&pid=5")
	if len(upstreamPaths) != 1 || upstreamPaths[0] != "mariokartwii.sake.gs.wiimmfi.de/SakeFileServer/download.asmx?fileid=7&gameid=1687&pid=5" {
		t.Errorf("other download went to the upstream as %v, want it forwarded unchanged", upstreamPaths)
	}
	if rec.Body.String() != "upstream file" {
		t.Errorf("other download reply = %q, want the upstream's", rec.Body.String())
	}
}
