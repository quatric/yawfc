//go:build integration

// Run from the repo root (game_list.tsv is loaded at init):
//   go test -tags integration -c -o nas.test ./nas && ./nas.test

package nas

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"unicode/utf16"
	"wwfc/common"
)

// A DS checks several words at once (a level name and its author on upload); the reply needs one
// flag per word, or the game fails with error 33020.
func TestProfanityCountsEveryWord(t *testing.T) {
	for _, region := range []string{"A", "E"} {
		t.Run(region, func(t *testing.T) { checkProfanityReply(t, region) })
	}
}

func checkProfanityReply(t *testing.T, region string) {
	var words []byte
	for _, u := range utf16.Encode([]rune("n\tqdx")) {
		words = append(words, byte(u), byte(u>>8))
	}
	form := url.Values{}
	for k, v := range map[string][]byte{"unitcd": []byte("0"), "wenc": []byte("UTF-16LE"), "wregion": []byte(region), "words": words} {
		form.Set(k, common.Base64DwcEncoding.EncodeToString(v))
	}
	r := httptest.NewRequest("POST", "http://nas.nintendowifi.net/pr", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handleAuthProfanityEndpoint(w, r)

	reply, _ := url.ParseQuery(strings.TrimRight(w.Body.String(), "\x00\r\n"))
	for _, k := range []string{"prwords", "prwordsJ", "prwordsE", "prwordsP", "prwordsK", "prwordsC"} {
		if got, _ := common.Base64DwcEncoding.DecodeString(reply.Get(k)); string(got) != "00" {
			t.Errorf("%s = %q, want \"00\" (body %q)", k, got, w.Body.String())
		}
	}
}
