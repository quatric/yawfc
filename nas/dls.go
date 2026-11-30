package nas

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"wwfc/logging"
)

// DLS1 is served by Wiimmfi's server, which only answers on its own vhost:
// a DS/Wii sends Host: dls1.nintendowifi.net, which 404s there, so rewrite it.
var dlsUpstream = &httputil.ReverseProxy{
	Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(&url.URL{Scheme: "http", Host: "services.billy.wales"})
		r.Out.Host = "dls1.wiimmfi.de"
	},
	ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
		logging.Error(getModuleName(r), "DLS1 upstream error:", err)
		replyHTTPError(w, http.StatusBadGateway, "502 Bad Gateway")
	},
}

func handleDownloadEndpoint(w http.ResponseWriter, r *http.Request) {
	logging.Info(getModuleName(r), "Proxying DLS1", r.Method, r.URL.Path, "to services.billy.wales")
	dlsUpstream.ServeHTTP(w, r)
}
