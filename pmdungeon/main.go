// pmdungeon serves the HTTP services of Pokémon Mystery Dungeon: Explorers and PMD: WiiWare
// (team trading, rescue mail, Wonder Mail, profile setup), plus the NAS login the games use. It
// is a Go port of irdkwia's Pelipper Test server in Wii mode; logins to GameSpy go through wwfc.
package main

import (
	"crypto/rand"
	"embed"
	"flag"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/getsentry/sentry-go"
	"golang.org/x/text/encoding/japanese"
)

//go:embed static seed.sql
var staticFS embed.FS

var serverAddr string

func main() {
	httpAddrs := flag.String("http", ":80", "comma-separated HTTP listen addresses")
	tlsAddr := flag.String("tls", "", "optional HTTPS listen address (e.g. :8686)")
	certFile := flag.String("cert", "cert/other/cert.pem", "TLS certificate for -tls")
	keyFile := flag.String("key", "cert/other/key.pem", "TLS key for -tls")
	dnsAddr := flag.String("dns", "", "optional DNS listen address (e.g. 10.0.0.2:53)")
	publicIP := flag.String("public", "", "public address the DNS server answers for pokewii.net names")
	dbURL := flag.String("db", os.Getenv("PMD_DATABASE_URL"), "PostgreSQL URL (postgres://user:pass@host/db); tables go in the pmdungeon schema")
	internalAddr := flag.String("internal", "127.0.0.1:8181", "address of the login lookup for wwfc; never expose it (empty disables)")
	flag.StringVar(&captureDir, "capture", "capture", "directory for request/response captures (empty disables)")
	flag.StringVar(&serverAddr, "server-addr", "", "address shown on the index page")
	flag.Parse()

	if dsn := os.Getenv("PMD_SENTRY_DSN"); dsn != "" {
		if err := initSentry(sentry.ClientOptions{Dsn: dsn}); err != nil {
			log.Print("sentry: ", err)
		}
		defer sentry.Flush(2 * time.Second)
	}
	if err := openDB(*dbURL); err != nil {
		log.Fatal(err)
	}
	if err := initDB(); err != nil {
		log.Fatal(err)
	}
	if captureDir != "" {
		if err := os.MkdirAll(captureDir, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	if *dnsAddr != "" {
		go func() { log.Fatal(serveDNS(*dnsAddr, *publicIP)) }()
	}
	handler := http.HandlerFunc(serveHTTP)
	newServer := func(addr string) *http.Server {
		return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	}
	if *tlsAddr != "" {
		go func() { log.Fatal(newServer(*tlsAddr).ListenAndServeTLS(*certFile, *keyFile)) }()
	}
	if *internalAddr != "" {
		internal := &http.Server{Addr: *internalAddr, Handler: internalHandler(), ReadHeaderTimeout: 15 * time.Second}
		go func() { log.Fatal(internal.ListenAndServe()) }()
	}
	addrs := strings.Split(*httpAddrs, ",")
	for _, a := range addrs[1:] {
		go func() { log.Fatal(listenAndServe(newServer(a))) }()
	}
	log.Printf("pmdungeon listening on %s", *httpAddrs)
	log.Fatal(listenAndServe(newServer(addrs[0])))
}

// initDB creates the tables and dungeon names on an empty database.
func initDB() error {
	if _, err := db.Exec("CREATE SCHEMA IF NOT EXISTS pmdungeon"); err != nil {
		return err
	}
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'pmdungeon'").Scan(&n); err != nil || n > 0 {
		return err
	}
	seed, _ := staticFS.ReadFile("seed.sql")
	log.Print("Initialising empty database")
	_, err := db.Exec(string(seed))
	return err
}

func reportError(r *http.Request, msg string) {
	if r != nil {
		log.Printf("%s %s from %s: %s", r.Method, r.RequestURI, r.RemoteAddr, msg)
	} else {
		log.Print(msg)
	}
	hub := sentry.CurrentHub().Clone()
	if r != nil {
		// Not SetRequest: the query holds the player's ID, e-mail or Discord name and mail text.
		path, _ := requestPath(r)
		hub.Scope().SetTag("method", r.Method)
		hub.Scope().SetTag("path", path)
	}
	hub.CaptureMessage(msg)
}

func cryptoRandN(n uint64) uint64 {
	v, err := rand.Int(rand.Reader, new(big.Int).SetUint64(n))
	if err != nil {
		panic(err)
	}
	return v.Uint64()
}

// decodeCodec is bytes.decode(codec) for the encodings DWC profanity checks send.
func decodeCodec(codec string, b []byte) string {
	switch strings.NewReplacer("-", "", "_", "", " ", "").Replace(strings.ToLower(codec)) {
	case "utf16be":
		return utf16Decode(b, true)
	case "utf16le":
		return utf16Decode(b, false)
	case "utf16", "u16":
		if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
			return utf16Decode(b[2:], true)
		}
		if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
			b = b[2:]
		}
		return utf16Decode(b, false)
	case "utf8", "u8", "utf":
		if !utf8.Valid(b) {
			abort("'utf-8' codec can't decode")
		}
		return string(b)
	case "ascii", "usascii", "646":
		return asciiDecode(b)
	case "latin1", "latin", "l1", "iso88591", "8859", "cp819":
		rs := make([]rune, len(b))
		for i, c := range b {
			rs[i] = rune(c)
		}
		return string(rs)
	case "shiftjis", "sjis", "sjis2004", "cp932", "ms932", "mskanji":
		return string(must(japanese.ShiftJIS.NewDecoder().Bytes(b)))
	}
	abort("unknown encoding: " + codec)
	return ""
}

// serveDNS is dnsserver.py: answers every A query with the public address for pokewii.net
// service names and 8.8.8.8 for anything else.
func serveDNS(addr, public string) error {
	resolver := map[string]string{}
	for _, h := range []string{"conntest", "nas", "naswii", "gamestats.gs", "gamestats2.gs", "gpcm.gs", "gpsp.gs",
		baseGame + ".available.gs", baseGame + ".master.gs", baseGame + ".master.natneg1.gs", baseGame + ".master.natneg2.gs",
		baseGame + ".master.natneg3.gs", baseGame + ".master.ms1.gs", baseGame + ".master.ms2.gs", baseGame + ".master.ms3.gs", baseGame} {
		resolver[h+".pokewii.net"] = public
	}
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	log.Print("Starting DNS server on ", addr)
	buf := make([]byte, 4096)
	for {
		n, from, err := pc.ReadFrom(buf)
		if err != nil {
			return err
		}
		if resp := dnsAnswer(buf[:n], resolver); resp != nil {
			_, _ = pc.WriteTo(resp, from)
		}
	}
}

func dnsAnswer(rq []byte, resolver map[string]string) []byte {
	off := 13
	var name []byte
	for ; off < len(rq) && rq[off] != 0; off++ {
		c := rq[off]
		if c <= 0x20 {
			c = '.'
		}
		if c >= 0x80 {
			return nil
		}
		name = append(name, c)
	}
	qEnd := off + 5 // null terminator + QTYPE (2) + QCLASS (2)
	if len(rq) < 12 || qEnd > len(rq) {
		return nil
	}
	ip := net.ParseIP(resolver[string(name)]).To4()
	if ip == nil {
		ip = net.IPv4(8, 8, 8, 8).To4()
	}
	out := append([]byte{}, rq[:qEnd]...)
	copy(out[2:4], []byte{0x85, 0x80})
	copy(out[6:12], []byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x00})
	out = append(out, 0xc0, 0x0c, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x20, 0x00, 0x04)
	return append(out, ip...)
}
