package common

import (
	"bytes"
	"crypto/aes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"time"
)

func generateRandom(n int) []byte {
	key := make([]byte, n)

	read, err := rand.Read(key)
	if err != nil {
		panic(err)
	}

	if read != n {
		panic("short rand.Read()")
	}

	return key
}

var (
	// Per-process key for the NAS auth token tag. Tokens do not survive a restart.
	authTokenMACKey = generateRandom(32)

	// Until SetLoginTicketSecret is called (at start-up), these are random per process. Once it is, they are derived
	// from a persisted secret so that GPCM login tickets stay valid across restarts.
	loginTicketKey = generateRandom(16)
	loginTicketMAC = generateRandom(32)
)

// SetLoginTicketSecret derives the GPCM login ticket keys from a persisted secret, so tickets issued before a restart
// remain valid for their 48-hour lifetime. The secret must be at least 32 bytes.
func SetLoginTicketSecret(secret []byte) error {
	if len(secret) < 32 {
		return errors.New("login ticket secret is too short")
	}

	derive := func(label string) []byte {
		m := hmac.New(sha256.New, secret)
		m.Write([]byte(label))
		return m.Sum(nil)
	}

	loginTicketKey = derive("wwfc gpcm login ticket encryption")[:16]
	loginTicketMAC = derive("wwfc gpcm login ticket mac")
	return nil
}

var (
	ErrTokenMagic   = errors.New("invalid auth token or login ticket magic")
	ErrTokenExpired = errors.New("auth token or login ticket expired")
	ErrTokenLength  = errors.New("invalid auth token or login ticket length")
)

type NASAuthToken struct {
	UserID            uint64
	ConsoleFriendCode uint64
	Region            byte
	Lang              byte
	UnitCode          byte
	GameCode          [4]byte
	GsbrCode          [16]byte
	Challenge         [8]byte
	InGameScreenName  [64]byte
	Magic             [8]byte
}

var nasAuthTokenSize = binary.Size(NASAuthToken{})

// authTokenTag authenticates every field before Magic. Without it a client
// could rewrite any field of a token it holds.
func authTokenTag(body []byte) []byte {
	m := hmac.New(sha256.New, authTokenMACKey)
	m.Write(body)
	return m.Sum(nil)[:len(NASAuthToken{}.Magic)]
}

func (t NASAuthToken) Marshal() string {
	var buf bytes.Buffer
	ShouldNotError(binary.Write(&buf, binary.LittleEndian, t))

	raw := buf.Bytes()
	copy(raw[len(raw)-len(t.Magic):], authTokenTag(raw[:len(raw)-len(t.Magic)]))

	return "WLNAS" + Base64DwcEncoding.EncodeToString(raw)
}

func (t *NASAuthToken) Unmarshal(data string) error {
	if !strings.HasPrefix(data, "WLNAS") {
		return ErrTokenLength
	}

	blob, err := Base64DwcEncoding.DecodeString(data[5:])
	if err != nil {
		return err
	}

	if len(blob) != nasAuthTokenSize {
		return ErrTokenLength
	}

	reader := bytes.NewReader(blob)
	if err := binary.Read(reader, binary.LittleEndian, t); err != nil {
		return err
	}

	bodyLen := binary.Size(*t) - len(t.Magic)
	if !hmac.Equal(t.Magic[:], authTokenTag(blob[:bodyLen])) {
		return ErrTokenMagic
	}

	return nil
}

type GPCMLoginTicket struct {
	IssueTime uint64
	ProfileID uint32
}

// The ticket must stay exactly one AES block (16 bytes, 24 base64 characters): DS and Wii clients keep the ticket in a
// fixed buffer and send back only its first 24 characters, so anything longer reaches sake truncated (error 4xx59).
// Layout of the block before encryption: issue time (uint32, seconds), profile ID (uint32), then a 64-bit tag that is
// HMAC-SHA256 of those eight bytes. AES maps the whole block, so any altered bit decrypts to an unrelated block and
// fails the tag check (forgery chance 2^-64).
const gpcmLoginTicketSize = aes.BlockSize

// The tag also covers the secret key of the game the ticket was issued to, so that it only opens that game's
// storage. Titles that share a key (regions and versions of one game) share storage.
func ticketTag(fields []byte, gameKey string) []byte {
	m := hmac.New(sha256.New, loginTicketMAC)
	m.Write(fields)
	m.Write([]byte(gameKey))
	return m.Sum(nil)[:aes.BlockSize-8]
}

func (t GPCMLoginTicket) Marshal(gameName string) string {
	plain := make([]byte, aes.BlockSize)
	binary.LittleEndian.PutUint32(plain[0:4], uint32(time.Now().UTC().Unix()))
	binary.LittleEndian.PutUint32(plain[4:8], t.ProfileID)
	copy(plain[8:], ticketTag(plain[:8], ticketGameKey(gameName)))

	block, err := aes.NewCipher(loginTicketKey)
	ShouldNotError(err)
	out := make([]byte, aes.BlockSize)
	block.Encrypt(out, plain)

	return base64.StdEncoding.EncodeToString(out)
}

func ticketGameKey(gameName string) string {
	if info := GetGameInfoByName(gameName); info != nil {
		return info.SecretKey
	}
	return ""
}

// Tickets issued before this moment are not bound to a game. They have all expired 48 hours after it.
var unboundTicketCutoff = time.Date(2026, 12, 28, 19, 0, 0, 0, time.UTC)

// Unmarshal checks a ticket presented for the game named gameName.
func (t *GPCMLoginTicket) Unmarshal(ticket string, gameName string) error {
	blob, err := base64.StdEncoding.DecodeString(ticket)
	if err != nil {
		return err
	}

	if len(blob) != gpcmLoginTicketSize {
		return ErrTokenLength
	}

	block, err := aes.NewCipher(loginTicketKey)
	ShouldNotError(err)
	plain := make([]byte, aes.BlockSize)
	block.Decrypt(plain, blob)

	bound := hmac.Equal(plain[8:], ticketTag(plain[:8], ticketGameKey(gameName)))
	unbound := hmac.Equal(plain[8:], ticketTag(plain[:8], "")) &&
		time.Unix(int64(binary.LittleEndian.Uint32(plain[0:4])), 0).Before(unboundTicketCutoff)
	if !bound && !unbound {
		return ErrTokenMagic
	}

	t.IssueTime = uint64(binary.LittleEndian.Uint32(plain[0:4]))
	t.ProfileID = binary.LittleEndian.Uint32(plain[4:8])

	currentTime := time.Now().UTC()
	issueTime := time.Unix(int64(t.IssueTime), 0)
	if issueTime.Before(currentTime.Add(-48*time.Hour)) || issueTime.After(currentTime) {
		return ErrTokenExpired
	}

	return nil
}
