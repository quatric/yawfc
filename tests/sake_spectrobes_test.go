//go:build integration

package tests

// Spectrobes: Origins (spectro2wii): one PlayInfo record per player, ranked by a stage's dig time, with screenshots
// uploaded as files and attached afterwards by an update.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestSpectrobes -v ./tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"wwfc/sake"
)

func TestSpectrobesPlayInfo(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}
	sake.StartServer(false)
	mux := http.NewServeMux()
	sake.RegisterHandlers(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(sake.Shutdown)
	t.Cleanup(srv.Close)

	c := sakeClient{t, srv.URL, "spectro2wii", "KgKm2x"}
	mk := func(owner uint32, nick string, dig int) int {
		id := c.create(owner, "PlayInfo", field("NICKNAME", "unicodeStringValue", nick), field("DIG_TIME_S003", "intValue", fmt.Sprint(dig)))
		t.Cleanup(func() {
			c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>PlayInfo</tableid><recordid>%d</recordid>", id))
		})
		return id
	}
	slow, fast := mk(7101, "SLOW", 900), mk(7202, "FAST", 120)
	mk(7303, "NONE", 0)

	out := c.call(7404, "SearchForRecords", "<tableid>PlayInfo</tableid><filter>DIG_TIME_S003 &gt; 0 AND DIG_TIME_S003 &lt; 5000</filter><sort>DIG_TIME_S003</sort><max>10</max>"+
		"<fields><string>recordid</string><string>NICKNAME</string><string>DIG_TIME_S003</string></fields>")
	if ids := firstIDs(out); len(ids) != 2 || !before(ids, fast, slow) {
		t.Errorf("dig time ranking should be [%d %d], got %v: %s", fast, slow, ids, out)
	}

	const b = "Qr4G823s23d---<<><><<<>--7d118e0536"
	body := "--" + b + "\r\nContent-Disposition: form-data; name=\"data\"; filename=\"screen_shot_00.jpg\"\r\n\r\nJPEG\r\n--" + b + "--\r\n"
	req, _ := http.NewRequest("POST", srv.URL+"/SakeFileServer/upload.aspx?gameid=2497&pid=7202", strings.NewReader(body))
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+b)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	fileID := resp.Header.Get("Sake-File-Id")
	if fileID == "" {
		t.Fatalf("upload gave no file id: %v", resp.Header)
	}
	t.Cleanup(func() {
		os.Remove("mvdk-files/" + fileID)
		os.Remove("mvdk-files/" + fileID + ".meta")
	})
	c.call(7202, "UpdateRecord", fmt.Sprintf("<tableid>PlayInfo</tableid><recordid>%d</recordid><values>%s</values>", fast, field("screen_shot_00", "intValue", fileID)))
	out = c.call(7404, "GetSpecificRecords", fmt.Sprintf("<tableid>PlayInfo</tableid><recordids><int>%d</int></recordids>", fast)+
		"<fields><string>screen_shot_00</string><string>screen_shot_00.name</string><string>screen_shot_00.size</string></fields>")
	expect(t, "screenshot", out, ">Success<", "<value>"+fileID+"</value>", "<value>screen_shot_00.jpg</value>", "<value>4</value>")
}
