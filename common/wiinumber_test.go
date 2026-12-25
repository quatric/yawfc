package common

import (
	"fmt"
	"sync"
	"testing"

	wiino "github.com/RiiConnect24/wiino/golang"
)

func TestWiiNumber(t *testing.T) {
	n := wiino.NWC24MakeUserID(0x1234567, 1, 1, 1)
	good := fmt.Sprintf("w%016d@rc24.xyz", n)
	if !ValidWiiNumber(n) || BadWiiAddress(good) {
		t.Fatalf("%d rejected", n)
	}
	wrong := 0
	for i := range uint64(100000) {
		if ValidWiiNumber(n + 1 + i*7919) {
			wrong++
		}
	}
	// A 10-bit checksum lets about 1 in 1000 through; wiino's 8-bit comparison let about 4 in 1000.
	if wrong > 150 {
		t.Errorf("%d of 100000 other numbers accepted", wrong)
	}
	if ValidWiiNumber(0) || ValidWiiNumber(1234567890123456) || ValidWiiNumber(MaxWiiFriendCode+1) {
		t.Error("a bad number was accepted")
	}
	for _, a := range []string{"w1234567890123456@wii.com", "W1234567890123456@RC24.XYZ", "w123@wii.com"} {
		if !BadWiiAddress(a) {
			t.Errorf("%s accepted", a)
		}
	}
	for _, a := range []string{"someone@example.com", "", "&discord&name"} {
		if BadWiiAddress(a) {
			t.Errorf("%s judged", a)
		}
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				if !ValidWiiNumber(n) || ValidWiiNumber(1234567890123456) {
					t.Error("wrong answer under load")
					return
				}
			}
		}()
	}
	wg.Wait()
}
