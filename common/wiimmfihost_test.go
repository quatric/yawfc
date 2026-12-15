package common

import "testing"

func TestWiimmfiHostPin(t *testing.T) {
	for _, tc := range []struct{ dns, host, want string }{
		{"95.217.77.181", "ca.nas.wiimmfi.de", "dns=95.217.77.181"},
		{"95.217.77.181", "naswii.wiimmfi.de:443", "dns=95.217.77.181"},
		{"95.217.77.181", "NAS.Wiimmfi.DE", "dns=95.217.77.181"},
		{"95.217.77.181", "naswii.nintendowifi.net", ""},
		{"95.217.77.181", "notwiimmfi.de", ""},
		{"", "ca.nas.wiimmfi.de", ""},
	} {
		if got := wiimmfiHostPin(tc.dns, tc.host); got != tc.want {
			t.Errorf("wiimmfiHostPin(%q, %q) = %q, want %q", tc.dns, tc.host, got, tc.want)
		}
	}
}

func TestClientHostAndPipeStats(t *testing.T) {
	SetClientHost("198.51.100.20", "Main.NAS.Wiimmfi.DE:443")
	if got := ClientHost("198.51.100.20"); got != "main.nas.wiimmfi.de" {
		t.Errorf("ClientHost = %q", got)
	}
	if ClientHost("198.51.100.21") != "" {
		t.Error("host for an unknown client")
	}
}

func TestTLSPassthroughHost(t *testing.T) {
	const wiimmfi = "dns=95.217.77.181"
	for _, tc := range []struct{ name, pin, host, want string }{
		{"unpinned", "", "ca.nas.wiimmfi.de", ""},
		{"patched game on Wiimmfi", wiimmfi, "main.nas.wiimmfi.de", "main.nas.wiimmfi.de"},
		{"DS handed to Wiimmfi", wiimmfi, "", ""},
		{"stock Wii game handed to Wiimmfi", wiimmfi, "naswii.nintendowifi.net", ""},
		{"routed to an upstream IP", "178.62.43.212", "", "naswii.nintendowifi.net"},
		{"routed by another DNS", "dns=67.222.156.250", "", "naswii.nintendowifi.net"},
	} {
		if got := TLSPassthroughHost(tc.pin, tc.host, "95.217.77.181"); got != tc.want {
			t.Errorf("%s: TLSPassthroughHost(%q, %q) = %q, want %q", tc.name, tc.pin, tc.host, got, tc.want)
		}
	}
	if got := TLSPassthroughHost(wiimmfi, "", ""); got != "naswii.nintendowifi.net" {
		t.Errorf("no fallback DNS configured: %q", got)
	}

	NoteClientLoginHost("198.51.100.20", "naswii.wiimmfi.de")
	if ClientHost("198.51.100.20") != "naswii.wiimmfi.de" {
		t.Error("a Wiimmfi login did not record its host")
	}
	NoteClientLoginHost("198.51.100.20", "NAS.nintendowifi.net:80")
	if ClientHost("198.51.100.20") != "nas.nintendowifi.net" {
		t.Errorf("a DS login recorded %q", ClientHost("198.51.100.20"))
	}
	// a DS routed through Kaeru's DNS: its TLS goes to the NAS it logged in to, not the "naswii" default
	if got := TLSPassthroughHost("dns=178.62.43.212", ClientHost("198.51.100.20"), "95.217.77.181"); got != "nas.nintendowifi.net" {
		t.Errorf("DS routed by DNS: %q", got)
	}
	// ...while one handed to Wiimmfi keeps being terminated here
	if got := TLSPassthroughHost("dns=95.217.77.181", ClientHost("198.51.100.20"), "95.217.77.181"); got != "" {
		t.Errorf("DS handed to Wiimmfi: %q", got)
	}
}
