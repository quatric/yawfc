package gameloft

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wwfc/database"
)

type fakeStore struct{ rows []database.TVShowKingQuestion }

func (f *fakeStore) AddTVShowKingQuestion(lang, category, question string, answers []string, level int, author string, hidden bool) error {
	if !hidden && lang == "EN" && category == "Music" {
		f.rows = append([]database.TVShowKingQuestion{{ID: len(f.rows) + 1, Question: question, Answers: answers}}, f.rows...)
	}
	return nil
}

func (f *fakeStore) TVShowKingQuestions(lang, category string, limit int) ([]database.TVShowKingQuestion, int64, error) {
	if lang != "EN" || category != "Music" {
		return nil, 0, nil
	}
	return f.rows, int64(1765000000 + len(f.rows)), nil
}

// call sends a query the way the game does and returns the reply.
func call(q string) string {
	req := httptest.NewRequest("POST", "https://gold.gameloft.com/ope/GenericXPlayer_v1.php?b="+encode([]byte(q))+"&v=1", nil)
	rec := httptest.NewRecorder()
	Handler(rec, req)
	return rec.Body.String()
}

func TestEncoding(t *testing.T) {
	// "f" = 0x66: low six bits 38 ('M'), then the two high bits with nothing after (1, 'b')
	if got := encode([]byte("f")); got != "Mb" {
		t.Fatalf("encode(f) = %q", got)
	}
	for _, s := range []string{"", "f", "f|", "f|6", "f|66|i|17514|u|unique-user|lg|EN|"} {
		if got := string(decode(encode([]byte(s)))); got != s {
			t.Errorf("round trip %q = %q", s, got)
		}
	}
}

func TestProtocol(t *testing.T) {
	t.Chdir(t.TempDir())
	os.MkdirAll(packDir, 0o755)
	pk := filepath.Join(packDir, "Music_EN_3.txt")
	os.WriteFile(pk, []byte("7^x^Who?^Right^W1^W2^W3\r\n\r\n8^x^Why?^R^A^B^C"), 0o644)
	mt := time.Unix(1765000000, 0)
	os.Chtimes(pk, mt, mt)

	if got := call("f|67|i|17514|u|DummyDownloableContent|wt|abc"); got[7] != 's' {
		t.Errorf("wt reply %q", got)
	}

	list := call("f|66|i|17514|u|unique-user|lg|EN|")
	if !strings.HasPrefix(list, "f|66|r|s|") {
		t.Fatalf("lg reply %q", list)
	}
	p := strings.Split(strings.TrimSuffix(list[len("f|66|r|s|"):], "|"), "|")
	if len(p) != 300 {
		t.Fatalf("lg reply has %d fields, want 300", len(p))
	}
	// Music is the eighth category, so slot 73
	if p[73*3] != "Music_EN_3" || p[73*3+1] != "43" || p[73*3+2] != "1765000000" || p[0] != "ArtAndLitterature_EN_0" || p[2] != "0" {
		t.Errorf("lg slots wrong: %v / %v", p[73*3:73*3+3], p[:3])
	}

	if got := call("f|5|i|17514|u|unique-user|p|Music_EN_3|"); got != "7^x^Who?^Right^W1^W2^W3\n8^x^Why?^R^A^B^C\n" {
		t.Errorf("pack %q", got)
	}
	for _, name := range []string{"Music_EN_4", "../x_EN_1", ""} {
		if got := call("f|5|i|17514|u|unique-user|p|" + name + "|"); got != "fail|no pack" {
			t.Errorf("pack %q = %q", name, got)
		}
	}

	if got := call("f|62|i|17514|u|unique-user|qs|Q?|as|a^b^c^d|ct|Music|lv|1|au|me|lg|EN|"); got != "f|62|r|f|" {
		t.Errorf("submit without a database: %q", got)
	}
}

func TestPlayerQuestions(t *testing.T) {
	t.Chdir(t.TempDir())
	fs := &fakeStore{}
	store, BadWord = fs, func(w string) (bool, error) { return w == "darn", nil }
	defer func() { store, BadWord = nil, nil }()

	// Latin-1 from the game is stored as UTF-8; the right answer comes first
	if got := call("f|62|i|17514|u|unique-user|qs|Caf\xe9?|as|right^w1^w2^w3|ct|Music|lv|1|au|me|lg|EN|"); got != "f|62|r|s|" {
		t.Fatalf("submit reply %q", got)
	}
	call("f|62|i|17514|u|unique-user|qs|Oh, darn!|as|a^b^c^d|ct|Music|lv|1|au|me|lg|EN|") // hidden
	for _, bad := range []string{"qs|Q|as|a^b^c|ct|Music", "qs|Q|as|a^b^c^d|ct|Nope", "qs||as|a^b^c^d|ct|Music"} {
		if got := call("f|62|i|17514|u|unique-user|" + bad + "|lv|1|au|me|lg|EN|"); got != "f|62|r|f|" {
			t.Errorf("%s accepted: %q", bad, got)
		}
	}

	list := strings.Split(call("f|66|i|17514|u|unique-user|lg|EN|"), "|")
	// Music is the eighth category, so its player slot is 79; fields start after "f|66|r|s|"
	want := "Caf\u00e9?^right^w1^w2^w3\n"
	if e := 4 + 79*3; list[e] != "Music_EN_9" || list[e+1] != fmt.Sprint(len("1^^"+want)) || list[e+2] != "1765000001" {
		t.Errorf("player slot listed as %v", list[e:e+3])
	}
	if got := call("f|5|i|17514|u|unique-user|p|Music_EN_9|"); got != "1^^"+want {
		t.Errorf("player pack %q", got)
	}
	if got := call("f|5|i|17514|u|unique-user|p|Sports_EN_9|"); got != "fail|no pack" {
		t.Errorf("empty player pack %q", got)
	}
}
