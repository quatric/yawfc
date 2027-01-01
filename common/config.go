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
	// (e.g. for gold.gameloft.com). Host match is a
	// case-insensitive exact match against the ClientHello SNI. Empty = none configured.
	ExtraSNICerts []SNICertConfig `xml:"extraSNICert"`

	APISecret string `xml:"apiSecret"`

	// Sign-in for the Jam with the Band song site's /admin/ page. Leave blank to turn the page off.
	JWTBAdminUser     string `xml:"jwtbAdminUser"`
	JWTBAdminPassword string `xml:"jwtbAdminPassword"`

	// The Wii Music song site. Number and password are a WiiLink mail account; without them the site gets no mail.
	// The webhook is told about each new song. Leave the admin sign-in blank to turn /admin/ off.
	WiiMusicNumber        string `xml:"wiimusicNumber"`
	WiiMusicPassword      string `xml:"wiimusicPassword"`
	WiiMusicWebhook       string `xml:"wiimusicWebhook"`
	WiiMusicAdminUser     string `xml:"wiimusicAdminUser"`
	WiiMusicAdminPassword string `xml:"wiimusicAdminPassword"`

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
	// Pokémon Mystery Dungeon: Adventure Squad's game services (pmdungeon/).
	PMDungeon PMDungeonConfig `xml:"pmdungeon"`

	PokemonGTS PokemonGTSConfig `xml:"pokemonGTS"`

	// The Global Link that Pokemon Black/White Game Sync is relayed to (common/gamesync.go); empty leaves it off.
	GameSyncUpstream string `xml:"gameSyncUpstream"`

	// "log" accepts any answer to the matchmaking challenge and only logs the wrong ones.
	QR2ChallengeCheck string `xml:"qr2ChallengeCheck"`

	// The Nintendo Video SpotPass server (package nintendovideo); off unless a data directory is set.
	NintendoVideo NintendoVideoConfig `xml:"nintendoVideo"`

	// The match relay for NATNEG (natneg/relay.go); off unless PublicIP is set.
	NATNEGRelay NATNEGRelayConfig `xml:"natnegRelay"`
}

// NATNEGRelayConfig sets up the UDP forwarder that can stand between the two consoles of a match. It is read once at
// start. Which games and players use it is in SettingsFile, which is read again whenever it changes.
type NATNEGRelayConfig struct {
	// The server's public IPv4 address as the consoles reach it. Empty leaves the relay off.
	PublicIP string `xml:"publicIP"`
	// Address to listen on; 0.0.0.0 when left out. Set it to the address given to the consoles if the server has several.
	Bind string `xml:"bind"`
	// UDP port range of the relay, open in the firewall; 30000 to 31999 when left out.
	PortLow  int `xml:"portLow"`
	PortHigh int `xml:"portHigh"`
	// Limits: pairs in total (2000), per player (8) and per public IP (16) when left out.
	MaxPairs          int `xml:"maxPairs"`
	MaxPairsPerPlayer int `xml:"maxPairsPerPlayer"`
	MaxPairsPerIP     int `xml:"maxPairsPerIP"`
	// File with the per-game modes and the test profile IDs; natneg_relay.xml when left out. A missing or broken file
	// means every match goes directly.
	SettingsFile string `xml:"settingsFile"`
}

type NintendoVideoConfig struct {
	// Directory holding content/, assets/, cache/ and state.json
	DataDir string `xml:"dataDir"`
	// File with the 32-hex-digit BOSS content key (or set NINTENDOVIDEO_BOSS_KEY)
	BossKeyFile string `xml:"bossKeyFile"`
	// Base URL the policylist gives the console for the task downloads (default https://video.mariocube.com)
	PublicURL string `xml:"publicURL"`
}

// PokemonGTSConfig relays the Generation IV Pokemon GTS to another server and sends trade notices (pkmngts).
type PokemonGTSConfig struct {
	// Where the GTS is, such as "http://192.0.2.1". Empty leaves the relay off.
	Upstream string `xml:"upstream"`
	// A DNS server to look the upstream's name up with, for a GTS that is reached by one revival's DNS. Empty
	// uses this machine's own.
	DNS string `xml:"dns"`
	// How often to look for trades; 15 when left out.
	PollMinutes int `xml:"pollMinutes"`
}

type PMDungeonConfig struct {
	// The games ask for port 81 (naswii.pokewii.net:81), so the NAS listens there too. Empty means 81; 0 disables.
	Port string `xml:"port"`
	// Public address: shown on the index page, and requests naming it as their host are PMD's.
	ServerAddress string `xml:"serverAddress"`
	// Directory for request/response captures; empty disables them.
	CaptureDir string `xml:"captureDir"`
	// Optional resolver for *.pokewii.net, answering with PublicIP.
	DNSAddress string `xml:"dnsAddress"`
	PublicIP   string `xml:"publicIP"`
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

	if config.Password == "password" {
		panic("config.xml still has the example database password; set a password of your own")
	}

	configLoaded = true

	return config
}

func (c Config) RegisterWebhooks() {
	for _, webhook := range c.EventReporting.Webhooks {
		webhook.RegisterWebhook()
	}
}
