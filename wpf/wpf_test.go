package wpf

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// testdata/events.json is output of the original wc24eventgen tool.
func TestEventMatchesOriginalTool(t *testing.T) {
	raw, err := os.ReadFile("testdata/events.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Event      int
		Start, End []int
		Data       string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) == 0 {
		t.Fatal(len(cases), err)
	}
	date := func(a []int) time.Time { return time.Date(a[0], time.Month(a[1]), a[2], a[3], a[4], 0, 0, time.UTC) }
	for _, c := range cases {
		got, err := eventData(c.Event, date(c.Start), date(c.End))
		if err != nil || hex.EncodeToString(got) != c.Data {
			t.Fatalf("event %d %v-%v differs (%v)", c.Event, c.Start, c.End, err)
		}
	}
}

// testdata/mail*.dec are the decrypted original letters; with their dates we must rebuild them.
func TestLettersMatchOriginals(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse("2006-01-02 15:04", s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	periods := map[string][2]string{
		"1j": {"2009-08-07 00:00", "2009-08-16 23:59"}, "1e": {"2009-08-07 00:00", "2009-08-16 23:59"},
		"2j": {"2009-12-19 00:00", "2010-01-16 23:59"}, "2e": {"2009-08-20 00:00", "2009-09-11 23:59"},
		"3j": {"2009-09-15 00:00", "2009-10-12 23:59"}, "3e": {"2009-09-15 00:00", "2009-10-12 23:59"},
		"4j": {"2009-10-15 00:00", "2009-11-15 23:59"}, "4e": {"2009-10-15 00:00", "2009-11-15 23:59"},
	}
	for k, p := range periods {
		want, err := os.ReadFile("testdata/mail" + k + ".dec")
		if err != nil {
			t.Fatal(err)
		}
		got, err := letter(int(k[0]-'0'), 'f', k[1], at(p[0]), at(p[1]))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("letter %s differs (%v)", k, err)
		}
	}
}

func TestServerFiles(t *testing.T) {
	dir := t.TempDir()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	aesKey := []byte("0123456789abcdef")
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	s := &Server{KeyDir: dir}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	if _, _, err := s.File("massproduction.enc", now); err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing keys must be a server error:", err)
	}
	must(os.WriteFile(filepath.Join(dir, "pkmndungeon.bin"), aesKey, 0o600))
	must(os.WriteFile(filepath.Join(dir, "pkmndungeon.pem"),
		pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}), 0o600))

	names := []string{"massproduction.enc"}
	for _, g := range "fha" {
		for _, l := range "je" {
			names = append(names, fmt.Sprintf("message_wp%c%c.enc", g, l))
		}
	}
	for _, name := range names {
		f, mod, err := s.File(name, now)
		must(err)
		if mod.Day() != 1 || string(f[:4]) != "WC24" {
			t.Fatal(name, mod)
		}
		block, err := aes.NewCipher(aesKey)
		must(err)
		p := make([]byte, len(f)-320)
		cipher.NewOFB(block, f[48:64]).XORKeyStream(p, f[320:]) //nolint:staticcheck // the format is AES-OFB
		sum := sha1.Sum(p)
		must(rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA1, sum[:], f[64:320]))
		again, _, err := s.File(name, now.AddDate(0, 0, 5))
		must(err)
		if !bytes.Equal(f, again) {
			t.Fatal(name, "changed within the month")
		}
	}
	for _, name := range []string{"message_wpxe.enc", "message_wpfk.enc", "message_wpfe.encx", "../wpf.go", ""} {
		if _, _, err := s.File(name, now); !errors.Is(err, os.ErrNotExist) {
			t.Error(name, err)
		}
	}
	if Event(time.December) != 1 || Event(time.January) != 2 {
		t.Error("rotation")
	}
}
