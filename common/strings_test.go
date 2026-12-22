package common

import (
	"regexp"
	"testing"
)

func TestRandomStrings(t *testing.T) {
	if !regexp.MustCompile(`^[A-Z]{32}$`).MatchString(RandomString(32)) {
		t.Error("RandomString charset")
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(RandomHexString(64)) {
		t.Error("RandomHexString must be lowercase hex")
	}
	if a, b := RandomString(16), RandomString(16); a == b {
		t.Error("RandomString repeated")
	}
	for i := 0; i < 1000; i++ {
		if v := RandInt63n(10); v < 0 || v >= 10 {
			t.Fatal(v)
		}
	}
}
