package common

import (
	"encoding/xml"
	"os"
	"wwfc/logging"

	"github.com/linkdata/deadlock"
)

type Config struct {
	Username        string `xml:"username"`
	Password        string `xml:"password"`
	DatabaseAddress string `xml:"databaseAddress"`
	DatabaseName    string `xml:"databaseName"`

	DefaultAddress       string  `xml:"address"`
	GameSpyAddress       *string `xml:"gsAddress,omitempty"`
	NASAddress           *string `xml:"nasAddress,omitempty"`
	NASPort              string  `xml:"nasPort"`
	NASAddressHTTPS      *string `xml:"nasAddressHttps,omitempty"`
	NASPortHTTPS         string  `xml:"nasPortHttps"`
	PayloadServerAddress string  `xml:"payloadServerAddress"`

	FrontendAddress        string `xml:"frontendAddress"`
	FrontendBackendAddress string `xml:"frontendBackendAddress"`
	BackendAddress         string `xml:"backendAddress"`
	BackendFrontendAddress string `xml:"backendFrontendAddress"`

	EnableHTTPS           bool  `xml:"enableHttps"`
	EnableHTTPSExploitWii *bool `xml:"enableHttpsExploitWii,omitempty"`
	EnableHTTPSExploitDS  *bool `xml:"enableHttpsExploitDS,omitempty"`

	LogLevel  *int   `xml:"logLevel"`
	LogOutput string `xml:"logOutput"`

	CertPath      string `xml:"certPath"`
	KeyPath       string `xml:"keyPath"`
	CertPathWii   string `xml:"certDerPathWii"`
	KeyPathWii    string `xml:"keyPathWii"`
	CertPathDS    string `xml:"certDerPathDS"`
	WiiCertPathDS string `xml:"wiiCertDerPathDS"`
	KeyPathDS     string `xml:"keyPathDS"`

	// Extra SNI-selected certs served on the same real-TLS fallback path as CertPath/KeyPath above
	// (e.g. for secure.sake.gs.nintendowifi.net / secure2.sake.gs.nintendowifi.net). Host match is a
	// case-insensitive exact match against the ClientHello SNI. Empty = none configured.
	ExtraSNICerts []SNICertConfig `xml:"extraSNICert"`

	// Extra DS-exploit (SSLv3) listeners, each on its own bind address, with its own cert/key.
	// Needed because the SSLv3 exploit ClientHello carries no SNI: the only way to show a
	// different, exact-CN cert for a host like secure.sake.gs.nintendowifi.net (not covered by
	// the main listener's wildcard cert under a client's own hostname check) is a listener the
	// DNS for that host alone resolves to. Empty = none configured; the main DS-exploit listener
	// and its certDerPathDS/keyPathDS/wiiCertDerPathDS are unaffected either way.
	ExtraExploitDSCerts []ExploitDSCertConfig `xml:"extraExploitDSCert"`

	APISecret string `xml:"apiSecret"`

	// Sign-in for the Jam with the Band song site's /admin/ page. Leave blank to turn the page off.
	JWTBAdminUser     string `xml:"jwtbAdminUser"`
	JWTBAdminPassword string `xml:"jwtbAdminPassword"`

	// Optional secret authenticating the frontend/backend RPC channel.
	// Defaults to a value derived from the database credentials.
	RPCSecret string `xml:"rpcSecret"`

	AllowDefaultDolphinKeys     bool   `xml:"allowDefaultDolphinKeys"`
	AllowMultipleDeviceIDs      string `xml:"allowMultipleDeviceIDs"`
	AllowConnectWithoutDeviceID bool   `xml:"allowConnectWithoutDeviceID"`

	ServerName string `xml:"serverName,omitempty"`

	// Games served by another revival: their clients are passed through to that server.
	GameRoutes []GameRoute `xml:"gameRoutes>route"`
	// DNS server (e.g. Wiimmfi's) that any game with no route and no <localGames> prefix is sent to.
	// Empty keeps the old behaviour of serving every unrouted game here.
	FallbackDNS string `xml:"fallbackDNS"`
	// DNS server used instead of FallbackDNS for a DS game (its NAS login names the Nitro WiFi SDK). Wiimmfi's Wii DNS
	// puts a DS's availability check on a server that answers "service ended" (error 20110), so a DS needs its own.
	// Empty sends a DS to FallbackDNS like any other game.
	FallbackDNSDS string `xml:"fallbackDNSDS"`
	// Game code prefixes this server serves itself when FallbackDNS is set.
	LocalGames []string `xml:"localGames>game"`
	// Wii games (GameSpy game names) allowed to log in over plain DNS with no WWFC signature,
	// e.g. discs patched for Wiimmfi's hostnames.
	DNSGames []string `xml:"dnsGames>game"`
	// File this server lists consoles in whose DNS should send them straight to a game's own server for a minute or two
	// (a <route> with dnsdirect="true"). The DNS server reads it; empty turns the list off.
	DNSHintsFile string `xml:"dnsHintsFile"`

	EventReporting EventReportingConfig `xml:"eventReporting"`
	// Error and panic reporting to Sentry; off unless a DSN is set (or WWFC_SENTRY_DSN is in the environment).
	Sentry logging.SentryConfig `xml:"sentry"`

	// Quazal Rendez-Vous for Ubisoft's Rabbids Channel; off unless Host is set.
	Rendezvous RendezvousConfig `xml:"rendezvous"`

	// The Nintendo Video SpotPass server (package nintendovideo); off unless a data directory is set.
	NintendoVideo NintendoVideoConfig `xml:"nintendoVideo"`
}

type NintendoVideoConfig struct {
	// Directory holding content/, assets/, cache/ and state.json
	DataDir string `xml:"dataDir"`
	// File with the 32-hex-digit BOSS content key (or set NINTENDOVIDEO_BOSS_KEY)
	BossKeyFile string `xml:"bossKeyFile"`
	// Base URL the policylist gives the console for the task downloads (default https://video.mariocube.com)
	PublicURL string `xml:"publicURL"`
}

type RendezvousConfig struct {
	// Public address clients are sent to for the secure server (rgh-wii-sbx.ubisoft.com must resolve here).
	Host       string `xml:"host"`
	AuthPort   int    `xml:"authPort"`   // default 21005 (the game's LOB_Port)
	SecurePort int    `xml:"securePort"` // default 21006
	AccessKey  string `xml:"accessKey"`  // default M5Wruj2j (the game's sandbox key)
}

type SNICertConfig struct {
	Host     string `xml:"host"`
	CertPath string `xml:"certPath"`
	KeyPath  string `xml:"keyPath"`
}

// ExploitDSCertConfig is one extra DS-exploit (SSLv3) listener: Addr is a host:port to bind
// ("1.2.3.4:443"), and the three paths are in the same raw-DER/PEM formats as the main listener's
// certDerPathDS/keyPathDS/wiiCertDerPathDS.
type ExploitDSCertConfig struct {
	Addr           string `xml:"addr"`
	CertDerPath    string `xml:"certDerPath"`
	KeyPath        string `xml:"keyPath"`
	WiiCertDerPath string `xml:"wiiCertDerPath"`
}

type EventReportingConfig struct {
	LogToDatabase bool                    `xml:"logToDatabase"`
	Webhooks      []logging.WebhookConfig `xml:"discord>webhook"`
}

var (
	config       Config
	configLoaded bool
	cmutex       = deadlock.Mutex{}
)

func GetConfig() Config {
	cmutex.Lock()
	defer cmutex.Unlock()

	if configLoaded {
		return config
	}

	data, err := os.ReadFile("config.xml")
	if err != nil {
		panic(err)
	}

	config.AllowDefaultDolphinKeys = true
	config.AllowMultipleDeviceIDs = "never"
	config.AllowConnectWithoutDeviceID = false
	config.ServerName = "WiiLink"

	err = xml.Unmarshal(data, &config)
	if err != nil {
		panic(err)
	}

	if config.GameSpyAddress == nil {
		config.GameSpyAddress = &config.DefaultAddress
	}

	if config.NASAddress == nil {
		config.NASAddress = &config.DefaultAddress
	}

	if config.NASAddressHTTPS == nil {
		if config.NASAddress != nil {
			config.NASAddressHTTPS = config.NASAddress
		} else {
			config.NASAddressHTTPS = &config.DefaultAddress
		}
	}

	if config.EnableHTTPSExploitWii == nil {
		enable := true
		config.EnableHTTPSExploitWii = &enable
	}

	if config.EnableHTTPSExploitDS == nil {
		enable := true
		config.EnableHTTPSExploitDS = &enable
	}

	if config.LogLevel == nil {
		level := 4
		config.LogLevel = &level
	}

	if config.LogOutput == "" {
		config.LogOutput = "StdOutAndFile"
	}

	if config.FrontendAddress == "" {
		config.FrontendAddress = "127.0.0.1:29998"
	}

	if config.BackendAddress == "" {
		config.BackendAddress = "127.0.0.1:29999"
	}

	if config.FrontendBackendAddress == "" {
		config.FrontendBackendAddress = config.BackendAddress
	}

	if config.BackendFrontendAddress == "" {
		config.BackendFrontendAddress = config.FrontendAddress
	}

	if config.AllowMultipleDeviceIDs == "true" || config.AllowMultipleDeviceIDs == "yes" {
		config.AllowMultipleDeviceIDs = "always"
	} else if config.AllowMultipleDeviceIDs != "SameIPAddress" {
		config.AllowMultipleDeviceIDs = "never"
	}

	configLoaded = true

	return config
}

func (c Config) RegisterWebhooks() {
	for _, webhook := range c.EventReporting.Webhooks {
		webhook.RegisterWebhook()
	}
}
