//go:build integration

package tests

// Level lists, friend lookups, ratings and sorting for the three Mario vs. Donkey Kong games, using the
// filter and sort strings each game builds (from their ROMs and captured traffic).
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestMvDKLists -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"wwfc/sake"
)

// firstIDs returns the first intValue of every returned record (the recordid when it is the first field).
func firstIDs(out string) []int {
	var ids []int
	for _, m := range regexp.MustCompile(`<ArrayOfRecordValue><RecordValue><intValue><value>(-?\d+)</value>`).FindAllStringSubmatch(out, -1) {
		id, _ := strconv.Atoi(m[1])
		ids = append(ids, id)
	}
	return ids
}

func before(ids []int, a, b int) bool {
	i, j := slices.Index(ids, a), slices.Index(ids, b)
	return i >= 0 && j >= 0 && i < j
}

func TestMvDKLists(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	defer sake.Shutdown()
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	const alice, bob, carol = 7101, 7202, 7303
	del := func(c sakeClient, owner uint32, table string, id int) {
		c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>%s</tableid><recordid>%d</recordid>", table, id))
	}
	rate := func(c sakeClient, who uint32, table string, id, rating int) string {
		return c.call(who, "RateRecord", fmt.Sprintf("<tableid>%s</tableid><recordid>%d</recordid><rating>%d</rating>", table, id, rating))
	}

	t.Run("MinisMarchAgain", func(t *testing.T) {
		c := sakeClient{t, srv.URL, "mvsdk25ds", "ko7R42"}
		level := func(owner uint32, name, private string) int {
			id := c.create(owner, "tblMapInfo", field("mapid", "intValue", "1"), field("map_name", "unicodeStringValue", name),
				field("region", "byteValue", "1"), field("kit", "byteValue", "0"), field("private", "booleanValue", private))
			t.Cleanup(func() { del(c, owner, "tblMapInfo", id) })
			return id
		}
		a := level(alice, "alicemap", "0")
		bPriv := level(bob, "bobpriv", "1")
		b := level(bob, "bobpub", "0")

		const fields = "<fields><string>recordid</string><string>map_recordid</string><string>average_rating</string><string>my_rating</string></fields>"
		newest := fmt.Sprintf("<tableid>tblApproval</tableid><filter>(approval_flag &amp; 1 = 1) and (ownerid != %d) and (POWER(2, region - 1) &amp; 127 != 0)</filter><sort>recordid desc</sort><max>55</max>%s", carol, fields)
		ids := firstIDs(c.call(carol, "SearchForRecords", newest))
		if !slices.Contains(ids, a) || !slices.Contains(ids, b) || slices.Contains(ids, bPriv) {
			t.Errorf("public levels %d,%d (not private %d) expected, got %v", a, b, bPriv, ids)
		}
		if (a > b) != before(ids, a, b) {
			t.Errorf("recordid desc order wrong: %v", ids)
		}
		// The searcher's own levels are excluded the way the game asks.
		own := fmt.Sprintf("<tableid>tblApproval</tableid><filter>(approval_flag &amp; 1 = 1) and (ownerid != %d) and (POWER(2, region - 1) &amp; 127 != 0)</filter>%s", bob, fields)
		if ids := firstIDs(c.call(bob, "SearchForRecords", own)); slices.Contains(ids, b) {
			t.Errorf("ownerid != filter leaked own level: %v", ids)
		}

		expect(t, "rate a by carol", rate(c, carol, "tblApproval", a, 5), ">Success<", "<numRatings>1</numRatings>")
		expect(t, "rate a by bob", rate(c, bob, "tblApproval", a, 3), ">Success<", "<numRatings>2</numRatings>", "<averageRating>4</averageRating>")
		expect(t, "rate b by carol", rate(c, carol, "tblApproval", b, 1), ">Success<")
		expect(t, "rate twice", rate(c, carol, "tblApproval", a, 1), ">AlreadyRated<")

		top := fmt.Sprintf("<tableid>tblApproval</tableid><filter>(approval_flag &amp; 1 = 1) and (ownerid != %d) and (POWER(2, region - 1) &amp; 127 != 0) and (num_ratings &gt;= 1)</filter><sort>average_rating desc</sort><max>55</max>%s", carol, fields)
		out := c.call(carol, "SearchForRecords", top)
		if ids := firstIDs(out); !before(ids, a, b) {
			t.Errorf("average_rating desc should list %d (4.0) before %d (1.0): %v", a, b, ids)
		}
		expect(t, "my_rating", out, "<byteValue><value>5</value></byteValue>", "<byteValue><value>1</value></byteValue>")

		out = c.call(alice, "GetSpecificRecords", fmt.Sprintf("<tableid>tblMapInfo</tableid><recordids><int>%d</int></recordids><fields><string>recordid</string><string>num_ratings</string><string>average_rating</string><string>stat_fileid.downloads</string></fields>", a))
		expect(t, "level stats", out, "<intValue><value>2</value></intValue>", "<floatValue><value>4</value></floatValue>")

		// Friends: the game passes their profile ids as ownerids.
		out = c.call(carol, "SearchForRecords", fmt.Sprintf("<tableid>tblMapInfo</tableid><ownerids><int>%d</int></ownerids><fields><string>recordid</string><string>map_name</string></fields>", alice))
		if ids := firstIDs(out); !slices.Equal(ids, []int{a}) {
			t.Errorf("ownerids=[alice] should return only %d, got %v", a, ids)
		}
	})

	t.Run("MiniLandMayhem", func(t *testing.T) {
		c := sakeClient{t, srv.URL, "playgroundds", "o6JWLk"}
		for _, p := range []uint32{alice, bob} {
			id := c.create(p, "tblPlayerInfo", field("player_name", "unicodeStringValue", fmt.Sprint("p", p)))
			t.Cleanup(func() { del(c, p, "tblPlayerInfo", id) })
		}
		level := func(owner uint32) int {
			id := c.create(owner, "tblMapInfo", field("map_name", "unicodeStringValue", "m"), field("region", "byteValue", "1"),
				field("shape", "intValue", "0"), field("kit", "intValue", "0"))
			t.Cleanup(func() { del(c, owner, "tblMapInfo", id) })
			return id
		}
		a, b := level(alice), level(bob)

		// Reporting a level: the game's report row carries its own "tableid" column.
		rep := c.create(carol, "tblOffensiveMap", field("offensiveid", "intValue", fmt.Sprint(a)), field("tableid", "byteValue", "1"))
		t.Cleanup(func() { del(c, carol, "tblOffensiveMap", rep) })

		const fields = "<fields><string>recordid</string><string>author_name</string><string>average_rating</string><string>my_rating</string></fields>"
		list := "<tableid>tblJoinMapPlayerInfo</tableid><filter>(approval_flag &amp; 1 = 1) and (POWER(2, region - 1) &amp; 127 != 0) and (shape = 0) and (kit = 0)</filter><sort>recordid desc</sort>" + fields
		out := c.call(carol, "SearchForRecords", list)
		ids := firstIDs(out)
		if !slices.Contains(ids, a) || !slices.Contains(ids, b) || (a > b) != before(ids, a, b) {
			t.Errorf("newest list should hold %d and %d in recordid desc order: %v", a, b, ids)
		}
		expect(t, "author_name from tblPlayerInfo", out, fmt.Sprint("p", alice), fmt.Sprint("p", bob))

		expect(t, "rate via join view", rate(c, carol, "tblJoinMapPlayerInfo", b, 5), ">Success<", "<numRatings>1</numRatings>")
		expect(t, "rate map directly", rate(c, carol, "tblMapInfo", a, 2), ">Success<")
		top := "<tableid>tblJoinMapPlayerInfo</tableid><filter>(approval_flag &amp; 1 = 1) and (POWER(2, region - 1) &amp; 127 != 0) and (num_ratings &gt;= 1) and (shape = 0) and (kit = 0)</filter><sort>average_rating desc</sort>" + fields
		out = c.call(carol, "SearchForRecords", top)
		if ids := firstIDs(out); !before(ids, b, a) {
			t.Errorf("average_rating desc should list %d (5) before %d (2): %v", b, a, ids)
		}
		expect(t, "my_rating", out, "<byteValue><value>5</value></byteValue>", "<byteValue><value>2</value></byteValue>")

		// Friends: "(ownerid = %u or ownerid = %u)".
		out = c.call(carol, "SearchForRecords", fmt.Sprintf("<tableid>tblJoinMapPlayerInfo</tableid><filter>(ownerid = %d or ownerid = %d)</filter><sort>recordid desc</sort>%s", alice, 1, fields))
		if ids := firstIDs(out); !slices.Equal(ids, []int{a}) {
			t.Errorf("friend filter should return only %d, got %v", a, ids)
		}
	})

	t.Run("MarchOfTheMinis", func(t *testing.T) {
		c := sakeClient{t, srv.URL, "mmvdkds", "d8Wm37"}
		level := func(owner uint32) int {
			id := c.create(owner, "tblMapInfo", field("mapid", "intValue", "5"), field("map_name", "unicodeStringValue", "m"), field("crc", "intValue", "1"))
			t.Cleanup(func() { del(c, owner, "tblMapInfo", id) })
			return id
		}
		a, b := level(alice), level(bob)
		// Friends: "%s and (%s)" with "ownerid = %d" + " or ownerid = %d" per friend, sorted "%s desc".
		out := c.call(carol, "SearchForRecords", fmt.Sprintf("<tableid>tblMapInfo</tableid><filter>recordid &gt; -1 and (ownerid = %d or ownerid = %d)</filter><sort>recordid desc</sort><max>8</max><fields><string>recordid</string><string>ownerid</string><string>mapid</string><string>map_name</string></fields>", alice, bob))
		ids := firstIDs(out)
		if len(ids) != 2 || (a > b) != before(ids, a, b) {
			t.Errorf("friends' levels %d,%d in recordid desc order expected, got %v", a, b, ids)
		}
	})
}
