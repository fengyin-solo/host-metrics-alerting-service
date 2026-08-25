package model

import (
	"time"
)

type Sample struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	MetricID    string    `json:"metric_id"`
	Value       float64   `json:"value"`
	CollectedAt time.Time `json:"collected_at"`
}

func (s *Sample) Validate() error {
	if s.HostID == "" {
		return NewValidationError("host_id", "主机 ID 不能为空")
	}
	if s.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	return nil
}

type SampleFilter struct {
	HostID   string
	MetricID string
}

func (f SampleFilter) Match(s *Sample) bool {
	if f.HostID != "" && s.HostID != f.HostID {
		return false
	}
	if f.MetricID != "" && s.MetricID != f.MetricID {
		return false
	}
	return true
}
