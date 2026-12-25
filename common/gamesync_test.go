package common

import (
	"testing"
	"time"
)

func TestGameSyncWindow(t *testing.T) {
	now := time.Now()
	gameSyncNow = func() time.Time { return now }
	defer func() { gameSyncNow = time.Now; SetGameSync("") }()

	SetGameSync("")
	if ExpectGameSync("1.2.3.4", "IRDO", "svcloc") {
		t.Fatal("armed while off")
	}
	SetGameSync("192.0.2.1")
	for _, c := range [][2]string{{"IRDO", "login"}, {"IPKE", "svcloc"}, {"RMCE", "svcloc"}, {"IR", "svcloc"}} {
		if ExpectGameSync("1.2.3.4", c[0], c[1]) || GameSyncTarget("1.2.3.4") != "" {
			t.Fatalf("armed by %v", c)
		}
	}
	if !ExpectGameSync("1.2.3.4", "IRBO", "SVCLOC") || !ExpectGameSync("1.2.3.4", "IRDO", "svcloc") {
		t.Fatal("not armed")
	}
	if got := GameSyncTarget("1.2.3.4"); got != "192.0.2.1:443" {
		t.Fatalf("target %q", got)
	}
	if GameSyncTarget("5.6.7.8") != "" {
		t.Fatal("another console is relayed")
	}
	if GameSyncStarting("9.9.9.9", "mariokartds") || GameSyncTarget("9.9.9.9") != "" {
		t.Fatal("armed by another game")
	}
	if !GameSyncStarting("9.9.9.9", "syachi2ds") || GameSyncTarget("9.9.9.9") == "" {
		t.Fatal("not armed by Black/White's availability check")
	}
	// Each relayed connection keeps it open, up to the limit.
	for range 9 {
		now = now.Add(90 * time.Second)
		if GameSyncTarget("1.2.3.4") == "" {
			t.Fatal("closed while in use")
		}
	}
	now = now.Add(100 * time.Second)
	if GameSyncTarget("1.2.3.4") != "" {
		t.Fatal("open past the limit")
	}
	ExpectGameSync("1.2.3.4", "IRAE", "svcloc")
	now = now.Add(gameSyncWindow + time.Second)
	if GameSyncTarget("1.2.3.4") != "" {
		t.Fatal("open after the window")
	}
}
