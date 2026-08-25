package model

import (
	"strings"
	"time"
)

const (
	AlertStatusFiring   = "firing"
	AlertStatusResolved = "resolved"
)

var alertTransitions = map[string]map[string]bool{
	AlertStatusFiring: {AlertStatusResolved: true},
}

func AlertCanTransition(from, to string) bool {
	if m, ok := alertTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Alert struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	MetricID    string    `json:"metric_id"`
	ThresholdID string    `json:"threshold_id"`
	Message     string    `json:"message"`
	Severity    string    `json:"severity"`
	Status      string    `json:"status"`
	FiredAt     time.Time `json:"fired_at"`
	ResolvedAt  time.Time `json:"resolved_at"`
}

func (a *Alert) Validate() error {
	a.Message = strings.TrimSpace(a.Message)
	if a.HostID == "" {
		return NewValidationError("host_id", "主机 ID 不能为空")
	}
	if a.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	if a.Message == "" {
		return NewValidationError("message", "告警消息不能为空")
	}
	if a.Severity == "" {
		return NewValidationError("severity", "严重级别不能为空")
	}
	if !validSeverities[a.Severity] {
		return NewValidationError("severity", "严重级别必须是 info/warn/critical 之一")
	}
	if a.Status == "" {
		a.Status = AlertStatusFiring
	}
	if a.Status != AlertStatusFiring && a.Status != AlertStatusResolved {
		return NewValidationError("status", "告警状态不合法")
	}
	return nil
}

type AlertFilter struct {
	Status   string
	Severity string
	HostID   string
}

func (f AlertFilter) Match(a *Alert) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Severity != "" && a.Severity != f.Severity {
		return false
	}
	if f.HostID != "" && a.HostID != f.HostID {
		return false
	}
	return true
}
