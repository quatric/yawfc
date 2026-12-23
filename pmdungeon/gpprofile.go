package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// internalHandler serves the lookups wwfc needs. It gets its own listener: behind l4front every request on the
// public port arrives from a private address, so an address check there cannot tell wwfc from a stranger.
func internalHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/internal/gpprofile", func(w http.ResponseWriter, r *http.Request) {
		serveGPProfile(w, r, r.URL.RawQuery)
	})
	return mux
}

// serveGPProfile lets wwfc's GPCM check a login token that this server issued. The reply holds the login
// challenge, so only loopback and private addresses may ask.
func serveGPProfile(w http.ResponseWriter, r *http.Request, rawq string) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); ip == nil || !ip.IsPrivate() && !ip.IsLoopback() {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	q, _ := url.ParseQuery(rawq)
	token := q.Get("token")
	var p Rec
	if token != "" {
		p = Conn{}.First(GlobalProfile, KV{"token", token})
	}
	if p == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	s := func(k string) string {
		if v, ok := p[k].(string); ok {
			return v
		}
		return ""
	}
	out, _ := json.Marshal(map[string]string{
		"challenge": s("challenge"), "gbsr": s("gbsr"), "uniquenick": s("uniquenick"), "email": s("email"),
		"firstname": s("firstname"), "lastname": s("lastname"),
		"userid": fmt.Sprint(p["userid"]), "profileid": fmt.Sprint(p["profileid"]),
	})
	writeBody(w, "application/json", out)
}
