package nas

import (
	"net/http"
	"strings"
)

// axing.nintendowifi.net: Animal Crossing: City Folk fetches its Nintendo letter from a path containing
// "forest_mail"; every such path gets axing/m.bin. Other files in axing/ are served as-is.
const axingDir = "axing"

var axingFiles = http.FileServer(http.Dir(axingDir))

func handleAxing(w http.ResponseWriter, r *http.Request) {
	if strings.Contains(r.URL.Path, "forest_mail") {
		r.URL.Path = "/m.bin"
	}
	axingFiles.ServeHTTP(w, r)
}
