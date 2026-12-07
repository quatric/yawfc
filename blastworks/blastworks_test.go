package blastworks

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"wwfc/database"
)

type fakeStore struct {
	rows map[[2]string]database.BlastWorksUpload
}

func (f *fakeStore) PutBlastWorks(u database.BlastWorksUpload) error {
	f.rows[[2]string{u.Wii, u.Token}] = u
	return nil
}

func (f *fakeStore) GetBlastWorks(wii, token string) (database.BlastWorksUpload, error) {
	u, ok := f.rows[[2]string{wii, token}]
	if !ok {
		return u, database.ErrBlastWorksNotFound
	}
	return u, nil
}

func do(method, target, body string) (int, string) {
	req := httptest.NewRequest(method, "https://blastworksdepot.com"+target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	Handler(rec, req)
	return rec.Code, rec.Body.String()
}

func TestUploadAndDownload(t *testing.T) {
	store = &fakeStore{rows: map[[2]string]database.BlastWorksUpload{}}
	defer func() { store = nil }()

	// the game's token is base64; its download link has +/= turned into ./-/*
	form := url.Values{"id": {"0000000123456789"}, "type": {"1"}, "token": {"ab+c/d=="}, "data": {"\x00\x01binary\xff"}, "thumbnail": {"png"}}
	if code, body := do("POST", "/post", form.Encode()); code != 200 || body != "OK" {
		t.Fatalf("post: %d %q", code, body)
	}
	code, body := do("GET", "/download?wii=0000000123456789&token=ab.c-d**", "")
	if code != 200 || body != "\x00\x01binary\xff" {
		t.Fatalf("download: %d %q", code, body)
	}
	// the same token written the way it was posted finds it too
	if _, body := do("GET", "/download?wii=0000000123456789&token="+url.QueryEscape("ab+c/d=="), ""); body != "\x00\x01binary\xff" {
		t.Fatalf("raw token: %q", body)
	}
}

func TestFailures(t *testing.T) {
	store = &fakeStore{rows: map[[2]string]database.BlastWorksUpload{}}
	defer func() { store = nil }()

	// the game compares the whole body with these, so there must be nothing around them
	if _, body := do("GET", "/download?wii=0000000123456789&token=nope", ""); body != "BWD Failed" {
		t.Fatalf("missing: %q", body)
	}
	if _, body := do("GET", "/download?wii=zzz&token=x", ""); body != "BWD Token Error" {
		t.Fatalf("bad id: %q", body)
	}
	if _, body := do("POST", "/post", url.Values{"id": {"1"}}.Encode()); body != "BWD Failed" {
		t.Fatalf("no data: %q", body)
	}
	if code, _ := do("GET", "/post", ""); code != 405 {
		t.Fatalf("GET /post: %d", code)
	}
}

func TestTokenIsIdempotent(t *testing.T) {
	if got := Token(Token("a+b/c=")); got != "a.b-c*" {
		t.Fatalf("%q", got)
	}
}
