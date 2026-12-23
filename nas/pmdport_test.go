package nas

import "testing"

func TestPMDAddress(t *testing.T) {
	for _, c := range [][4]string{
		{"0.0.0.0", "", "80", "0.0.0.0:81"},
		{"[::]", "", "80", "[::]:81"},
		{"127.0.0.1", "8181", "80", "127.0.0.1:8181"},
		{"0.0.0.0", "0", "80", ""},
		{"0.0.0.0", "", "81", ""},
	} {
		if got := pmdAddress(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("pmdAddress(%q, %q, %q) = %q, want %q", c[0], c[1], c[2], got, c[3])
		}
	}
}
