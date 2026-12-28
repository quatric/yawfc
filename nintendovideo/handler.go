// Package nintendovideo is the Nintendo Video SpotPass server: it serves archived episodes to patched 3DS clients.
//
// It answers, whatever the Host header:
//
//	.../policylist...  or /p01/...     generated policylist XML
//	.../CHECK                          app connectivity check
//	.../{PREFIX}{N}  (e.g. ESE_MD1)    BOSS container for that task (Range supported)
//	POST anything, /                   200 OK (reports, log uploads, auto-connect)
package nintendovideo

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"wwfc/common"
	"wwfc/logging"
)

const defaultPublicURL = "https://video.mariocube.com"

// HostRe matches the hosts the Nintendo Video app and the system's BOSS service ask for.
var HostRe = regexp.MustCompile(`^(video\.mariocube\.com` +
	`|pub(us|eu)-p\.est\.c\.app\.(nintendowifi\.net|pretendo\.cc)` +
	`|(nppl|npul|npdl)\.c\.app\.nintendowifi\.net` +
	`|npdl\.cdn\.nintendowifi\.net` +
	`|npvk\.app\.(nintendo\.net|pretendo\.cc))(:\d+)?$`)

var (
	taskRe = regexp.MustCompile(`/([A-Z]{3}_MD[1-9])$`)

	library   atomic.Pointer[Library]
	publicURL = defaultPublicURL
)

// Start opens the library named by <nintendoVideo> in the config and starts the weekly rotation. It does nothing when
// no data directory is configured.
func Start(config common.Config) {
	cfg := config.NintendoVideo
	if cfg.DataDir == "" {
		return
	}
	lib, err := NewLibrary(cfg.DataDir, cfg.BossKeyFile)
	if err != nil {
		logging.Error("NV", "Not serving Nintendo Video:", err)
		return
	}
	if cfg.PublicURL != "" {
		publicURL = strings.TrimRight(cfg.PublicURL, "/")
	}
	library.Store(lib)
	go func() {
		for {
			if _, err := lib.Tick(); err != nil {
				logging.Error("NV", "Rotation failed:", err)
			}
			time.Sleep(10 * time.Minute)
		}
	}()
	logging.Notice("NV", "Serving Nintendo Video from", cfg.DataDir)
}

// Enabled reports whether a library is configured.
func Enabled() bool { return library.Load() != nil }

// MatchesPath reports whether the request is one only Nintendo Video makes, whatever its Host: a console that reaches
// this server by its address (or by a name nobody listed) still gets its policylist and episodes.
func MatchesPath(r *http.Request) bool {
	path := r.URL.Path
	return strings.Contains(path, "policylist") || strings.HasPrefix(path, "/p01/") || strings.HasPrefix(path, "/nppl/") ||
		(r.Method != http.MethodPost && taskRe.MatchString(strings.TrimRight(path, "/")))
}

func policylist() []byte {
	type group struct {
		titleID uint64
		tasks   []string
	}
	var groups []*group
	for _, region := range regionPrefixes {
		var g *group
		for _, x := range groups {
			if x.titleID == region.titleID {
				g = x
			}
		}
		if g == nil {
			g = &group{titleID: region.titleID}
			groups = append(groups, g)
		}
		for s := 1; s <= slotsPerRegion; s++ {
			g.tasks = append(g.tasks, fmt.Sprintf("%s%d", region.prefix, s))
		}
	}

	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<policylist version=\"1\">\n")
	for _, g := range groups {
		fmt.Fprintf(&b, "    <title id=\"%016X\">\n", g.titleID)
		for i, task := range g.tasks {
			fmt.Fprintf(&b, "        <task id=\"%s\">\n", task)
			fmt.Fprintf(&b, "            <url>%s/1/1/1/%s</url>\n", publicURL, task)
			b.WriteString("            <interval>1</interval>\n")
			b.WriteString("            <retry_interval>10</retry_interval>\n")
			fmt.Fprintf(&b, "            <priority>%d</priority>\n", i%slotsPerRegion+1)
			b.WriteString("            <opt_out>false</opt_out>\n")
			b.WriteString("        </task>\n")
		}
		b.WriteString("    </title>\n")
	}
	b.WriteString("</policylist>\n")
	return []byte(b.String())
}

func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" && common.IsInternalIP(r.RemoteAddr) {
		if first := strings.TrimSpace(strings.Split(fwd, ",")[0]); first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func reply(w http.ResponseWriter, r *http.Request, code int, body []byte, ctype string) {
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("Content-Length", fmt.Sprint(len(body)))
	h.Set("X-Organization", "Nintendo")
	h.Set("Connection", "close")
	w.WriteHeader(code)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func replyText(w http.ResponseWriter, r *http.Request, code int, body string) {
	reply(w, r, code, []byte(body), "text/plain; charset=utf-8")
}

// Handler serves the Nintendo Video requests. It is registered for the SpotPass hosts the app talks to.
func Handler(w http.ResponseWriter, r *http.Request) {
	lib := library.Load()
	module := "NV:" + clientIP(r)
	logging.Info(module, r.Method, r.URL.RequestURI(), "host="+r.Host, "ua="+fmt.Sprintf("%q", r.UserAgent()),
		"range="+orDash(r.Header.Get("Range")))

	switch r.Method {
	case http.MethodPost:
		_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		replyText(w, r, http.StatusOK, "OK")
		return
	case http.MethodGet, http.MethodHead:
	default:
		replyText(w, r, http.StatusNotImplemented, "Not Implemented")
		return
	}

	path := strings.TrimRight(r.URL.Path, "/")
	if path == "" {
		path = "/"
	}
	switch {
	case strings.HasSuffix(path, "_CONFIG"):
		// The European app's ESP_CNF/EU_CONFIG sits under /p01/ but is not a policylist, and there is no copy to serve.
		replyText(w, r, http.StatusNotFound, "Not Found")
	case strings.Contains(path, "policylist") || strings.HasPrefix(path, "/p01/") || strings.HasPrefix(path, "/nppl/"):
		reply(w, r, http.StatusOK, policylist(), "application/xml; charset=utf-8")
	case strings.HasSuffix(path, "/CHECK"):
		// Nintendo Video CHECK: 404 = region OK, 403 = region mismatch (3dbrew)
		replyText(w, r, http.StatusNotFound, "Not Found")
	case path == "/" || strings.HasPrefix(path, "/AC"):
		replyText(w, r, http.StatusOK, "OK")
	default:
		if m := taskRe.FindStringSubmatch(path); m != nil {
			sendTask(w, r, lib, m[1], module)
			return
		}
		logging.Warn(module, "unhandled", r.Method, r.URL.RequestURI(), "(Host: "+r.Host+")")
		replyText(w, r, http.StatusNotFound, "Not Found")
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func sendTask(w http.ResponseWriter, r *http.Request, lib *Library, task, module string) {
	if lib == nil || !isTask(task) {
		replyText(w, r, http.StatusNotFound, "Unknown task")
		return
	}
	path, err := lib.ContainerFor(task)
	if err != nil {
		logging.Error(module, "Building", task, "failed:", err)
		replyText(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	if path == "" {
		logging.Warn(module, "no content for", task)
		replyText(w, r, http.StatusNotFound, "No content")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		logging.Error(module, "Opening", path, "failed:", err)
		replyText(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		replyText(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Connection", "close")
	cw := &countingWriter{ResponseWriter: w}
	http.ServeContent(cw, r, "", info.ModTime(), f) // handles Range, HEAD and Last-Modified
	if r.Method != http.MethodHead {
		state := "done"
		if cw.err != nil {
			state = "ABORTED"
		}
		logging.Info(module, state, task, info.Name()+":", "sent", cw.n, "bytes of", info.Size())
	}
}

func isTask(task string) bool {
	for _, t := range allTasks() {
		if t == task {
			return true
		}
	}
	return false
}

type countingWriter struct {
	http.ResponseWriter
	n   int64
	err error
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.ResponseWriter.Write(p)
	c.n += int64(n)
	if err != nil {
		c.err = err
	}
	return n, err
}
