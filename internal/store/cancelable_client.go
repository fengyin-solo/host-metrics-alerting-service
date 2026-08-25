package store

import (
	"context"
	"sync"
)

type CancelableClient struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func NewCancelableClient() *CancelableClient {
	return &CancelableClient{started: make(chan struct{}), release: make(chan struct{})}
}

// Call 阻塞直到探测被 Release 正常完成，或者 ctx 被取消。
// ctx 取消时立即返回，使等待下游的 worker 得以退出。
func (c *CancelableClient) Call(ctx context.Context) error {
	c.once.Do(func() { close(c.started) })
	select {
	case <-c.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *CancelableClient) Started() <-chan struct{} { return c.started }
func (c *CancelableClient) Release()                 { close(c.release) }
