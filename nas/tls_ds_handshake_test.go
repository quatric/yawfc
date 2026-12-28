package nas

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	"crypto/rc4"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"hash"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"wwfc/common"
	"wwfc/logging"
)

// The client side below follows the SSL 3.0 specification (RFC 6101) on its own, without the server's helpers.

func ssl3Pad(b byte, n int) []byte { return bytes.Repeat([]byte{b}, n) }

func ssl3Sum(h hash.Hash, parts ...[]byte) []byte {
	h.Reset()
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)
}

func ssl3Expand(secret, r1, r2 []byte, n int) []byte {
	var out []byte
	for i := 1; len(out) < n; i++ {
		label := bytes.Repeat([]byte{byte('A' + i - 1)}, i)
		out = append(out, ssl3Sum(md5.New(), secret, ssl3Sum(sha1.New(), label, secret, r1, r2))...)
	}
	return out[:n]
}

func ssl3Finished(sender string, master, transcript []byte) []byte {
	m := ssl3Sum(md5.New(), master, ssl3Pad(0x5c, 48), ssl3Sum(md5.New(), transcript, []byte(sender), master, ssl3Pad(0x36, 48)))
	s := ssl3Sum(sha1.New(), master, ssl3Pad(0x5c, 40), ssl3Sum(sha1.New(), transcript, []byte(sender), master, ssl3Pad(0x36, 40)))
	return append(m, s...)
}

func ssl3MAC(secret, data []byte, kind byte) []byte {
	return ssl3RecordMAC(secret, data, kind, 0)
}

func ssl3MACAt(secret, data []byte, seq uint64) []byte {
	return ssl3RecordMAC(secret, data, 0x17, seq)
}

func ssl3RecordMAC(secret, data []byte, kind byte, seq uint64) []byte {
	head := []byte{kind, byte(len(data) >> 8), byte(len(data))}
	inner := ssl3Sum(md5.New(), secret, ssl3Pad(0x36, 48), binary.BigEndian.AppendUint64(nil, seq), head, data)
	return ssl3Sum(md5.New(), secret, ssl3Pad(0x5c, 48), inner)
}

// dsClientHandshake runs a DS handshake against handleDSSSLHandshake and returns what the server logged.
func dsClientHandshake(t *testing.T, key *rsa.PrivateKey, tamper bool) string {
	t.Helper()

	var logged bytes.Buffer
	log.SetOutput(&logged)
	logging.SetLevel(4)
	defer func() {
		log.SetOutput(os.Stderr)
		logging.SetLevel(0)
	}()

	client, server := net.Pipe()
	defer client.Close()
	deadline := time.Now().Add(10 * time.Second)
	_ = client.SetDeadline(deadline)
	_ = server.SetDeadline(deadline)

	done := make(chan error, 1)
	go func() {
		// The listener has already read the prefix by the time the handshake runs.
		_, err := io.ReadFull(server, make([]byte, len(dsClientHelloPrefix)))
		if err == nil {
			_, _, _, _, err = handleDSSSLHandshake("test", server)
		}
		_ = server.Close()
		done <- err
	}()

	clientRandom := make([]byte, 32)
	_, _ = rand.Read(clientRandom)
	hello := append(bytes.Clone(dsClientHelloPrefix), clientRandom...)
	hello = append(hello, 0x00, 0x00, 0x04, 0x00, 0x04, 0x00, 0x05, 0x01, 0x00)
	if _, err := client.Write(hello); err != nil {
		t.Fatal(err)
	}
	transcript := bytes.Clone(hello[5:])

	readRecord := func() []byte {
		head := make([]byte, 5)
		if _, err := io.ReadFull(client, head); err != nil {
			t.Fatal("read record:", err)
		}
		body := make([]byte, int(head[3])<<8|int(head[4]))
		if _, err := io.ReadFull(client, body); err != nil {
			t.Fatal("read body:", err)
		}
		return body
	}
	serverHello := readRecord()
	serverRandom := bytes.Clone(serverHello[6:38])
	transcript = append(transcript, serverHello...)
	transcript = append(transcript, readRecord()...) // certificates
	transcript = append(transcript, readRecord()...) // hello done

	preMaster := make([]byte, 48)
	_, _ = rand.Read(preMaster)
	preMaster[0], preMaster[1] = 0x03, 0x00
	encrypted, err := rsa.EncryptPKCS1v15(rand.Reader, &key.PublicKey, preMaster) //nolint:staticcheck // what the console does
	if err != nil {
		t.Fatal(err)
	}
	exchange := append([]byte{0x10, 0x00, 0x00, 0x80}, encrypted...)
	transcript = append(transcript, exchange...)

	master := ssl3Expand(preMaster, clientRandom, serverRandom, 48)
	keys := ssl3Expand(master, serverRandom, clientRandom, 64)
	clientCipher, _ := rc4.NewCipher(keys[32:48])
	serverCipher, _ := rc4.NewCipher(keys[48:64])

	finished := append([]byte{0x14, 0x00, 0x00, 0x24}, ssl3Finished("CLNT", master, transcript)...)
	transcript = append(transcript, finished...)
	record := append(bytes.Clone(finished), ssl3MAC(keys[:16], finished, 0x16)...)
	if tamper {
		record[10] ^= 1
	}
	clientCipher.XORKeyStream(record, record)

	flight := append([]byte{0x16, 0x03, 0x00, 0x00, 0x84}, exchange...)
	flight = append(flight, 0x14, 0x03, 0x00, 0x00, 0x01, 0x01, 0x16, 0x03, 0x00, 0x00, 0x38)
	flight = append(flight, record...)
	if _, err := client.Write(flight); err != nil {
		t.Fatal(err)
	}

	readRecord() // change cipher spec
	reply := readRecord()
	serverCipher.XORKeyStream(reply, reply)
	if !tamper && (len(reply) != 0x38 || !bytes.Equal(reply[4:40], ssl3Finished("SRVR", master, transcript))) {
		t.Error("server Finished does not verify")
	}

	if err := <-done; err != nil {
		t.Fatal(err)
	}
	return logged.String()
}

func TestDSHandshakeChecksClientFinished(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	oldKey, oldRecord := rsaKeyDS, serverCertsRecordDS
	defer func() { rsaKeyDS, serverCertsRecordDS = oldKey, oldRecord }()
	setupExploitDS(common.Config{
		CertPathDS:    write("cert.der", []byte("certificate")),
		KeyPathDS:     write("key.pem", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		WiiCertPathDS: write("wii.der", []byte("issuer")),
	})

	const warning = "did not verify"
	if logged := dsClientHandshake(t, key, false); strings.Contains(logged, warning) {
		t.Error("a correct Finished was reported as wrong:", logged)
	}
	if logged := dsClientHandshake(t, key, true); !strings.Contains(logged, warning) {
		t.Error("a tampered Finished was not reported:", logged)
	}
}

func TestDSPreMasterSecretHidesBadBlocks(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	oldKey := rsaKeyDS
	defer func() { rsaKeyDS = oldKey }()
	rsaKeyDS = key

	garbage := make([]byte, 128)
	garbage[127] = 1
	secret, err := dsPreMasterSecret(garbage)
	if err != nil || len(secret) != 48 {
		t.Fatal(len(secret), err)
	}
}
