package database

import (
	"encoding/base64"
	"encoding/binary"
	"strings"
	"testing"
)

func previewBlob(entries ...uint16) string {
	blob := make([]byte, 2000)
	for i, v := range entries {
		binary.LittleEndian.PutUint16(blob[mlmTilesOffset+2*i:], v)
	}
	// Object records follow the tile list; they must not be read as tiles.
	binary.LittleEndian.PutUint16(blob[mlmTilesOffset+2*len(entries):], 0x1090)
	return base64.StdEncoding.EncodeToString(blob)
}

func TestMlmLevelPreview(t *testing.T) {
	// Cell 66 is row 2, column 2; 0x12e7 is cell 743 (row 23, column 7) with tile kind 1.
	got := MlmLevelPreview(previewBlob(0x0042, 0x0043, 0x02e6, 0x12e7))
	if len(got) != 32*24 {
		t.Fatalf("want 768 cells, got %d", len(got))
	}
	for cell, want := range map[int]byte{66: '1', 67: '1', 742: '1', 743: '2', 68: '0', 0: '0'} {
		if got[cell] != want {
			t.Errorf("cell %d = %q, want %q", cell, got[cell], want)
		}
	}
	if n := len(got) - strings.Count(got, "0"); n != 4 {
		t.Errorf("only the 4 listed tiles should be drawn, got %d", n)
	}

	for name, in := range map[string]string{
		"empty":      "",
		"not base64": "***",
		"too short":  base64.StdEncoding.EncodeToString(make([]byte, 100)),
		"no tiles":   base64.StdEncoding.EncodeToString(make([]byte, 2000)),
	} {
		if got := MlmLevelPreview(in); got != "" {
			t.Errorf("%s should give no preview, got %d bytes", name, len(got))
		}
	}
}
