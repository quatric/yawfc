package nas

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"wwfc/api"
	"wwfc/blastworks"
	"wwfc/boomblox"
	"wwfc/common"
	"wwfc/gameloft"
	"wwfc/gamestats"
	"wwfc/jwtb"
	"wwfc/logging"
	"wwfc/moto"
	"wwfc/nintendovideo"
	"wwfc/pkmngts"
	"wwfc/pmdungeon"
	"wwfc/race"
	"wwfc/rv"
	"wwfc/sake"
	"wwfc/wdbctl"
	"wwfc/wiimusic"
	"wwfc/wus"

	"github.com/logrusorgru/aurora/v3"
)

var (
	serverName                   string
	server, tlsServer, pmdServer *http.Server
	payloadServerAddress         string
)

var (
	authMux      = http.NewServeMux()
	dlsMux       = http.NewServeMux()
	sakeMux      = http.NewServeMux()
	gamestatsMux = http.NewServeMux()
	raceMux      = http.NewServeMux()
)

var devSakePath = regexp.MustCompile(`^/[^/]+(/Sake(?:Storage|File)Server/.*)$`)

var hostMuxes = map[*regexp.Regexp]http.Handler{
	regexp.MustCompile(`^(nas|naswii)\.`):                                authMux,
	regexp.MustCompile(`^dls1\.`):                                        dlsMux,
	regexp.MustCompile(`^jwtb\.`):                                        jwtb.Handler(),     // the Jam with the Band song site
	regexp.MustCompile(`^wiimusic\.`):                                    wiimusic.Handler(), // the Wii Music song site
	regexp.MustCompile(`^wf001\.wifi\.square-enix\.com(:\d+)?$`):         dlsMux,             // Dragon Quest IX's own DLS1 host
	regexp.MustCompile(`^nwcs\.(wapp\.wii\.com|wii\.rc24\.xyz)(:\d+)?$`): http.HandlerFunc(handleNWCS),
	regexp.MustCompile(`^wus\.(wapp\.wii\.com|wii\.rc24\.xyz)(:\d+)?$`):  http.HandlerFunc(wus.Handler),
	regexp.MustCompile(`^www\.nintendo\.co\.jp(:\d+)?$`):                 http.HandlerFunc(handleAxing),
	regexp.MustCompile(`^axing\.nintendowifi\.net(:\d+)?$`):              http.HandlerFunc(handleAxing),
	regexp.MustCompile(`^gs1\.motoheroz\.com(:\d+)?$`):                   http.HandlerFunc(moto.Handler),
	nintendovideo.HostRe:                                                 http.HandlerFunc(nintendovideo.Handler), // Nintendo Video (3DS SpotPass)
	wdbctl.HostRe:                                                        http.HandlerFunc(wdbctl.Handler),        // Nintendo Zone Wireless Distribution Box (DS card)
	regexp.MustCompile(`^bbxserver\.ea\.com(:\d+)?$`):                    http.HandlerFunc(boomblox.Handler),
	regexp.MustCompile(`^gold\.gameloft\.com(:\d+)?$`):                   http.HandlerFunc(gameloft.Handler),
	regexp.MustCompile(`^blastworksdepot\.com(:\d+)?$`):                  http.HandlerFunc(blastworks.Handler),
	regexp.MustCompile(`^onlineconfigservice\.ubi\.com(:\d+)?$`):         http.HandlerFunc(rv.HandleOnlineConfig),
	mkcHostRe: http.HandlerFunc(handleMarioKartChannel),
	regexp.MustCompile(`(\.|^)gamestats2?\.(gs\.|gamespy\.com$)`): gamestatsMux,
	regexp.MustCompile(`(\.|^)sake\.(gs\.|gamespy\.com$)`):        sakeMux,
	regexp.MustCompile(`(\.|^)race\.(gs\.|gamespy\.com$)`):        raceMux,
}

func StartServer(reload bool) {
	// Get config
	config := common.GetConfig()
	serverName = config.ServerName
	address := *config.NASAddress + ":" + config.NASPort
	payloadServerAddress = config.PayloadServerAddress

	gameloft.BadWord = IsBadWord
	gameloft.Start(config)
	blastworks.Start(config)
	boomblox.Start(config)
	moto.Start(config)
	pmdungeon.Start(config)
	pkmngts.Start(config, pmdungeon.SendMail)
	common.SetGameSync(config.GameSyncUpstream)
	nintendovideo.Start(config)
	wiimusic.Start(config)

	err := CacheProfanityFile()
	if err != nil {
		logging.Info("NAS", err)
	}

	server = &http.Server{
		Addr:        address,
		Handler:     http.HandlerFunc(handleRequest),
		IdleTimeout: 20 * time.Second,
		ReadTimeout: 10 * time.Second,

		MaxHeaderBytes: maxNASHeaderBytes,
	}

	authMux.HandleFunc("/ac", handleAuthAccountEndpoint)
	authMux.HandleFunc("/pr", handleAuthProfanityEndpoint)

	dlsMux.HandleFunc("/download", handleDownloadEndpoint)

	if payloadServerAddress != "" {
		// Forward the request to the payload server
		authMux.HandleFunc("/payload", forwardPayloadRequest)
		authMux.HandleFunc("/payload/", forwardPayloadRequest)
	} else {
		authMux.HandleFunc("/payload", handlePayloadRequest)
	}

	for i := 0; i <= 9; i++ {
		authMux.HandleFunc("/w"+strconv.Itoa(i), downloadStage1)
	}

	authMux.HandleFunc("/nastest.jsp", handleNASTest)

	http.HandleFunc("GET conntest.nintendowifi.net/", handleConnectionTest)

	api.RegisterHandlers(http.DefaultServeMux)
	sake.RegisterHandlers(sakeMux)
	race.RegisterHandlers(raceMux)
	gamestatsMux.HandleFunc("/", gamestats.HandleWebRequest)

	http.HandleFunc("/", handleUnknown)
	authMux.HandleFunc("/", handleUnknown)
	sakeMux.HandleFunc("/", handleUnknown)
	raceMux.HandleFunc("/", handleUnknown)

	go listenAndServe()
	pmdServer = nil
	if addr := pmdAddress(*config.NASAddress, config.PMDungeon.Port, config.NASPort); addr != "" {
		pmdServer = &http.Server{Addr: addr, Handler: server.Handler, MaxHeaderBytes: maxNASHeaderBytes, IdleTimeout: server.IdleTimeout, ReadTimeout: server.ReadTimeout}
		go listenAndServePMD(pmdServer)
	}
	if config.EnableHTTPS {
		tlsServer = &http.Server{
			Addr:        *config.NASAddressHTTPS + ":" + config.NASPortHTTPS,
			Handler:     server.Handler,
			IdleTimeout: server.IdleTimeout,
			ReadTimeout: server.ReadTimeout,

			MaxHeaderBytes: maxNASHeaderBytes,
		}

		go func() {
			setupTLS(config)
			listenAndServeTLS()
		}()
	}
}

func Shutdown() {
	pkmngts.Stop()

	ctx, release := context.WithTimeout(context.Background(), 10*time.Second)
	defer release()

	if server != nil {
		if err := server.Shutdown(ctx); err != nil {
			logging.Error("NAS", "Error on HTTP shutdown:", err)
		}
	}
	if pmdServer != nil {
		if err := pmdServer.Shutdown(ctx); err != nil {
			logging.Error("NAS", "Error on port 81 HTTP shutdown:", err)
		}
	}
	if tlsServer != nil {
		if err := tlsServer.Shutdown(ctx); err != nil {
			logging.Error("NAS", "Error on HTTPS shutdown:", err)
		}
	}
}

const maxNASHeaderBytes = 32 << 10

var requestRate = common.NewRateLimiter(30, 300)

func handleRequest(w http.ResponseWriter, r *http.Request) {
	// A connection serves several requests: drop the write limit of the one before. Test recorders have none.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})

	if !requestRate.Allow(r.RemoteAddr) {
		replyHTTPError(w, http.StatusTooManyRequests, "429 Too Many Requests")
		return
	}

	// PMD's hosts include naswii.pokewii.net, so this comes before the NAS muxes, and before per-game routing: a game
	// patched to ask for these hosts is ours whatever its client is pinned to.
	if pmdungeon.MatchHost(r.Host) {
		if r.URL.Path == "/ac" {
			// Its GPCM login comes here too, so a pin left by another game must not carry it away.
			ip := pinIP(r)
			common.SetClientUpstream(ip, "")
			common.SetClientHost(ip, "")
		}
		pmdungeon.Handler.ServeHTTP(w, r)
		return
	}

	// The Pokemon GTS relay, when configured, takes its requests whatever the client is pinned to.
	if pkmngts.Match(r) {
		pkmngts.Handler(w, r)
		return
	}

	if forwardRoutedGame(w, r) {
		return
	}

	// Check for host-specific muxes
	for regex, mux := range hostMuxes {
		if regex.MatchString(r.Host) {
			mux.ServeHTTP(w, r)
			return
		}
	}

	// Fallback for ROMs patched to use a raw IP instead of a hostname (emulator testing): route by path.
	// A ROM patched to "http://IP/%s/SakeStorageServer/..." keeps the gamename argument; strip that segment.
	if m := devSakePath.FindStringSubmatch(r.URL.Path); m != nil {
		r.URL.Path = m[1]
	}

	switch {
	case strings.HasPrefix(r.URL.Path, "/SakeStorageServer/"), strings.HasPrefix(r.URL.Path, "/SakeFileServer/"):
		sakeMux.ServeHTTP(w, r)
		return
	case r.URL.Path == "/ac" || r.URL.Path == "/pr":
		authMux.ServeHTTP(w, r)
		return
	case r.Method == http.MethodGet && r.URL.Path == "/":
		handleConnectionTest(w, r) // patched conntest URL
		return
	case nintendovideo.Enabled() && nintendovideo.MatchesPath(r):
		nintendovideo.Handler(w, r) // a console that reached us by address or an unlisted name
		return
	}

	http.DefaultServeMux.ServeHTTP(w, r)
}

func getModuleName(r *http.Request) string {
	if common.IsInternalIP(r.RemoteAddr) && r.Header.Get("X-Forwarded-For") != "" {
		return "NAS:" + r.Header.Get("X-Forwarded-For") + "*"
	}
	return "NAS:" + r.RemoteAddr
}

func replyHTTPError(w http.ResponseWriter, errorCode int, errorString string) {
	response := "<html>\n" +
		"<head><title>" + errorString + "</title></head>\n" +
		"<body>\n" +
		"<center><h1>" + errorString + "</h1></center>\n" +
		"<hr><center>" + serverName + "</center>\n" +
		"</body>\n" +
		"</html>\n"

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Connection", "close")
	w.Header().Set("Server", "Nintendo")
	w.WriteHeader(errorCode)
	_, _ = w.Write([]byte(response))
}

var lastUnknownLog atomic.Int64

func handleUnknown(w http.ResponseWriter, r *http.Request) {
	// Log at most once a second so a fuzzer can't flood the log
	if now := time.Now().UnixNano(); now-lastUnknownLog.Load() > int64(time.Second) {
		lastUnknownLog.Store(now)
		logUnknown(r)
	}
	replyHTTPError(w, http.StatusNotFound, "404 Not Found")
}

func logUnknown(r *http.Request) {
	logging.Info(getModuleName(r), "Unknown request:", aurora.Yellow(r.Method), aurora.Cyan(r.Host+r.URL.Path))
}

func handleNASTest(w http.ResponseWriter, r *http.Request) {
	response := "" +
		"<html>\n" +
		"<body>\n" +
		"</br>AuthServer is up</br> \n" +
		"\n" +
		"</body>\n" +
		"</html>\n"

	w.Header().Set("Content-Type", "text/html;charset=ISO-8859-1")
	w.Header().Set("Content-Length", strconv.Itoa(len(response)))
	w.Header().Set("Connection", "close")
	w.Header().Set("NODE", "authserver-service.authserver.svc.cluster.local")
	w.Header().Set("Server", "Nintendo")

	w.WriteHeader(200)
	_, _ = w.Write([]byte(response))
}
