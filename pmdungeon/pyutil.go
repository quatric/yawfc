package pmdungeon

// Helpers that reproduce the Python standard library behaviour the original server relied on
// (parse_qs, b64decode, int(), html.escape, slicing), so responses stay byte-for-byte identical.

import (
	"encoding/base64"
	"errors"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// abort mirrors an unhandled Python exception in a request handler: the connection is closed
// without a response.
type abortError struct{ msg string }

func (e abortError) Error() string { return e.msg }

func abort(msg string) { panic(abortError{msg}) }

func must[T any](v T, err error) T {
	if err != nil {
		abort(err.Error())
	}
	return v
}

// parseQS is urllib.parse.parse_qs with default arguments: '&'-separated, blank values and
// pairs without '=' dropped, '+' as space, lenient %-decoding, UTF-8 with replacement.
func parseQS(qs string) map[string][]string {
	out := map[string][]string{}
	for _, pair := range strings.Split(qs, "&") {
		k, v, ok := strings.Cut(pair, "=")
		if !ok || v == "" {
			continue
		}
		k, v = unquotePlus(k), unquotePlus(v)
		out[k] = append(out[k], v)
	}
	return out
}

func unquotePlus(s string) string {
	s = strings.ReplaceAll(s, "+", " ")
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			n, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b = append(b, byte(n))
			i += 2
			continue
		}
		b = append(b, s[i])
	}
	return strings.ToValidUTF8(string(b), "�")
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// pyB64Decode is base64.b64decode(s) (non-validating): characters outside the alphabet are
// skipped and decoding stops once enough '=' padding has been seen.
func pyB64Decode(s string) ([]byte, error) {
	const alpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out []byte
	quad, left, pads := 0, 0, 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '=' {
			pads++
			if quad >= 2 && quad+pads >= 4 {
				return out, nil
			}
			continue
		}
		v := strings.IndexByte(alpha, c)
		if v < 0 {
			continue
		}
		pads = 0
		switch quad {
		case 0:
			left = v
		case 1:
			out = append(out, byte(left<<2|v>>4))
			left = v & 0xf
		case 2:
			out = append(out, byte(left<<4|v>>2))
			left = v & 0x3
		case 3:
			out = append(out, byte(left<<6|v))
		}
		quad = (quad + 1) % 4
	}
	if quad != 0 {
		return nil, errors.New("Incorrect padding") //nolint:staticcheck // Python's own wording
	}
	return out, nil
}

// dwcB64 encodes like b64encode(...).translate({"+": "-", "/": "_", "=": "*"}).
func dwcB64(b []byte) string {
	return strings.NewReplacer("+", "-", "/", "_", "=", "*").Replace(base64.StdEncoding.EncodeToString(b))
}

// pyInt parses like Python's int(str): surrounding whitespace, a sign and single '_' between
// digits are allowed. Values outside int64 are rejected (the column is a bigint).
func pyInt(s string) (int64, error) {
	s = strings.TrimFunc(s, unicode.IsSpace)
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" || s[0] == '_' || s[len(s)-1] == '_' || strings.Contains(s, "__") {
		return 0, errors.New("invalid literal for int()")
	}
	s = strings.ReplaceAll(s, "_", "")
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errors.New("invalid literal for int()")
		}
	}
	n, ok := new(big.Int).SetString(s, 10)
	if neg {
		n.Neg(n)
	}
	if !ok || !n.IsInt64() {
		return 0, errors.New("Python int too large to convert to bigint") //nolint:staticcheck // Python's own wording
	}
	return n.Int64(), nil
}

// sl is Python slicing b[i:j] (clamped, never panics).
func sl(b []byte, i, j int) []byte {
	i, j = min(i, len(b)), min(j, len(b))
	if j < i {
		j = i
	}
	return b[i:j]
}

// beU is int.from_bytes(b, "big") for up to 8 bytes.
func beU(b []byte) uint64 {
	var n uint64
	for _, c := range b {
		n = n<<8 | uint64(c)
	}
	return n
}

// beS is int.from_bytes(b, "big", signed=True) for up to 8 bytes.
func beS(b []byte) int64 {
	n := beU(b)
	if len(b) > 0 && len(b) < 8 && b[0]&0x80 != 0 {
		return int64(n) - int64(1)<<(8*len(b))
	}
	return int64(n)
}

func leU(b []byte) uint64 {
	var n uint64
	for i := len(b) - 1; i >= 0; i-- {
		n = n<<8 | uint64(b[i])
	}
	return n
}

// toInt64 rejects values a bigint cannot hold (Python raises OverflowError there).
func toInt64(u uint64) int64 {
	if u > 1<<63-1 {
		abort("Python int too large to convert to bigint")
	}
	return int64(u)
}

// putBE is n.to_bytes(l, "big"); like Python it fails when n does not fit.
func putBE(n int64, l int, signed bool) []byte {
	if !signed && (n < 0 || (l < 8 && n >= 1<<(8*l))) {
		abort("int too big to convert")
	}
	if signed && l < 8 && (n >= 1<<(8*l-1) || n < -(1<<(8*l-1))) {
		abort("int too big to convert")
	}
	b := make([]byte, l)
	u := uint64(n)
	for i := l - 1; i >= 0; i-- {
		b[i] = byte(u)
		u >>= 8
	}
	return b
}

// splice is Python slice assignment buf[i:j] = v, which grows or shrinks buf when len(v) != j-i.
func splice(buf []byte, i, j int, v []byte) []byte {
	i, j = min(i, len(buf)), min(j, len(buf))
	out := make([]byte, 0, len(buf)-(j-i)+len(v))
	out = append(out, buf[:i]...)
	out = append(out, v...)
	return append(out, buf[j:]...)
}

func utf16Encode(s string, bigEndian bool) []byte {
	units := utf16.Encode([]rune(s))
	b := make([]byte, 0, 2*len(units))
	for _, u := range units {
		if bigEndian {
			b = append(b, byte(u>>8), byte(u))
		} else {
			b = append(b, byte(u), byte(u>>8))
		}
	}
	return b
}

// utf16Decode is bytes.decode("utf-16-be"/"utf-16-le") in strict mode.
func utf16Decode(b []byte, bigEndian bool) string {
	if len(b)%2 != 0 {
		abort("utf-16 truncated data")
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		if bigEndian {
			units[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		} else {
			units[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
		}
	}
	for i := 0; i < len(units); i++ {
		switch u := units[i]; {
		case u >= 0xD800 && u < 0xDC00:
			if i+1 >= len(units) || units[i+1] < 0xDC00 || units[i+1] >= 0xE000 {
				abort("utf-16 illegal surrogate")
			}
			i++
		case u >= 0xDC00 && u < 0xE000:
			abort("utf-16 illegal surrogate")
		}
	}
	return string(utf16.Decode(units))
}

func asciiDecode(b []byte) string {
	for _, c := range b {
		if c >= 0x80 {
			abort("'ascii' codec can't decode byte")
		}
	}
	return string(b)
}

// pyLen is len(str): code points.
func pyLen(s string) int { return utf8.RuneCountInString(s) }

// htmlEscape is html.escape(s, quote=True).
var htmlEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;").Replace

// pyFormat is str.format(**params) for templates that only use plain {name} fields.
func pyFormat(tmpl string, params map[string]string) string {
	pairs := []string{"{{", "{", "}}", "}"}
	for k, v := range params {
		pairs = append(pairs, "{"+k+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(tmpl)
}

// Randomness and time. With PMD_DETERMINISTIC=<seed> both are fixed, matching the patched
// Python reference used by the differential test harness (pmdungeon/harness).
var (
	rngMu    sync.Mutex
	rngState uint64
	rngFixed = os.Getenv("PMD_DETERMINISTIC") != ""
	fixedNow = time.Unix(1700000000, 0)
)

func init() {
	if rngFixed {
		rngState, _ = strconv.ParseUint(os.Getenv("PMD_DETERMINISTIC"), 10, 64)
	}
}

// randrange returns an int in [0, n) like random.randrange(n).
func randrange(n uint64) uint64 {
	rngMu.Lock()
	defer rngMu.Unlock()
	if !rngFixed {
		return cryptoRandN(n)
	}
	rngState = rngState*6364136223846793005 + 1442695040888963407
	return rngState % n
}

const tokenPool = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randToken(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = tokenPool[randrange(uint64(len(tokenPool)))]
	}
	return string(b)
}

func now() time.Time {
	if rngFixed {
		return fixedNow
	}
	return time.Now()
}

func statusOnly(w http.ResponseWriter, code int) { w.WriteHeader(code) }
