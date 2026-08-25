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
	a.committed++
	if a.attempts == 1 {
		return &TemporaryWriteError{Message: "collector temporarily unavailable"}
	}
	return nil
}

func (a *RetryAdapter) Attempts() int  { return a.attempts }
func (a *RetryAdapter) Committed() int { return a.committed }

func NormalizeWriteError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("sample write failed: %v", err)
}
