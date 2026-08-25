package store

type ThresholdChecker interface {
	Check(float64) bool
}

type limitChecker struct {
	limit float64
}

func (c *limitChecker) Check(value float64) bool {
	return value > c.limit
}

func NewThresholdChecker(enabled bool, limit float64) ThresholdChecker {
	var checker *limitChecker
	if enabled {
		checker = &limitChecker{limit: limit}
	}
	return checker
}
