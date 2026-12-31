package worker

import (
	"fmt"
	"sync"
	"time"
)

type StatsFunc func() (requests int64, keys int)

type Worker struct {
	interval time.Duration
	statsFn  StatsFunc
	stopCh   chan struct{}
	doneCh   chan struct{}
	once     sync.Once
}

func New(interval time.Duration, statsFn StatsFunc) *Worker {
	return &Worker{
		interval: interval,
		statsFn:  statsFn,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

func (w *Worker) Start() {
	go func() {
		defer close(w.doneCh)
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				reqs, keys := w.statsFn()
				fmt.Printf("[worker] requests=%d keys=%d\n", reqs, keys)
			case <-w.stopCh:
				fmt.Println("[worker] stop signal received, shutting down")
				return
			}
		}
	}()
}

func (w *Worker) Stop() {
	w.once.Do(func() {
		close(w.stopCh)
	})
	<-w.doneCh
}
