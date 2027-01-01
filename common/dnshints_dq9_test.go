package common

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The Dragon Quest IX list is kept apart from the direct-DNS one, and drops entries that have run out.
func TestDQ9DNSHint(t *testing.T) {
	path := filepath.Join(t.TempDir(), dq9HintFile)
	list := map[string]time.Time{}
	now := time.Now()
	writeDNSHint(list, path, "192.0.2.1", now, dq9DNSTTL)
	writeDNSHint(list, path, "192.0.2.2", now.Add(dq9DNSTTL+time.Second), dq9DNSTTL)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); !strings.HasPrefix(got, "192.0.2.2 ") || strings.Contains(got, "192.0.2.1") {
		t.Errorf("hint file = %q, want only the newer console", got)
	}
}
