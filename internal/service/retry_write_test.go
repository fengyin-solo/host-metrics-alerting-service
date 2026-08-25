package service

import (
	"testing"

	"sysmon/internal/store"
)

func TestTemporaryWriteRetriesWithoutDuplicateCommit(t *testing.T) {
	adapter := &store.RetryAdapter{}
	writer := NewRetryWriter(adapter)
	if err := writer.Save("cpu=92"); err != nil {
		t.Fatalf("临时采集写入失败后没有重试成功: %v", err)
	}
	if got := adapter.Attempts(); got != 2 {
		t.Fatalf("临时失败的写入尝试次数不对: got=%d", got)
	}
	if got := adapter.Committed(); got != 1 {
		t.Fatalf("重试后同一份采集数据被重复提交: got=%d", got)
	}
}
