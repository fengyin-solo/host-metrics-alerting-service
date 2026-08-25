package store

import "fmt"

type TemporaryWriteError struct {
	Message string
}

func (e *TemporaryWriteError) Error() string   { return e.Message }
func (e *TemporaryWriteError) Temporary() bool { return true }

type RetryAdapter struct {
	attempts  int
	committed int
}

func (a *RetryAdapter) Write(_ string) error {
	a.attempts++
	if a.attempts == 1 {
		// 临时故障：本次写入未成功，不应计入已提交，避免重试后产生重复数据。
		return &TemporaryWriteError{Message: "collector temporarily unavailable"}
	}
	// 仅在写入真正成功后才计入提交，保证临时故障恢复后只留下一个成功结果。
	a.committed++
	return nil
}

func (a *RetryAdapter) Attempts() int  { return a.attempts }
func (a *RetryAdapter) Committed() int { return a.committed }

func NormalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	// 使用 %w 包装以保留 unwrap 链，使上层可用 errors.As 判定临时故障并触发重试。
	return fmt.Errorf("sample write failed: %w", err)
}
