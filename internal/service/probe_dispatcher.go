package service

import (
	"context"
	"time"

	"sysmon/internal/store"
)

type ProbeDispatcher struct {
	client *store.CancelableClient
	done   chan struct{}
}

func NewProbeDispatcher(client *store.CancelableClient) *ProbeDispatcher {
	return &ProbeDispatcher{client: client, done: make(chan struct{})}
}

func (d *ProbeDispatcher) Start(_ context.Context) {
	go func() {
		defer close(d.done)
		_ = d.client.Call(context.Background())
	}()
}

func (d *ProbeDispatcher) Shutdown(timeout time.Duration) bool {
	select {
	case <-d.done:
		return true
	case <-time.After(timeout):
		return false
	}
}
