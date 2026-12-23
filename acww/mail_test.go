package acww

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time { t, _ := time.Parse(time.DateOnly, s); return t.Add(15 * time.Hour) }

// testdata/bowling_pins_122.bin was built by the original axmail.py and accepted by the game.
func TestBuildMatchesPython(t *testing.T) {
	want, _ := os.ReadFile("testdata/bowling_pins_122.bin")
	l, start := Current(day("2026-11-30"))
	if l.ItemName != "Bowling Pins" || start.Format(time.DateOnly) != "2026-11-23" {
		t.Fatalf("current letter on 2026-11-30: %s from %s", l.ItemName, start)
	}
	got, err := Build(l, "USA", 122)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("Build differs from axmail.py output (err %v)", err)
	}
}

func TestCurrentWrapsAround(t *testing.T) {
	for d, want := range map[string]string{
		"2027-07-31": "Refrigerator", // after the last letter, before the cycle restarts
		"2027-08-01": "Lawn Chair",
		"2027-01-04": "Bonfire", // previous year's December letter
		"2027-01-05": "New Year's Cards (1)",
	} {
		if l, _ := Current(day(d)); l.ItemName != want {
			t.Errorf("%s: got %s, want %s", d, l.ItemName, want)
		}
	}
}

func TestEveryLetterEncodes(t *testing.T) {
	for _, l := range schedule {
		if _, err := Build(l, "USA", 1); err != nil {
			t.Errorf("%s: %v", l.ItemName, err)
		}
	}
}

func TestMailboxSerial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	os.WriteFile(path, []byte(`{"serial":122,"date":"2026-11-23"}`), 0o644)
	var announced []uint16
	mb := &Mailbox{StatePath: path, OnNewLetter: func(_ Letter, s uint16) { announced = append(announced, s) }}

	f1, _ := mb.Letter(day("2026-11-30")) // same letter as the state: serial kept, not announced
	f2, _ := mb.Letter(day("2026-12-08")) // Red Pom-pom Hat starts: 123
	f3, _ := mb.Letter(day("2026-12-09"))
	if want, _ := os.ReadFile("testdata/bowling_pins_122.bin"); !bytes.Equal(f1, want) {
		t.Error("serial 122 letter changed")
	}
	if len(announced) != 1 || announced[0] != 123 || !bytes.Equal(f2, f3) {
		t.Errorf("announced %v, f2==f3 %v", announced, bytes.Equal(f2, f3))
	}
	// A restart keeps the serial.
	mb2 := &Mailbox{StatePath: path}
	if f4, _ := mb2.Letter(day("2026-12-10")); !bytes.Equal(f4, f2) {
		t.Error("serial not persisted across restarts")
	}
}

func TestEveryTranslationFits(t *testing.T) {
	langs := map[string]int{"JPN": 16, "KOR": 16} // widest line, in characters
	for lang := range translations {
		langs[lang] = 28
	}
	bodies := map[string][]string{"JPN": asian["JPN"].bodies, "KOR": asian["KOR"].bodies}
	for lang, tr := range translations {
		bodies[lang] = tr.bodies
	}
	for lang, width := range langs {
		if len(bodies[lang]) != len(schedule) {
			t.Fatal(lang, "has", len(bodies[lang]), "letters")
		}
		for _, l := range schedule {
			if _, err := Build(l, lang, 1); err != nil {
				t.Error(lang, l.Month, l.Day, err)
			}
			if _, err := BuildBBS(l, lang, 1); err != nil {
				t.Error(lang, l.Month, l.Day, err)
			}
			x, _ := translate(l, lang)
			lines := strings.Split(x.body, "\n")
			if len(lines) > 4 {
				t.Error(lang, l.Month, l.Day, "too many lines")
			}
			for _, line := range lines {
				if len([]rune(line)) > width {
					t.Error(lang, l.Month, l.Day, "line too wide:", line)
				}
			}
		}
	}
}

// Every version's files are a fixed size, with the serial and an HMAC over the whole file near the end.
func TestSizesAndHashes(t *testing.T) {
	for lang, want := range map[string][2]int{"USA": {0x108, 0xD2}, "GER": {0x108, 0xD2}, "JPN": {0xA0, 0x72}, "KOR": {0x114, 0xD2}} {
		mail, err := Build(schedule[0], lang, 0x1234)
		if err != nil || len(mail) != want[0] || mail[want[0]-0x14] != 0x34 || mail[want[0]-0x13] != 0x12 {
			t.Fatal(lang, "mail", len(mail), err)
		}
		bbs, err := BuildBBS(schedule[0], lang, 0x1234)
		if err != nil || len(bbs) != want[1] || bbs[want[1]-0x12] != 0x34 {
			t.Fatal(lang, "bbs", len(bbs), err)
		}
		if !bytes.Equal(sign(bytes.Clone(mail), want[0]-0x12), mail) || !bytes.Equal(sign(bytes.Clone(bbs), want[1]-0x10), bbs) {
			t.Fatal(lang, "hash")
		}
	}
}
