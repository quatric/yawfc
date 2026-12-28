package logging

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"
)

type WebhookAuthorConfig struct {
	Name string `xml:",chardata"`
	URL  string `xml:"url,attr,omitempty"`
}

type WebhookConfig struct {
	Enabled bool   `xml:"enabled"`
	URL     string `xml:"url"`
	// e.g. <author url="https://example.com">Author Name</author>
	Author WebhookAuthorConfig `xml:"author,omitempty"`
	// Optional image URL shown as the message's avatar and the embed author's icon.
	Avatar     string   `xml:"avatar,omitempty"`
	EventTypes []string `xml:"eventTypes>event"`
}

type webhookAuthor struct {
	Name    string `json:"name,omitempty"`
	URL     string `json:"url,omitempty"`
	IconURL string `json:"icon_url,omitempty"`
}

type webhookEmbed struct {
	Author      webhookAuthor `json:"author,omitempty"`
	Title       string        `json:"title,omitempty"`
	Description string        `json:"description,omitempty"`
	Color       int           `json:"color,omitempty"`
}

type webhookPayload struct {
	AvatarURL string         `json:"avatar_url,omitempty"`
	Embeds    []webhookEmbed `json:"embeds"`
}

// Addresses, console identifiers and friend numbers stay out of chat services.
var privateEventKeys = map[string]bool{
	"ip_address": true, "ip": true, "wii_number": true, "console_friend_code": true, "friend_code": true,
	"ng_device_id": true, "device_id": true, "csnum": true, "mac_address": true,
}

func encodeWebhookValue(value any) string {
	if value == nil {
		return ""
	}
	if reflect.TypeOf(value).Kind() == reflect.Array {
		var sb strings.Builder
		s := reflect.ValueOf(value)
		for i := 0; i < s.Len(); i++ {
			sb.WriteString(encodeWebhookValue(s.Index(i).Interface()))
			if i < s.Len()-1 {
				sb.WriteString("\n")
			}
		}
		return sb.String()
	}

	// A line break would end the code span, and a name could then add a link of its own.
	text := strings.NewReplacer("\r", " ", "\n", " ", "`", "'").Replace(fmt.Sprintf("%v", value))
	return "  - ``" + text + "``"
}

func (w WebhookConfig) ReportEvent(eventType string, eventData map[string]any) {
	embed := webhookEmbed{
		Title: "> **" + eventType + "**",
	}

	if w.Author.Name != "" {
		embed.Author = webhookAuthor{Name: w.Author.Name, URL: w.Author.URL, IconURL: w.Avatar}
	}

	// Map iteration order is random; list the fields alphabetically so every report reads the same.
	keys := make([]string, 0, len(eventData))
	for key := range eventData {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		value := eventData[key]
		// An event can set the embed's side stripe with an int "embed_color" (0xRRGGBB); it is not shown as a field.
		if c, ok := value.(int); ok && key == "embed_color" {
			embed.Color = c
			continue
		}
		if privateEventKeys[key] {
			continue
		}
		embed.Description += "- " + key + "\n" + encodeWebhookValue(value) + "\n"
	}

	// Send HTTP POST request
	jsonData, err := json.Marshal(webhookPayload{AvatarURL: w.Avatar, Embeds: []webhookEmbed{embed}})
	if err != nil {
		panic(err)
	}
	resp, err := webhookClient.Post(w.URL, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		Error("LOGGING", "Failed to send webhook request:", err)
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		Error("LOGGING", "Received non-2xx response from webhook:", resp.Status)
	}
	if err := resp.Body.Close(); err != nil {
		Error("LOGGING", "Failed to close webhook response body:", err)
	}

}

// A stalled webhook endpoint must not hold event goroutines forever.
var webhookClient = &http.Client{Timeout: 10 * time.Second}

func (w WebhookConfig) RegisterWebhook() {
	if !w.Enabled {
		return
	}
	RegisterEventCallback(w.EventTypes, func(eventType string, eventData map[string]any) {
		w.ReportEvent(eventType, eventData)
	})
}
