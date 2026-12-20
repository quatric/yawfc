package common

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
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
	loginTicketKey   = generateRandom(16)
	loginTicketMagic = generateRandom(4)
	loginTicketMAC   = generateRandom(32)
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
	loginTicketMagic = derive("wwfc gpcm login ticket magic")[:4]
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
	Magic     [4]byte
}

// A ticket is a random IV, one AES-CBC block of GPCMLoginTicket, and a truncated HMAC-SHA256 over both (encrypt then
// MAC). The MAC is checked before decryption, so a forged or altered ticket never reaches the plaintext parser.
const (
	gpcmLoginTicketBodySize = 2 * aes.BlockSize // IV + one block of plaintext
	gpcmLoginTicketTagSize  = 16
	gpcmLoginTicketSize     = gpcmLoginTicketBodySize + gpcmLoginTicketTagSize
)

func ticketTag(body []byte) []byte {
	m := hmac.New(sha256.New, loginTicketMAC)
	m.Write(body)
	return m.Sum(nil)[:gpcmLoginTicketTagSize]
}

func (t GPCMLoginTicket) Marshal() string {
	t.IssueTime = uint64(time.Now().UTC().Unix())
	copy(t.Magic[:], loginTicketMagic)

	var buf bytes.Buffer
	ShouldNotError(binary.Write(&buf, binary.LittleEndian, t))

	body := make([]byte, gpcmLoginTicketBodySize)
	iv := body[:aes.BlockSize]
	_, err := rand.Read(iv)
	ShouldNotError(err)

	block, err := aes.NewCipher(loginTicketKey)
	ShouldNotError(err)
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(body[aes.BlockSize:], buf.Bytes())

	out := append(body, ticketTag(body)...)
	return base64.StdEncoding.EncodeToString(out)
}

func (t *GPCMLoginTicket) Unmarshal(ticket string) error {
	blob, err := base64.StdEncoding.DecodeString(ticket)
	if err != nil {
		return err
	}

	if len(blob) != gpcmLoginTicketSize {
		return ErrTokenLength
	}

	body := blob[:gpcmLoginTicketBodySize]
	if !hmac.Equal(blob[gpcmLoginTicketBodySize:], ticketTag(body)) {
		return ErrTokenMagic
	}

	plain := make([]byte, aes.BlockSize)
	block, err := aes.NewCipher(loginTicketKey)
	ShouldNotError(err)
	cipher.NewCBCDecrypter(block, body[:aes.BlockSize]).CryptBlocks(plain, body[aes.BlockSize:])

	reader := bytes.NewReader(plain)
	if err := binary.Read(reader, binary.LittleEndian, t); err != nil {
		return err
	}

	if !bytes.Equal(t.Magic[:], loginTicketMagic) {
		return ErrTokenMagic
	}

	currentTime := time.Now().UTC()
	issueTime := time.Unix(int64(t.IssueTime), 0)
	if issueTime.Before(currentTime.Add(-48*time.Hour)) || issueTime.After(currentTime) {
		return ErrTokenExpired
	}

	return nil
}
