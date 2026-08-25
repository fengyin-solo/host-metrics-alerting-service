// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"sysmon/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateHost(h *model.Host) error
	GetHost(id string) (*model.Host, error)
	ListHosts() []*model.Host
	UpdateHost(h *model.Host) error
	DeleteHost(id string) error

	CreateMetric(m *model.Metric) error
	GetMetric(id string) (*model.Metric, error)
	ListMetrics() []*model.Metric
	UpdateMetric(m *model.Metric) error
	DeleteMetric(id string) error

	CreateSample(s *model.Sample) error
	GetSample(id string) (*model.Sample, error)
	ListSamples() []*model.Sample
	DeleteSample(id string) error

	CreateThreshold(t *model.Threshold) error
	GetThreshold(id string) (*model.Threshold, error)
	ListThresholds() []*model.Threshold
	UpdateThreshold(t *model.Threshold) error
	DeleteThreshold(id string) error

	CreateAlert(a *model.Alert) error
	GetAlert(id string) (*model.Alert, error)
	ListAlerts() []*model.Alert
	UpdateAlert(a *model.Alert) error
	DeleteAlert(id string) error

	CreateCollector(c *model.Collector) error
	GetCollector(id string) (*model.Collector, error)
	ListCollectors() []*model.Collector
	UpdateCollector(c *model.Collector) error
	DeleteCollector(id string) error
}
