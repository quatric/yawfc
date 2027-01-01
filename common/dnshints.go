package common

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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
// (RexiMemo ties its login to the console's address, so a proxy can't stand in for it). The IP goes into the file named
// by <dnsHintsFile>, one "ip expiry-unix-seconds" line each, which the DNS server reads to answer that console's NAS
// lookup with the game's own server for the next DirectDNSTTL, so the console's retry goes there directly.
func NoteDirectDNS(ip string) {
	path := GetConfig().DNSHintsFile
	if path == "" || ip == "" {
		return
	}
	writeDirectDNS(path, ip, time.Now())
}

// Dragon Quest IX downloads from wf001.wifi.square-enix.com, which is also the Square Enix server that DIY-Fi runs for
// other games. The DNS server sends that name to DIY-Fi, except for the consoles listed in dq9HintFile, which it sends
// here: one "ip expiry-unix-seconds" line each, beside <dnsHintsFile>.
const (
	dq9HintFile = "dq9.txt"
	dq9DNSTTL   = 5 * time.Minute
)

var dq9DNS = map[string]time.Time{} // client IP -> when it leaves the list

// NoteDQ9DNS records that the client at ip just logged in to Dragon Quest IX.
func NoteDQ9DNS(ip string) {
	path := GetConfig().DNSHintsFile
	if path == "" || ip == "" {
		return
	}
	writeDNSHint(dq9DNS, filepath.Join(filepath.Dir(path), dq9HintFile), ip, time.Now(), dq9DNSTTL)
}

// wiimmfiHintFile is the file beside <dnsHintsFile> where the DNS server notes the consoles that just looked up one of
// Wiimmfi's NAS names (ca.nas.wiimmfi.de, main.nas.wiimmfi.de), one "ip expiry-unix-seconds host" line each. Only a
// Wiimmfi-patched game asks for those, so the console's HTTPS connection that follows is Wiimmfi's, not ours to answer,
// even when the console's pin has run out (the game kept running and retried its login without the CA download).
const wiimmfiHintFile = "wiimmfi.txt"

// WiimmfiDNSHost returns the Wiimmfi NAS name the DNS server saw the client at ip look up a moment ago, or "".
func WiimmfiDNSHost(ip string) string {
	path := GetConfig().DNSHintsFile
	if path == "" || ip == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(path), wiimmfiHintFile))
	if err != nil {
		return ""
	}
	return wiimmfiHostIn(string(data), ip, time.Now())
}

func wiimmfiHostIn(data, ip string, now time.Time) string {
	for _, line := range strings.Split(data, "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[0] != ip {
			continue
		}
		exp, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil || !time.Unix(exp, 0).After(now) || !isWiimmfiHost(f[2]) {
			continue
		}
		return strings.ToLower(f[2])
	}
	return ""
}

func writeDirectDNS(path, ip string, now time.Time) {
	writeDNSHint(directDNS, path, ip, now, DirectDNSTTL)
}

// writeDNSHint adds ip to list, drops the entries that have run out and writes what is left to path.
func writeDNSHint(list map[string]time.Time, path, ip string, now time.Time, ttl time.Duration) {
	directDNSMu.Lock()
	defer directDNSMu.Unlock()

	list[ip] = now.Add(ttl)
	var lines []string
	for k, exp := range list {
		if !exp.After(now) {
			delete(list, k)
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
