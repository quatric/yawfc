//go:build integration

package tests

// Integration test for the Sake operations used by the Mario vs. Donkey Kong games.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestSakeOps -v ./tests

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"wwfc/common"
	"wwfc/sake"
)

type sakeClient struct {
	t      *testing.T
	url    string
	game   string
	secret string
}

func (c sakeClient) call(profile uint32, action, inner string) string {
	c.t.Helper()
	ticket := common.GPCMLoginTicket{ProfileID: profile}.Marshal(c.game)
	body := fmt.Sprintf(`<?xml version="1.0"?><soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>`+
		`<%[1]s xmlns="http://gamespy.net/sake"><gameid>%[2]d</gameid><secretKey>%[3]s</secretKey><loginTicket>%[4]s</loginTicket>%[5]s</%[1]s>`+
		`</soap:Body></soap:Envelope>`, action, common.GetGameIDOrPanic(c.game), c.secret, ticket, inner)

	req, _ := http.NewRequest("POST", c.url+"/SakeStorageServer/StorageServer.asmx", strings.NewReader(body))
	req.Header.Set("SOAPAction", `"http://gamespy.net/sake/`+action+`"`)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return string(out)
}

func field(name, tag, value string) string {
	return fmt.Sprintf(`<RecordField><name>%s</name><value><%s><value>%s</value></%s></value></RecordField>`, name, tag, value, tag)
}

func (c sakeClient) create(profile uint32, table string, fields ...string) int {
	c.t.Helper()
	out := c.call(profile, "CreateRecord", "<tableid>"+table+"</tableid><values>"+strings.Join(fields, "")+"</values>")
	m := regexp.MustCompile(`<recordid>(\d+)</recordid>`).FindStringSubmatch(out)
	if m == nil || !strings.Contains(out, ">Success<") {
		c.t.Fatalf("create in %s failed: %s", table, out)
	}
	id, _ := strconv.Atoi(m[1])
	return id
}

func expect(t *testing.T, label, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s: missing %q in %s", label, w, got)
		}
	}
}

func TestSakeOps(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}

	sake.StartServer(false)
	defer sake.Shutdown()
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	const alice, bob = 4242, 5252
	mv := sakeClient{t, srv.URL, "mmvdkds", "d8Wm37"}

	// tblPlayerInfo is limited to one record per owner.
	a := mv.create(alice, "tblPlayerInfo", field("nintendo_name", "asciiStringValue", "alpha"), field("level", "intValue", "5"))
	b := mv.create(bob, "tblPlayerInfo", field("nintendo_name", "asciiStringValue", "beta"), field("level", "intValue", "9"))
	defer mv.call(alice, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", a))
	defer mv.call(bob, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", b))

	// MvDK2 players get a tblPlayerInfo record provisioned on first GetMyRecords.
	const carol = 6262
	out0 := mv.call(carol, "GetMyRecords", "<tableid>tblPlayerInfo</tableid><fields><string>player_name</string><string>map1</string></fields>")
	expect(t, "auto-provision", out0, ">Success<", "<value>0</value>")

	fields := "<fields><string>nintendo_name</string><string>level</string></fields>"

	out := mv.call(alice, "SearchForRecords", "<tableid>tblPlayerInfo</tableid>"+fields+"<sort>level desc</sort><max>10</max>")
	expect(t, "search", out, ">Success<", "alpha", "beta")
	if strings.Index(out, "beta") > strings.Index(out, "alpha") {
		t.Errorf("'level desc' should list beta (9) before alpha (5): %s", out)
	}
	out = mv.call(alice, "SearchForRecords", "<tableid>tblPlayerInfo</tableid>"+fields+"<sort>nintendo_name</sort>")
	if strings.Index(out, "alpha") > strings.Index(out, "beta") {
		t.Errorf("string sort should list alpha before beta: %s", out)
	}

	out = mv.call(alice, "GetSpecificRecords", fmt.Sprintf("<tableid>tblPlayerInfo</tableid>%s<recordids><int>%d</int></recordids>", fields, a))
	expect(t, "specific", out, ">Success<", "alpha")
	if strings.Contains(out, "beta") {
		t.Errorf("GetSpecificRecords returned an unrequested record: %s", out)
	}

	out = mv.call(alice, "GetRandomRecords", "<tableid>tblPlayerInfo</tableid>"+fields+"<max>10</max>")
	expect(t, "random", out, ">Success<", "alpha", "beta")
	out = mv.call(alice, "GetRandomRecords", "<tableid>tblPlayerInfo</tableid>"+fields+"<max>1</max>")
	if strings.Count(out, "<ArrayOfRecordValue>") > 1 || strings.Contains(out, "alpha") && strings.Contains(out, "beta") {
		t.Errorf("max=1 should return at most one record: %s", out)
	}

	out = mv.call(alice, "GetRecordCount", "<tableid>tblPlayerInfo</tableid>")
	if m := regexp.MustCompile(`<count>(\d+)</count>`).FindStringSubmatch(out); m == nil || m[1] < "2" {
		t.Errorf("count should be >= 2: %s", out)
	}

	out = mv.call(alice, "GetRecordLimit", "<tableid>tblPlayerInfo</tableid>")
	expect(t, "limit", out, ">Success<", "<limitPerOwner>1</limitPerOwner>", "<numOwned>1</numOwned>")

	// Only the owner may delete.
	out = mv.call(bob, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", a))
	expect(t, "delete by non-owner", out, ">NotOwned<")
	out = mv.call(alice, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", a))
	expect(t, "delete by owner", out, ">Success<")
	out = mv.call(alice, "DeleteRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid>", a))
	expect(t, "delete twice", out, ">RecordNotFound<")

	// Seeded Nintendo levels (tools/seed_mvdk2.py) must be searchable the way the game does it.
	out = mv.call(alice, "SearchForRecords", "<tableid>tblNintendoMap</tableid><fields><string>nintendo_name</string><string>mapid</string><string>fileid</string><string>create_time</string></fields><filter>mapid &gt; -1</filter><sort>mapid desc</sort><max>8</max>")
	expect(t, "nintendo list", out, ">Success<", "<value>1006</value>", "dateAndTimeValue")

	// tblNintendoMap is backend-owned: players can neither create nor rate in it.
	out = mv.call(alice, "CreateRecord", "<tableid>tblNintendoMap</tableid><values>"+field("nintendo_name", "asciiStringValue", "x")+"</values>")
	expect(t, "create in curated table", out, ">NoPermission<")
	out = mv.call(alice, "RateRecord", fmt.Sprintf("<tableid>tblPlayerInfo</tableid><recordid>%d</recordid><rating>3</rating>", b))
	expect(t, "rate non-rateable", out, ">NotRateable<")

	// Ratings on a rateable table (Mic Channel's userinfo is the only RateableYes definition).
	mic := sakeClient{t, srv.URL, "micchannelwii", "wkvBfX"}
	r := mic.create(alice, "userinfo", field("wiiid", "int64Value", "1"), field("username", "binaryDataValue", "QQ=="), field("friendkey", "int64Value", "2"))
	defer mic.call(alice, "DeleteRecord", fmt.Sprintf("<tableid>userinfo</tableid><recordid>%d</recordid>", r))
	rate := fmt.Sprintf("<tableid>userinfo</tableid><recordid>%d</recordid><rating>4</rating>", r)
	out = mic.call(bob, "RateRecord", rate)
	expect(t, "rate", out, ">Success<", "<numRatings>1</numRatings>", "<averageRating>4</averageRating>")
	out = mic.call(bob, "RateRecord", rate)
	expect(t, "rate twice", out, ">AlreadyRated<")

	// Unsupported actions must not crash the handler.
	resp, err := http.Post(srv.URL+"/SakeStorageServer/StorageServer.asmx", "text/xml", strings.NewReader(
		`<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body><Bogus xmlns="http://gamespy.net/sake"/></soap:Body></soap:Envelope>`))
	if err == nil {
		resp.Body.Close()
	}
}
