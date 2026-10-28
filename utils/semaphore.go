package utils

import "time"

type Semaphore struct {
	sem chan struct{}
}

func NewSemaphore(c int64) *Semaphore {
	return &Semaphore{
		sem: make(chan struct{}, c),
	}
}

func (s *Semaphore) Acquire(d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case s.sem <- struct{}{}:
		return true
	case <-timer.C:
		return false
	}
}

func (s *Semaphore) Release() {
	select {
	case <-s.sem:
	default:
		panic("semaphore: Release without Acquire")
	}

}
