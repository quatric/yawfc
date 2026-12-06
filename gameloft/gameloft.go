// Package gameloft is Gameloft's XPlayer endpoint for TV Show King 2 (WiiWare, WTKE, XPlayer game id 17514):
// https://gold.gameloft.com/ope/GenericXPlayer_v1.php?b=<query>&v=1, sent as a POST with an empty body.
//
// The query is a pipe list of key|value pairs ("f|66|i|17514|u|unique-user|lg|EN|"), packed six bits a character,
// least significant bit first, into "a-zA-Z0-9_-" (see decode). Replies are plain text, "f|<f>|r|s|..." on success.
//
//	f 67  wt|<code>          sent when the online menu opens; the game only checks the 's'.
//	f 66  lg|<EN..JP>        the list of the 100 question pack slots: "f|66|r|s|" then exactly 100 "name|size|version|"
//	                         triples; slot i is <category[i/10]>_<lang>_<i%10>. A slot whose version is above the one
//	                         the console has is downloaded with f 5 and stored with that version.
//	f 5   p|<pack name>      the pack itself, or "fail|no pack": one question a line, at most 50 lines and 51200 bytes,
//	                         fields split by '^': id^(unused)^question^right answer^wrong^wrong^wrong, UTF-8. The id is
//	                         a number the game uses to avoid asking the same question twice in a row.
//	f 62  qs|..|as|a^b^c^d|ct|<category>|lv|<n>|au|<author>|lg|<lang>|   a question written in the game's editor.
//
// Packs are read from tvshowking2/packs/<pack name>.txt next to wwfc; a pack's version is its file's modification
// time, so editing a file makes every console download it again. Submitted questions are appended to
// tvshowking2/submitted.txt.
package gameloft

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"wwfc/logging"

	"github.com/logrusorgru/aurora/v3"
)

const (
	alphabet  = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"
	packDir   = "tvshowking2/packs"
	submitLog = "tvshowking2/submitted.txt"
	maxPack   = 0xC800 // the game's receive buffer
	maxLines  = 50     // the game keeps at most 50 questions a pack
)

// categories is the game's slot order: slot i belongs to categories[i/10].
var categories = [10]string{"ArtAndLitterature", "Entertainment", "GeneralKnowledge", "HistoryAndGeography", "Language",
	"LogicAndIQ", "Movies", "Music", "ScienceAndNature", "Sports"}

var (
	langRe     = regexp.MustCompile(`^[A-Z]{2}$`)
	packNameRe = regexp.MustCompile(`^[A-Za-z]+_[A-Z]{2}_[0-9]$`)
	submitMu   sync.Mutex
)

// decode undoes the game's encoding: each character carries six bits, least significant first; the bits left over
// at the end are padding.
func decode(s string) []byte {
	var out []byte
	acc, n := 0, 0
	for i := 0; i < len(s); i++ {
		v := strings.IndexByte(alphabet, s[i])
		if v < 0 {
			continue
		}
		acc |= v << n
		for n += 6; n >= 8; n -= 8 {
			out = append(out, byte(acc))
			acc >>= 8
		}
	}
	return out
}

// encode is the game's encoding, used by the tests.
func encode(b []byte) string {
	var sb strings.Builder
	acc, n := 0, 0
	for _, c := range b {
		acc |= int(c) << n
		for n += 8; n >= 6; n -= 6 {
			sb.WriteByte(alphabet[acc&63])
			acc >>= 6
		}
	}
	sb.WriteByte(alphabet[acc&63]) // the game always ends with the leftover bits
	return sb.String()
}

// fields reads "k|v|k|v|" into a map.
func fields(q string) map[string]string {
	p := strings.Split(q, "|")
	m := map[string]string{}
	for i := 0; i+1 < len(p); i += 2 {
		m[p[i]] = p[i+1]
	}
	return m
}

func Handler(w http.ResponseWriter, r *http.Request) {
	b := r.URL.Query().Get("b")
	if b == "" {
		b = r.FormValue("b")
	}
	q := string(decode(b))
	m := fields(q)
	logging.Info("GAMELOFT", aurora.Cyan(r.RemoteAddr), q)
	w.Header().Set("Content-Type", "text/plain")

	f := m["f"]
	switch f {
	case "66":
		lang := m["lg"]
		if !langRe.MatchString(lang) {
			lang = "EN"
		}
		w.Write([]byte(packList(lang)))
	case "5":
		w.Write(pack(m["p"]))
	case "62":
		submit(q)
		fmt.Fprintf(w, "f|62|r|s|")
	case "67":
		fmt.Fprintf(w, "f|67|r|s|")
	default:
		logging.Warn("GAMELOFT", "Unknown request", aurora.Yellow(q))
		fmt.Fprintf(w, "f|%s|r|f|", f)
	}
}

func packList(lang string) string {
	var sb strings.Builder
	sb.WriteString("f|66|r|s|")
	for i := 0; i < 100; i++ {
		name := fmt.Sprintf("%s_%s_%d", categories[i/10], lang, i%10)
		size, version := 0, int64(0)
		if st, err := os.Stat(filepath.Join(packDir, name+".txt")); err == nil {
			// shortcut: the version is the mtime in seconds, which the game reads as an int32 (fine until 2038)
			size, version = int(st.Size()), st.ModTime().Unix()
		}
		fmt.Fprintf(&sb, "%s|%d|%d|", name, size, version)
	}
	return sb.String()
}

// pack returns a pack in the form the game stores: LF line ends, at most 50 lines, and within its receive buffer.
func pack(name string) []byte {
	if !packNameRe.MatchString(name) {
		return []byte("fail|no pack")
	}
	data, err := os.ReadFile(filepath.Join(packDir, name+".txt"))
	if err != nil {
		return []byte("fail|no pack")
	}
	var out []byte
	n := 0
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		// the game copies a line into a 1024-byte record that also holds a closing '^'
		if len(line) > 1022 || len(out)+len(line)+1 > maxPack || n == maxLines {
			logging.Warn("GAMELOFT", "Pack", aurora.Yellow(name), "line", n+1, "and after left out (too long or too many)")
			break
		}
		out = append(append(out, line...), '\n')
		n++
	}
	return out
}

func submit(q string) {
	submitMu.Lock()
	defer submitMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(submitLog), 0o755); err != nil {
		logging.Error("GAMELOFT", "Cannot save a submitted question:", err)
		return
	}
	f, err := os.OpenFile(submitLog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		logging.Error("GAMELOFT", "Cannot save a submitted question:", err)
		return
	}
	defer f.Close()
	fmt.Fprintln(f, strconv.Quote(q))
}
