package nas

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"wwfc/common"
	"wwfc/logging"
	"wwfc/sake"

	"github.com/logrusorgru/aurora/v3"
)

// DLS1 (Nintendo's download server), after dwc_network_server_emulator's dls1_server.py:
// files for a game live in dlc/<gamecd>/, optionally described by dlc/<gamecd>/_list.txt with one
// tab-separated line per file: name, (unused), attr1, attr2, attr3, size. Games without a local
// folder are passed to Billy's (InternalLoss) DLS1. Wii games send gamecd as "RVL-XXXX" (Brawl, WarioWare D.I.Y.).

// dlsProxy forwards DLS1 requests to host, presenting vhost as the Host header.
func dlsProxy(host, vhost string) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(&url.URL{Scheme: "http", Host: host})
			r.Out.Host = vhost
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logging.Error(getModuleName(r), "DLS1 upstream error:", err)
			replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
		},
	}
}

// Billy's DLS1 only answers on the dls1.wiimmfi.de vhost: a DS/Wii sends Host: dls1.nintendowifi.net, which 404s there.
var dlsUpstream = dlsProxy("services.billy.wales", "dls1.wiimmfi.de")

// DIY-Fi (diy-fi.net) serves WarioWare D.I.Y. Showcase, which Billy's server only mirrors.
// Normally a <gameRoutes> entry for WA4 sends the login and the download to DIY-Fi (64.177.115.52), whose DLS1 only takes
// its own tokens. This old address takes any token, for a client with no route pin (none configured, or a restart).
var diyFiDLS = dlsProxy("3.22.166.69", "dls1.nintendowifi.net")

var diyFiGameCodes = map[string]bool{"RVL-WA4E": true, "RVL-WA4J": true, "RVL-WA4P": true}

func handleDownloadEndpoint(w http.ResponseWriter, r *http.Request) {
	moduleName := getModuleName(r)

	raw, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		replyHTTPError(w, 400, "400 Bad Request")
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	fields, err := parseAuthRequest(r)
	if err != nil {
		replyHTTPError(w, 400, "400 Bad Request")
		return
	}
	gamecd := string(fields["gamecd"])
	code := strings.TrimPrefix(gamecd, "RVL-")
	if len(code) != 4 || !common.IsUppercaseAlphanumeric(code) {
		logging.Error(moduleName, "Missing or invalid DLS1 gamecd:", aurora.Cyan(gamecd))
		replyHTTPError(w, 400, "400 Bad Request")
		return
	}

	if diyFiGameCodes[gamecd] {
		logging.Info(moduleName, "Passing DLS1 request for", aurora.Cyan(gamecd), "to DIY-Fi")
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		diyFiDLS.ServeHTTP(w, r)
		return
	}

	dir := filepath.Join(dlcDir, gamecd)
	if _, err := os.Stat(dir); err != nil {
		logging.Info(moduleName, "No local DLC for", aurora.Cyan(gamecd), "- passing DLS1 request to Billy's server")
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		dlsUpstream.ServeHTTP(w, r)
		return
	}

	attr := func(k string) *string {
		if v, ok := fields[k]; ok {
			s := string(v)
			return &s
		}
		return nil
	}
	num, offset := intField(fields, "num"), intField(fields, "offset")
	action := strings.ToLower(string(fields["action"]))
	logging.Info(moduleName, "DLS1", aurora.Cyan(action), "for", aurora.Cyan(gamecd))

	w.Header().Set("Server", "Nintendo Wii (http)")
	w.Header().Set("X-DLS-Host", "http://127.0.0.1/")
	var reply []byte
	switch action {
	case "count":
		reply = []byte(dlsCount(dir, attr("attr1"), attr("attr2"), attr("attr3")))
		w.Header().Set("Content-Type", "text/plain")
	case "list":
		reply = []byte(dlsList(dir, attr("attr1"), attr("attr2"), attr("attr3"), num, offset))
		w.Header().Set("Content-Type", "text/plain")
	case "contents":
		name := filepath.Base(string(fields["contents"]))
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil && gamecd == "UXBP" {
			data, err = nil, os.ErrNotExist
			if d, ok := sake.BandBrosSongFile(name); ok {
				data, err = d, nil
			}
		}
		if err != nil || name == "." || name == string(filepath.Separator) {
			logging.Warn(moduleName, "DLS1 file not found:", aurora.Cyan(gamecd+"/"+name))
			w.WriteHeader(http.StatusNotFound)
			return
		}
		reply = data
		logging.Info(moduleName, "DLS1 sending", aurora.Cyan(name), "(", len(data), "bytes )")
		w.Header().Set("Content-Type", "application/x-dsdl")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	default:
		logging.Warn(moduleName, "Unknown DLS1 action:", aurora.Cyan(action))
		w.WriteHeader(http.StatusOK)
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(reply)))
	_, _ = w.Write(reply)
}

func intField(fields map[string][]byte, k string) *int {
	v, ok := fields[k]
	if !ok {
		return nil
	}
	n, err := strconv.Atoi(string(v))
	if err != nil || n < 0 {
		return nil
	}
	return &n
}

// dlsListData returns _list.txt (true), or a list generated from the folder's files as
// "name\t\t\t\t\tsize" lines (false).
func dlsListData(dir string) (string, bool) {
	if data, err := os.ReadFile(filepath.Join(dir, "_list.txt")); err == nil {
		return string(data), true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "\r\n", false
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		fi, err := os.Stat(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		b.WriteString(n + "\t\t\t\t\t" + strconv.FormatInt(fi.Size(), 10) + "\r\n")
	}
	return b.String(), false
}

// dlsFilter keeps 6-field lines matching the given attrs, then applies offset and num. With no
// filter at all the data is returned unchanged; otherwise the result always ends in "\r\n"
// (Pokémon BW errors on an empty body).
func dlsFilter(data string, a1, a2, a3 *string, num, offset *int) string {
	if a1 == nil && a2 == nil && a3 == nil && num == nil && offset == nil {
		return data
	}
	match := func(want *string, got string) bool { return want == nil || *want == got }
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n") {
		f := strings.Split(line, "\t")
		if len(f) == 6 && match(a1, f[2]) && match(a2, f[3]) && match(a3, f[4]) {
			out = append(out, line)
		}
	}
	if offset != nil {
		out = out[min(*offset, len(out)):]
	}
	if num != nil {
		out = out[:min(*num, len(out))]
	}
	return strings.Join(out, "\r\n") + "\r\n"
}

func dlsCount(dir string, a1, a2, a3 *string) string {
	data, hasList := dlsListData(dir)
	if !hasList && (a1 != nil || a2 != nil || a3 != nil) {
		return "0"
	}
	n := 0
	for _, line := range strings.Split(strings.ReplaceAll(dlsFilter(data, a1, a2, a3, nil, nil), "\r\n", "\n"), "\n") {
		if line != "" {
			n++
		}
	}
	return strconv.Itoa(n)
}

func dlsList(dir string, a1, a2, a3 *string, num, offset *int) string {
	data, _ := dlsListData(dir)
	return dlsFilter(data, a1, a2, a3, num, offset)
}
