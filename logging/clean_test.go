package logging

import "testing"

func TestClean(t *testing.T) {
	got := clean("name \x1b[96mx\x1b[0m\r\nE[FAKE]: hi\x1b]0;title\x07\u009b")
	want := "name \x1b[96mx\x1b[0m\n    E[FAKE]: hi]0;title"
	if got != want {
		t.Errorf("%q", got)
	}
}
