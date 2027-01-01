package wiimusic

import (
	"os"
	"testing"
)

// Draws covers for real clips: WIIMUSIC_CLIPS holds .yaz files, WIIMUSIC_DATA the built data.
func TestCovers(t *testing.T) {
	dir, data := os.Getenv("WIIMUSIC_CLIPS"), os.Getenv("WIIMUSIC_DATA")
	if dir == "" || data == "" {
		t.Skip("WIIMUSIC_CLIPS and WIIMUSIC_DATA not set")
	}
	dataDir = data
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		b, err := os.ReadFile(dir + "/" + f.Name())
		if err != nil || len(b) < 4 || string(b[:4]) != "Yaz1" {
			continue
		}
		d, err := unyaz(b)
		if err != nil {
			t.Fatal(f.Name(), err)
		}
		c, err := parseClip(d)
		if err != nil {
			t.Fatal(f.Name(), err)
		}
		c2, err := parseClip(cleanClip(d))
		if err != nil || c2.Band != c.Band || c2.length != c.length {
			t.Fatal(f.Name(), "cleaned clip differs:", err)
		}
		again, err := unyaz(yaz1(cleanClip(d)))
		if err != nil || string(again) != string(cleanClip(d)) {
			t.Fatal(f.Name(), "packing changed the clip:", err)
		}
		if b, err := c.cover("test-" + f.Name()); err != nil || len(b) < 10000 {
			t.Error(f.Name(), err)
		}
		if want := map[string]string{"C3.yaz": "Cory Plus Four!"}[f.Name()]; want != "" && c.Band != want { // as a Wii shows it
			t.Error(f.Name(), "is by", c.Band, "not", want)
		}
		t.Log(f.Name(), c.Song.Title, "|", c.Band, "|", c.Stage, "|", c.Created, "|", c.BPM, "|", c.length, "|", len(yaz1(d)), "vs", len(b), c.hash[:12])
		for _, p := range c.Parts {
			t.Log("  ", p.RoleName, p.Player, p.Name, p.Tute)
		}
	}
}
