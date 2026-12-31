package main

import (
	"sync/atomic"
	"time"
)

type companionClock struct {
	stop, done chan struct{}
	queued     atomic.Bool
}

func (c *companionClock) start(window uintptr) {
	c.stop, c.done = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(c.done)
		ticker := time.NewTicker(time.Second / 60)
		defer ticker.Stop()
		for {
			select {
			case <-c.stop:
				return
			case <-ticker.C:
				// One request at a time, even when the UI thread is painting or
				// another window temporarily delays the message loop.
				if c.queued.CompareAndSwap(false, true) && call(postMessage, window, wmBuddyFrame, 0, 0) == 0 {
					c.queued.Store(false)
				}
			}
		}
	}()
}

func (c *companionClock) close() {
	if c.stop != nil {
		close(c.stop)
		<-c.done
		c.stop = nil
	}
}
