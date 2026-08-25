package service

import (
	"context"
	"time"

	"sysmon/internal/store"
)

type ProbeDispatcher struct {
	client *store.CancelableClient
	cancel context.CancelFunc
	done   chan struct{}
}

func NewProbeDispatcher(client *store.CancelableClient) *ProbeDispatcher {
	return &ProbeDispatcher{client: client, done: make(chan struct{})}
}

func (d *ProbeDispatcher) Start(ctx context.Context) {
	ctx, d.cancel = context.WithCancel(ctx)
	go func() {
		defer close(d.done)
		_ = d.client.Call(ctx)
	}()
}

// Cancel 立即中止正在进行的探测。
// 被取消的探测会从 Call 返回，done 随后被关闭。
func (d *ProbeDispatcher) Cancel() {
	if d.cancel != nil {
		d.cancel()
	}
}

// Shutdown 取消探测并等待其在 timeout 内退出。
// 超时仍未退出时返回 false，避免关闭流程卡死。
func (d *ProbeDispatcher) Shutdown(timeout time.Duration) bool {
	d.Cancel()
	select {
	case <-d.done:
		return true
	case <-time.After(timeout):
		return false
	}
}
