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

func (c *CancelableClient) Call(_ context.Context) error {
	c.once.Do(func() { close(c.started) })
	<-c.release
	return nil
}

func (c *CancelableClient) Started() <-chan struct{} { return c.started }
func (c *CancelableClient) Release()                 { close(c.release) }
