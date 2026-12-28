package common

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(2, 5)
	now := time.Now()
	for i := range 5 {
		if !l.allowAt("a", now) {
			t.Fatal("refused inside the burst", i)
		}
	}
	if l.allowAt("a", now) {
		t.Fatal("allowed past the burst")
	}
	if !l.allowAt("b", now) || !l.allowAt("a", now.Add(time.Second)) {
		t.Fatal("another address or a refilled one refused")
	}
}

func TestConnLimiter(t *testing.T) {
	l := NewConnLimiter(2, 3)
	release, ok := l.Acquire("1.2.3.4:1")
	_, ok2 := l.Acquire("1.2.3.4:2")
	if _, ok3 := l.Acquire("1.2.3.4:3"); !ok || !ok2 || ok3 {
		t.Fatal(ok, ok2, ok3)
	}
	if _, ok := l.Acquire("5.6.7.8:1"); !ok {
		t.Fatal("second address refused")
	}
	if _, ok := l.Acquire("9.9.9.9:1"); ok {
		t.Fatal("total not enforced")
	}
	release()
	if _, ok := l.Acquire("1.2.3.4:4"); !ok {
		t.Fatal("place not given back")
	}
}
