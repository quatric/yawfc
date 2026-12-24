//go:build integration

package tests

// Integration test for the level data the browser player fetches.
// Needs the local Postgres from config.xml:  WWFC_SAKE_TEST=1 go test -tags integration -run TestMvDKLevelData -v ./tests

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"wwfc/api"
	"wwfc/sake"
)

func TestMvDKLevelData(t *testing.T) {
	if testing.Short() || os.Getenv("WWFC_SAKE_TEST") == "" {
		t.Skip("set WWFC_SAKE_TEST=1 with the local Postgres running")
	}

	sake.StartServer(false)
	defer sake.Shutdown()
	sakeMux := http.NewServeMux()
	sake.RegisterHandlers(sakeMux)
	sakeSrv := httptest.NewServer(sakeMux)
	defer sakeSrv.Close()

	api.StartServer(false)
	defer api.Shutdown()
	apiMux := http.NewServeMux()
	api.RegisterHandlers(apiMux)
	apiSrv := httptest.NewServer(apiMux)
	defer apiSrv.Close()

	file := []byte("a March of the Minis level file")
	if err := os.MkdirAll("mvdk-files", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("mvdk-files/4242424", file, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove("mvdk-files/4242424")
	blob := bytes.Repeat([]byte{7}, 2000)

	const owner = 7171
	motm := sakeClient{t, sakeSrv.URL, "mmvdkds", "d8Wm37"}
	mlm := sakeClient{t, sakeSrv.URL, "playgroundds", "o6JWLk"}
	var created []func()
	defer func() { // before the servers close
		for _, remove := range created {
			remove()
		}
	}()
	add := func(c sakeClient, fields ...string) int {
		id := c.create(owner, "tblMapInfo", fields...)
		created = append(created, func() {
			c.call(owner, "DeleteRecord", fmt.Sprintf("<tableid>tblMapInfo</tableid><recordid>%d</recordid>", id))
		})
		return id
	}
	motmLevel := add(motm, field("mapid", "intValue", "4242424"), field("map_name", "unicodeStringValue", "file"))
	mlmLevel := add(mlm, field("map_data", "binaryDataValue", base64.StdEncoding.EncodeToString(blob)), field("map_name", "unicodeStringValue", "field"))
	hidden := add(mlm, field("map_data", "binaryDataValue", base64.StdEncoding.EncodeToString(blob)), field("private", "byteValue", "1"))

	get := func(game string, id int) (int, []byte) {
		res, err := http.Get(fmt.Sprintf("%s/api/level/data?game=%s&id=%d", apiSrv.URL, game, id))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, body
	}

	for _, c := range []struct {
		game   string
		id     int
		status int
		data   []byte
	}{
		{"march-of-the-minis", motmLevel, http.StatusOK, file},
		{"mini-land-mayhem", mlmLevel, http.StatusOK, blob},
		{"mini-land-mayhem", hidden, http.StatusNotFound, nil},
		{"march-of-the-minis", mlmLevel, http.StatusNotFound, nil},
		{"minis-march-again", motmLevel, http.StatusNotFound, nil},
		{"nope", motmLevel, http.StatusBadRequest, nil},
		{"mini-land-mayhem", -1, http.StatusBadRequest, nil},
	} {
		status, body := get(c.game, c.id)
		if status != c.status || (c.data != nil && !bytes.Equal(body, c.data)) {
			t.Errorf("%s %d: got status %d and %d bytes, want status %d", c.game, c.id, status, len(body), c.status)
		}
	}
}
