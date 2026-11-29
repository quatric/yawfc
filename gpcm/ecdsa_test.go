package gpcm

import "testing"

func TestVerifyECDSARejectsBadSignatures(t *testing.T) {
	key := make([]byte, 0x3C)
	hash := make([]byte, 20)
	ff := make([]byte, 0x3C)
	for i := range ff {
		ff[i] = 0xff
	}
	for name, sig := range map[string][]byte{
		"zero":  make([]byte, 0x3C),
		"short": {1, 2, 3},
		"max":   ff,
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s signature panicked: %v", name, r)
				}
			}()
			if verifyECDSA(key, sig, hash) {
				t.Errorf("%s signature verified", name)
			}
		}()
	}
}
