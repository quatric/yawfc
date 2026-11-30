//go:build integration

// The sake package loads game_list.tsv at init, so run from the repo root:
//   go test -tags integration -c -o sake.test ./sake && ./sake.test

package sake

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Body and header exactly as GameSpy ghttp (MLM overlay 5) builds them: unquoted boundary with '<' '>'.
func TestMvDKFileUploadGhttpBoundary(t *testing.T) {
	t.Chdir(t.TempDir())
	const b = "Qr4G823s23d---<<><><<<>--7d118e0536"
	body := "--" + b + "\r\nContent-Disposition: form-data; name=\"data\"; filename=\"level.bin\"\r\n\r\nLEVELDATA\r\n--" + b + "--\r\n"
	r := httptest.NewRequest("POST", "/SakeFileServer/upload.aspx?gameid=2999&pid=1", strings.NewReader(body))
	r.Header.Set("Content-Type", "multipart/form-data; boundary="+b)
	w := httptest.NewRecorder()

	handleMvDKFileUpload("test", w, r)

	if got := w.Header().Get(SakeFileResultHeader); got != "0" {
		t.Fatalf("Sake-File-Result = %q, want 0", got)
	}
	id := w.Header().Get("Sake-File-Id")
	data, err := os.ReadFile(filepath.Join(mvdkFileDir, id))
	if err != nil || string(data) != "LEVELDATA" {
		t.Fatalf("stored file %q = %q, %v", id, data, err)
	}
}
