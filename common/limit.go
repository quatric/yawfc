package common

import (
	"sync"
	"time"
)

// Limits on what one address may send. They are generous, because several consoles share one home address, and they
// do not apply to internal addresses, where a proxy stands for everybody behind it.

const maxLimiterKeys = 100000

type bucket struct {
	tokens float64
	last   time.Time
}

// RateLimiter is a token bucket per address.
type RateLimiter struct {
	rate, burst float64
	mutex       sync.Mutex
	buckets     map[string]*bucket
}

func NewRateLimiter(perSecond, burst float64) *RateLimiter {
	return &RateLimiter{rate: perSecond, burst: burst, buckets: map[string]*bucket{}}
}

// Allow reports whether address, with or without a port, may send one more.
func (l *RateLimiter) Allow(address string) bool {
	if IsInternalIP(address) {
		return true
	}
	return l.allowAt(HostOf(address), time.Now())
}

// Exhausted reports whether address has nothing left, without using any.
func (l *RateLimiter) Exhausted(address string) bool {
	if IsInternalIP(address) {
		return false
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	b := l.buckets[HostOf(address)]
	return b != nil && b.tokens+time.Since(b.last).Seconds()*l.rate < 1
}

func (l *RateLimiter) allowAt(key string, now time.Time) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	b := l.buckets[key]
	if b == nil {
		if len(l.buckets) >= maxLimiterKeys {
			// Forget the idle addresses, which have a full bucket again anyway.
			for k, old := range l.buckets {
				if now.Sub(old.last).Seconds()*l.rate >= l.burst {
					delete(l.buckets, k)
				}
			}
			if len(l.buckets) >= maxLimiterKeys {
				clear(l.buckets)
			}
		}
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// ConnLimiter bounds the open connections, per address and in total.
type ConnLimiter struct {
	perAddress, total int
	mutex             sync.Mutex
	open              map[string]int
	count             int
}

func NewConnLimiter(perAddress, total int) *ConnLimiter {
	return &ConnLimiter{perAddress: perAddress, total: total, open: map[string]int{}}
}

// Acquire takes a place for a connection from address. When ok, release must be called once it closes.
func (l *ConnLimiter) Acquire(address string) (release func(), ok bool) {
	key, internal := HostOf(address), IsInternalIP(address)

	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.count >= l.total || (!internal && l.open[key] >= l.perAddress) {
		return nil, false
	}
	l.open[key]++
	l.count++

	return func() {
		l.mutex.Lock()
		defer l.mutex.Unlock()
		l.count--
		if l.open[key]--; l.open[key] <= 0 {
			delete(l.open, key)
		}
	}, true
}
