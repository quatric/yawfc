package main

import (
	"os"
	"testing"
)

// Needs a PostgreSQL database whose "pmdungeon" schema may be dropped.
func TestRecordLayer(t *testing.T) {
	dsn := os.Getenv("PMD_TEST_DSN")
	if dsn == "" {
		t.Skip("PMD_TEST_DSN not set")
	}
	if err := openDB(dsn); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP SCHEMA IF EXISTS pmdungeon CASCADE"); err != nil {
		t.Fatal(err)
	}
	if err := initDB(); err != nil {
		t.Fatal(err)
	}
	c := Conn{}
	r := Profile.New()
	r["pid"], r["team"], r["game"] = int64(7), "Rescue", int64(gameSky) // Profile.game defaults to "" but is an integer column
	if n := c.Insert(Ins{Profile, r}); n != 1 {
		t.Fatalf("insert: %d rows", n)
	}
	r["team"] = "Renamed"
	if n := c.Update(Profile, []Rec{r}); n != 1 {
		t.Fatalf("update: %d rows", n)
	}
	got := c.First(Profile, KV{"pid", int64(7)})
	if got == nil || got.S("team") != "Renamed" {
		t.Fatalf("read back: %v", got)
	}
	tr := TeamData.New()
	tr["tid"], tr["pid"] = int64(1), int64(7)
	c.Insert(Ins{TeamData, tr})
	if g := c.First(TeamData, KV{"tid", int64(1)}); g == nil || len(g.B("pkmn")) != 256 {
		t.Fatalf("blob round trip: %v", g)
	}
	if n := c.Delete(Profile, KV{"pid", int64(7)}); n != 1 || c.Count(Profile) != 0 {
		t.Fatalf("delete: %d", n)
	}
}
