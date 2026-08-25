package service

import (
	"fmt"

	"sysmon/internal/store"
)

type ThresholdEvaluator struct {
	checker    store.ThresholdChecker
	suppressed bool
}

func NewThresholdEvaluator(enabled bool, limit float64) *ThresholdEvaluator {
	return &ThresholdEvaluator{checker: store.NewThresholdChecker(enabled, limit)}
}

func (e *ThresholdEvaluator) Refresh(enabled bool, limit float64) {
	e.checker = store.NewThresholdChecker(enabled, limit)
}

func (e *ThresholdEvaluator) Evaluate(value float64) (fired bool, err error) {
	if e.suppressed {
		return false, nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			e.suppressed = true
			err = fmt.Errorf("threshold evaluation failed: %v", recovered)
		}
	}()
	if e.checker == nil {
		return false, nil
	}
	return e.checker.Check(value), nil
}
