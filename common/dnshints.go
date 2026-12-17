package common

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DirectDNSTTL is how long a console stays on the "talk to the game's own server directly" list after its last login, at
// most: the DNS server drops it as soon as the console asks for the game's own hosts, which comes right after its NAS
// steps, so another game started straight away is not sent there.
const DirectDNSTTL = 45 * time.Second

var (
	directDNSMu sync.Mutex
	directDNS   = map[string]time.Time{} // client IP -> when it leaves the list
)

// NoteDirectDNS records that the client at ip just logged in to a game whose server needs to see the console itself
// (Sudomemo ties its login to the console's address, so a proxy can't stand in for it). The IP goes into the file named
// by <dnsHintsFile>, one "ip expiry-unix-seconds" line each, which the DNS server reads to answer that console's NAS
// lookup with the game's own server for the next DirectDNSTTL, so the console's retry goes there directly.
func NoteDirectDNS(ip string) {
	path := GetConfig().DNSHintsFile
	if path == "" || ip == "" {
		return
	}
	writeDirectDNS(path, ip, time.Now())
}

func writeDirectDNS(path, ip string, now time.Time) {
	directDNSMu.Lock()
	defer directDNSMu.Unlock()

	directDNS[ip] = now.Add(DirectDNSTTL)
	var lines []string
	for k, exp := range directDNS {
		if !exp.After(now) {
			delete(directDNS, k)
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %d", k, exp.Unix()))
	}
	sort.Strings(lines)

	// Write beside the file and rename, so the DNS server never reads half a list.
	tmp := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp")
	if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
	}
}
