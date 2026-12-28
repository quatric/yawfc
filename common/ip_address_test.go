package common

import (
	"bytes"
	"testing"
)

func TestIPFormatBytes(t *testing.T) {
	for in, want := range map[string][]byte{
		"1.2.3.4":      {1, 2, 3, 4},
		"1.2.3.4:5000": {1, 2, 3, 4},
		"[::1]:5000":   {0, 0, 0, 0},
		"2001:db8::1":  {0, 0, 0, 0},
		"nonsense":     {0, 0, 0, 0},
	} {
		if got := IPFormatBytes(in); !bytes.Equal(got, want) {
			t.Error(in, got)
		}
	}
}
