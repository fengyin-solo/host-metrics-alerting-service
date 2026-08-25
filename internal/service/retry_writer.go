package service

import (
	"errors"

	"sysmon/internal/store"
)

type temporary interface {
	Temporary() bool
}

type RetryWriter struct {
	adapter *store.RetryAdapter
}

func NewRetryWriter(adapter *store.RetryAdapter) *RetryWriter {
	return &RetryWriter{adapter: adapter}
}

func (w *RetryWriter) Save(payload string) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := store.NormalizeWriteError(w.adapter.Write(payload))
		if err == nil {
			return nil
		}
		var retryable temporary
		if !errors.As(err, &retryable) || !retryable.Temporary() {
			return err
		}
	}
	return errors.New("retry attempts exhausted")
}
