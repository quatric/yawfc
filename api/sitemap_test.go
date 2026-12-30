package api

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
	"wwfc/database"
)

func TestWriteSitemapListsEveryLevel(t *testing.T) {
	var out strings.Builder
	err := writeSitemap(&out, map[string][]database.SakeLevel{
		"mini-land-mayhem": {{ID: 42, Created: time.Date(2026, 12, 26, 8, 0, 0, 0, time.UTC)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		URLs []sitemapURL `xml:"url"`
	}
	if err := xml.Unmarshal([]byte(out.String()), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.URLs) != 5 {
		t.Fatalf("got %d addresses", len(parsed.URLs))
	}
	last := parsed.URLs[4]
	if last.Loc != "https://mvdk.yawfc.com/play/?game=mini-land-mayhem&id=42" || last.LastMod != "2026-12-26" {
		t.Fatalf("level entry: %+v", last)
	}
}
