package limiter

import (
	"sync"
	"time"
)

type Limiter struct {
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
	mu         sync.Mutex
}

func NewLimiter(capacity, refillRate float64) *Limiter {
	now := time.Now()
	if capacity > 0 && refillRate > 0 {
		return &Limiter{
			capacity:   capacity,
			refillRate: refillRate,
			tokens:     capacity, //start bucket full
			lastRefill: now,
		}
	}
	return &Limiter{
		capacity:   capacity,
		refillRate: 2,
		tokens:     10, 
		lastRefill: now,
	}
}

func (l *Limiter) AllowRequest() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()

	timeElapsed := now.Sub(l.lastRefill).Seconds() //how many seconds have passed from last refill
	newTokens := l.refillRate * timeElapsed

	l.tokens = l.tokens + newTokens
	if l.tokens > l.capacity {
		l.tokens = l.capacity
	}
	l.lastRefill = now

	if l.tokens >= 1 {
		l.tokens--
		return true
	}
	return false
}
