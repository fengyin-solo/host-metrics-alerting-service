package service

import (
	"context"
	"testing"
	"time"

	"sysmon/internal/store"
)

func TestCanceledProbeLetsDispatcherStop(t *testing.T) {
	client := store.NewCancelableClient()
	dispatcher := NewProbeDispatcher(client)
	ctx, cancel := context.WithCancel(context.Background())
	dispatcher.Start(ctx)
	<-client.Started()
	cancel()
	if !dispatcher.Shutdown(150 * time.Millisecond) {
		client.Release()
		t.Fatal("请求取消后探测 worker 仍阻塞，服务无法及时关闭")
	}
}
