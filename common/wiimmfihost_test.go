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
