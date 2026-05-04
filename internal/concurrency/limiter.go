package concurrency

import (
	"time"
)

type Limiter struct {
	tokens chan struct{}
}

func NewLimiter(rate int) *Limiter {
	limiter := &Limiter{
		tokens: make(chan struct{}, rate),
	}

	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(rate))
		defer ticker.Stop()
		for range ticker.C {
			select {
			case limiter.tokens <- struct{}{}:
			default:
			}
		}
	}()

	return limiter
}

func (l *Limiter) Allow() bool {
	select {
	case <-l.tokens:
		return true
	default:
		return false
	}
}
