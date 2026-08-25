package model

import (
	"strings"
	"time"
)

const (
	ThresholdOpGT  = "gt"
	ThresholdOpLT  = "lt"
	ThresholdOpGTE = "gte"
	ThresholdOpLTE = "lte"

	SeverityInfo     = "info"
	SeverityWarn     = "warn"
	SeverityCritical = "critical"
)

var validOperators = map[string]bool{
	ThresholdOpGT: true, ThresholdOpLT: true, ThresholdOpGTE: true, ThresholdOpLTE: true,
}

var validSeverities = map[string]bool{
	SeverityInfo: true, SeverityWarn: true, SeverityCritical: true,
}

type Threshold struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	MetricID    string    `json:"metric_id"`
	Operator    string    `json:"operator"`
	Value       float64   `json:"value"`
	Severity    string    `json:"severity"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

func (t *Threshold) Validate() error {
	t.Operator = strings.TrimSpace(t.Operator)
	if t.HostID == "" {
		return NewValidationError("host_id", "主机 ID 不能为空")
	}
	if t.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	if t.Operator == "" {
		return NewValidationError("operator", "比较运算符不能为空")
	}
	if !validOperators[t.Operator] {
		return NewValidationError("operator", "运算符必须是 gt/lt/gte/lte 之一")
	}
	if t.Severity == "" {
		return NewValidationError("severity", "严重级别不能为空")
	}
	if !validSeverities[t.Severity] {
		return NewValidationError("severity", "严重级别必须是 info/warn/critical 之一")
	}
	return nil
}

func (t *Threshold) Check(value float64) bool {
	switch t.Operator {
	case ThresholdOpGT:
		return value > t.Value
	case ThresholdOpLT:
		return value < t.Value
	case ThresholdOpGTE:
		return value >= t.Value
	case ThresholdOpLTE:
		return value <= t.Value
	}
	return false
}

type ThresholdFilter struct {
	HostID   string
	MetricID string
	Enabled  *bool
}

func (f ThresholdFilter) Match(t *Threshold) bool {
	if f.HostID != "" && t.HostID != f.HostID {
		return false
	}
	if f.MetricID != "" && t.MetricID != f.MetricID {
		return false
	}
	if f.Enabled != nil && t.Enabled != *f.Enabled {
		return false
	}
	return true
}
