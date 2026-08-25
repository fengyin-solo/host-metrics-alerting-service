package model

import (
	"strings"
	"time"
)

type Collector struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	HostID          string    `json:"host_id"`
	IntervalSeconds int       `json:"interval_seconds"`
	Enabled         bool      `json:"enabled"`
	LastRunAt       time.Time `json:"last_run_at"`
	CreatedAt       time.Time `json:"created_at"`
}

func (c *Collector) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return NewValidationError("name", "采集器名称不能为空")
	}
	if c.HostID == "" {
		return NewValidationError("host_id", "主机 ID 不能为空")
	}
	if c.IntervalSeconds <= 0 {
		return NewValidationError("interval_seconds", "采集间隔必须大于 0")
	}
	return nil
}

type CollectorFilter struct {
	HostID  string
	Enabled *bool
}

func (f CollectorFilter) Match(c *Collector) bool {
	if f.HostID != "" && c.HostID != f.HostID {
		return false
	}
	if f.Enabled != nil && c.Enabled != *f.Enabled {
		return false
	}
	return true
}
