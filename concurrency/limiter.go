package concurrency

import (
	"sync"
)

type Limiter struct {
	limiter chan struct{}
	wg      sync.WaitGroup
}

func NewLimiter(maxConcurrency int) *Limiter {
	return &Limiter{
		limiter: make(chan struct{}, maxConcurrency),
	}
}

func (l *Limiter) Go(job func()) {
	l.limiter <- struct{}{}
	l.wg.Go(func() {
		defer func() { <-l.limiter }()
		job()
	})
}

func (l *Limiter) Wait() {
	l.wg.Wait()
}
