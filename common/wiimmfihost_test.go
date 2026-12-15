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
