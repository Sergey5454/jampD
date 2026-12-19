package server

import (
	"sync"
	"time"

	"github.com/jamp/jampD/pkg/protocol"
)

// IPLimiter ограничивает pre-auth запросы (4/IP за 10 секунд)
type IPLimiter struct {
	mu       sync.Mutex
	requests map[string]*IPRequest
}

type IPRequest struct {
	count     int
	lastReset time.Time
}

// NewIPLimiter создает лимитер
func NewIPLimiter() *IPLimiter {
	return &IPLimiter{
		requests: make(map[string]*IPRequest),
	}
}

// Allow проверяет лимит для IP
func (il *IPLimiter) Allow(ip string) bool {
	il.mu.Lock()
	defer il.mu.Unlock()

	req, exists := il.requests[ip]
	if !exists {
		il.requests[ip] = &IPRequest{
			count:     1,
			lastReset: time.Now(),
		}
		return true
	}

	// Reset counter every 10 seconds
	if time.Since(req.lastReset) > 10*time.Second {
		req.count = 1
		req.lastReset = time.Now()
		return true
	}

	if req.count >= protocol.MaxSessionsPerIP {
		return false
	}

	req.count++
	return true
}

// Cleanup удаляет истёкшие записи
func (il *IPLimiter) Cleanup() {
	il.mu.Lock()
	defer il.mu.Unlock()

	now := time.Now()
	for ip, req := range il.requests {
		if now.Sub(req.lastReset) > 60*time.Second {
			delete(il.requests, ip)
		}
	}
}
