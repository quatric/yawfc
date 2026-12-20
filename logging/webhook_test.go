package logging

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebhookEmbedColor(t *testing.T) {
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { body, _ = io.ReadAll(r.Body) }))
	defer srv.Close()

	WebhookConfig{URL: srv.URL}.ReportEvent("e", map[string]any{"game": "g", "embed_color": 0x2149A8})
	var p struct {
		Embeds []struct {
			Color       int
			Description string
		}
	}
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatal(err)
	}
	if p.Embeds[0].Color != 0x2149A8 || strings.Contains(p.Embeds[0].Description, "embed_color") {
		t.Errorf("stripe color set and hidden from the text: %+v", p.Embeds[0])
	}
}

func TestWebhookFieldsAreAlphabetical(t *testing.T) {
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { body, _ = io.ReadAll(r.Body) }))
	defer srv.Close()

	data := map[string]any{"level": "L", "game": "G", "level id": 5, "embed_color": 1, "creator": "C", "alpha": "A"}
	for i := 0; i < 50; i++ {
		WebhookConfig{URL: srv.URL}.ReportEvent("e", data)
		var p struct {
			Embeds []struct{ Description string }
		}
		if err := json.Unmarshal(body, &p); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, line := range strings.Split(p.Embeds[0].Description, "\n") {
			if strings.HasPrefix(line, "- ") {
				got = append(got, line[2:])
			}
		}
		if strings.Join(got, ",") != "alpha,creator,game,level,level id" {
			t.Fatalf("run %d: fields out of order: %v", i, got)
		}
	}
}
