package common

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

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
	want := "198.51.100.1 1000090\n198.51.100.2 1000120\n"
	if string(got) != want {
		t.Errorf("file = %q, want %q", got, want)
	}

	// The first console's time is up by now, and a fresh login keeps the second.
	writeDirectDNS(path, "198.51.100.2", now.Add(100*time.Second))
	got, _ = os.ReadFile(path)
	if strings.Contains(string(got), "198.51.100.1") || !strings.Contains(string(got), "198.51.100.2 1000190") {
		t.Errorf("file = %q, want only the second console, renewed", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), ".direct.txt.tmp")); err == nil {
		t.Error("temporary file left behind")
	}
}
