package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWiimmfiHostIn(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	data := "198.51.100.1 1000060 main.nas.wiimmfi.de\n198.51.100.2 999000 main.nas.wiimmfi.de\n198.51.100.3 1000060 nas.nintendowifi.net\nbroken\n"
	for _, c := range []struct{ ip, want string }{
		{"198.51.100.1", "main.nas.wiimmfi.de"}, // fresh
		{"198.51.100.2", ""},                    // run out
		{"198.51.100.3", ""},                    // not a Wiimmfi name
		{"198.51.100.4", ""},                    // not listed
	} {
		if got := wiimmfiHostIn(data, c.ip, now); got != c.want {
			t.Errorf("wiimmfiHostIn(%s) = %q, want %q", c.ip, got, c.want)
		}
	}
}

func TestWriteDirectDNS(t *testing.T) {
	path := filepath.Join(t.TempDir(), "direct.txt")
	directDNSMu.Lock()
	directDNS = map[string]time.Time{}
	directDNSMu.Unlock()

	now := time.Unix(1_000_000, 0)
	writeDirectDNS(path, "198.51.100.1", now)
	writeDirectDNS(path, "198.51.100.2", now.Add(30*time.Second))
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ttl := int64(DirectDNSTTL / time.Second)
	want := fmt.Sprintf("198.51.100.1 %d\n198.51.100.2 %d\n", 1_000_000+ttl, 1_000_030+ttl)
	if string(got) != want {
		t.Errorf("file = %q, want %q", got, want)
	}

	// The first console's time is up by now, and a fresh login keeps the second.
	writeDirectDNS(path, "198.51.100.2", now.Add(100*time.Second))
	got, _ = os.ReadFile(path)
	if strings.Contains(string(got), "198.51.100.1") || !strings.Contains(string(got), fmt.Sprintf("198.51.100.2 %d", 1_000_100+ttl)) {
		t.Errorf("file = %q, want only the second console, renewed", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), ".direct.txt.tmp")); err == nil {
		t.Error("temporary file left behind")
	}
}
