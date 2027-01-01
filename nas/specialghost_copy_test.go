package nas

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveMainDL(t *testing.T) {
	old := mainDLCopy
	defer func() { mainDLCopy = old }()
	mainDLCopy = filepath.Join(t.TempDir(), "distmap.bin")

	for _, want := range []string{"first", "second"} {
		saveMainDL("test", []byte(want))
		got, err := os.ReadFile(mainDLCopy)
		if err != nil || string(got) != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
	if left, _ := os.ReadDir(filepath.Dir(mainDLCopy)); len(left) != 1 {
		t.Fatalf("temporary files left behind: %v", left)
	}
}
