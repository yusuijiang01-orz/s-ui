package core

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

var ErrProxyTrafficStopped = errors.New("proxy traffic stopped by traffic guard")

// Each direction gets a shared bucket for all routed S-UI proxy sessions.
// Panel and subscription handlers do not pass through SessionTracker.
type proxyTrafficLimiter struct {
	mu       sync.Mutex
	bytesSec atomic.Int64
	stopped  atomic.Bool
	next     [2]time.Time
}

var sharedProxyLimiter proxyTrafficLimiter

// SetProxyTrafficPolicy configures one aggregate limit per direction. A zero
// rate means unlimited; stop takes precedence over the configured rate.
func SetProxyTrafficPolicy(bytesPerSecond int64, stopped bool) {
	if bytesPerSecond < 0 {
		bytesPerSecond = 0
	}
	sharedProxyLimiter.bytesSec.Store(bytesPerSecond)
	sharedProxyLimiter.stopped.Store(stopped)
	if bytesPerSecond == 0 || stopped {
		sharedProxyLimiter.mu.Lock()
		sharedProxyLimiter.next = [2]time.Time{}
		sharedProxyLimiter.mu.Unlock()
	}
}

func proxyTrafficStopped() bool { return sharedProxyLimiter.stopped.Load() }

func waitProxyTraffic(direction, size int) error {
	if size <= 0 {
		return nil
	}
	if proxyTrafficStopped() {
		return ErrProxyTrafficStopped
	}
	rate := sharedProxyLimiter.bytesSec.Load()
	if rate <= 0 {
		return nil
	}
	delay := time.Duration(int64(size) * int64(time.Second) / rate)
	if delay <= 0 {
		return nil
	}
	now := time.Now()
	sharedProxyLimiter.mu.Lock()
	start := sharedProxyLimiter.next[direction]
	if start.Before(now) {
		start = now
	}
	sharedProxyLimiter.next[direction] = start.Add(delay)
	sharedProxyLimiter.mu.Unlock()
	if wait := time.Until(start); wait > 0 {
		time.Sleep(wait)
	}
	if proxyTrafficStopped() {
		return ErrProxyTrafficStopped
	}
	return nil
}
