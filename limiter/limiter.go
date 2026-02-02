package limiter

import (
	"sync"
	"time"
)

type DomainLimiter struct {
	mu       sync.Mutex
	domainCh map[string]chan struct{}
	backoff  map[string]int
	limit    int
}

func NewDomainLimiter(limit int) *DomainLimiter {
	return &DomainLimiter{
		domainCh: make(map[string]chan struct{}),
		backoff:  make(map[string]int),
		limit:    limit,
	}
}

func (d *DomainLimiter) Acquire(domain string) {
	d.mu.Lock()
	if _, ok := d.domainCh[domain]; !ok {
		d.domainCh[domain] = make(chan struct{}, d.limit)
		d.backoff[domain] = 0
	}
	ch := d.domainCh[domain]
	delay := time.Duration(1<<d.backoff[domain]) * 500 * time.Millisecond
	d.mu.Unlock()

	if delay > 0 {
		time.Sleep(delay)
	}
	//Enter semaphore
	ch <- struct{}{}
}

func (d *DomainLimiter) Release(domain string, success bool) {
	d.mu.Lock()
	if success {
		if d.backoff[domain] > 0 {
			d.backoff[domain]--
		}
	} else {
		d.backoff[domain]++
	}
	ch := d.domainCh[domain]
	d.mu.Unlock()

	<-ch
}
