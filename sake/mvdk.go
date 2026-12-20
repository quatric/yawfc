package sake

import (
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"wwfc/database"
	"wwfc/logging"
)

func defaultMvDKPlayerInfo(gameID int, owner int32) database.SakeRecord {
	f := map[string]database.SakeField{
		"player_name":               {Type: database.SakeFieldTypeUnicodeString},
		"allowed_pids":              {Type: database.SakeFieldTypeAsciiString},
		"nintendowifi_dot_com_love": {Type: database.SakeFieldTypeInt, Value: "0"},
		"sp_stats":                  {Type: database.SakeFieldTypeInt, Value: "0"},
	}
	for _, n := range []string{"map1", "map2", "map3", "map4", "map5", "map6", "map7", "map8"} {
		f[n] = database.SakeField{Type: database.SakeFieldTypeInt, Value: "0"}
	}
	return database.SakeRecord{GameId: gameID, OwnerId: owner, TableId: "tblPlayerInfo", Fields: f}
}

// File store for MvDK level files: mvdk-files/<fileid>. shortcut: local disk, move to the DB if the server is ever multi-node.
const mvdkFileDir = "mvdk-files"

func handleMvDKFileDownload(moduleName string, w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.URL.Query().Get("fileid"), 10, 32)
	if err != nil {
		w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultMissingParameter))
		return
	}
	data, err := os.ReadFile(filepath.Join(mvdkFileDir, strconv.FormatUint(id, 10)))
	if err != nil {
		logging.Warn(moduleName, "File", id, "not found")
		w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultFileNotFound))
		return
	}
	logging.Info(moduleName, "Serving file", id, "(", len(data), "bytes )")
	w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultSuccess))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func handleMvDKFileUpload(moduleName string, w http.ResponseWriter, r *http.Request) {
	// GameSpy ghttp sends an unquoted boundary with '<' '>' ("Qr4G823s23d---<<><><<<>--7d118e0536"),
	// which mime.ParseMediaType (and so ParseMultipartForm) rejects, so take the boundary verbatim.
	_, boundary, _ := strings.Cut(r.Header.Get("Content-Type"), "boundary=")
	boundary, _, _ = strings.Cut(boundary, ";")
	boundary = strings.Trim(strings.TrimSpace(boundary), `"`)
	var data []byte
	var fileName string
	if boundary != "" {
		mr := multipart.NewReader(io.LimitReader(r.Body, 2<<20), boundary)
		for {
			p, err := mr.NextPart()
			if err != nil {
				break
			}
			if p.FileName() != "" {
				fileName = p.FileName()
				data, _ = io.ReadAll(io.LimitReader(p, 1<<20))
				break
			}
		}
	}
	if len(data) == 0 {
		logging.Warn(moduleName, "Upload has no file part; Content-Type:", r.Header.Get("Content-Type"))
		w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultMissingParameter))
		return
	}
	id := rand.Int31()
	if os.MkdirAll(mvdkFileDir, 0o755) != nil || os.WriteFile(filepath.Join(mvdkFileDir, strconv.Itoa(int(id))), data, 0o644) != nil {
		w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultServerError))
		return
	}
	// The client later searches by the file's name and size ("playfile.name"), so keep them beside the file.
	_ = os.WriteFile(filepath.Join(mvdkFileDir, strconv.Itoa(int(id))+".meta"), []byte(fileName+"\n"+strconv.Itoa(len(data))), 0o644)
	logging.Info(moduleName, "Stored file", id, "(", len(data), "bytes )")
	w.Header().Set(SakeFileResultHeader, strconv.Itoa(SakeFileResultSuccess))
	w.Header().Set("Sake-File-Id", strconv.Itoa(int(id)))
}

// addFileAttributes sets "<field>.name" and "<field>.size" on a record from the stored file its int field points to.
func addFileAttributes(fields map[string]database.SakeField, field string) {
	f, ok := fields[field]
	if !ok {
		return
	}
	id, err := strconv.ParseUint(strings.TrimSpace(f.Value), 10, 64)
	if err != nil {
		return
	}
	meta, err := os.ReadFile(filepath.Join(mvdkFileDir, strconv.FormatUint(id, 10)+".meta"))
	if err != nil {
		return
	}
	name, size, _ := strings.Cut(string(meta), "\n")
	fields[field+".name"] = database.SakeField{Type: database.SakeFieldTypeAsciiString, Value: name}
	fields[field+".size"] = database.SakeField{Type: database.SakeFieldTypeInt, Value: size}
}

// addGameFileAttributes adds the name and size attributes of the file fields a game searches or reads by.
func addGameFileAttributes(game string, fields map[string]database.SakeField) {
	switch game {
	case "gokuidsi":
		addFileAttributes(fields, "playfile")
	case "spectro2wii":
		for i := 0; i < 10; i++ {
			addFileAttributes(fields, fmt.Sprintf("screen_shot_%02d", i))
		}
	}
}
