package model

import (
	"strings"
	"time"
)

const (
	MetricNameCPU     = "cpu"
	MetricNameMemory  = "memory"
	MetricNameDisk    = "disk"
	MetricNameNetwork = "network"

	MetricTypeGauge   = "gauge"
	MetricTypeCounter = "counter"
)

var validMetricNames = map[string]bool{
	MetricNameCPU: true, MetricNameMemory: true, MetricNameDisk: true, MetricNameNetwork: true,
}

var validMetricTypes = map[string]bool{
	MetricTypeGauge: true, MetricTypeCounter: true,
}

type Metric struct {
	ID          string    `json:"id"`
	HostID      string    `json:"host_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Unit        string    `json:"unit"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (m *Metric) Validate() error {
	m.Name = strings.TrimSpace(m.Name)
	m.Type = strings.TrimSpace(m.Type)
	m.Unit = strings.TrimSpace(m.Unit)
	m.Description = strings.TrimSpace(m.Description)
	if m.HostID == "" {
		return NewValidationError("host_id", "主机 ID 不能为空")
	}
	if m.Name == "" {
		return NewValidationError("name", "指标名称不能为空")
	}
	if !validMetricNames[m.Name] {
		return NewValidationError("name", "指标名称必须是 cpu/memory/disk/network 之一")
	}
	if m.Type == "" {
		return NewValidationError("type", "指标类型不能为空")
	}
	if !validMetricTypes[m.Type] {
		return NewValidationError("type", "指标类型必须是 gauge/counter 之一")
	}
	if m.Unit == "" {
		return NewValidationError("unit", "单位不能为空")
	}
	return nil
}

type MetricFilter struct {
	HostID string
	Name   string
	Type   string
}

func (f MetricFilter) Match(m *Metric) bool {
	if f.HostID != "" && m.HostID != f.HostID {
		return false
	}
	if f.Name != "" && m.Name != f.Name {
		return false
	}
	if f.Type != "" && m.Type != f.Type {
		return false
	}
	return true
}
