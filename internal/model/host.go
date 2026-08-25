package model

import (
	"strings"
	"time"
)

const (
	HostStatusOnline       = "online"
	HostStatusOffline      = "offline"
	HostStatusMaintenance  = "maintenance"
)

var hostTransitions = map[string]map[string]bool{
	HostStatusOnline:      {HostStatusOffline: true, HostStatusMaintenance: true},
	HostStatusOffline:     {HostStatusOnline: true},
	HostStatusMaintenance: {HostStatusOnline: true},
}

func HostCanTransition(from, to string) bool {
	if m, ok := hostTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Host struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Addr       string    `json:"addr"`
	OS         string    `json:"os"`
	Arch       string    `json:"arch"`
	Status     string    `json:"status"`
	LastSeenAt time.Time `json:"last_seen_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (h *Host) Validate() error {
	h.Name = strings.TrimSpace(h.Name)
	h.Addr = strings.TrimSpace(h.Addr)
	h.OS = strings.TrimSpace(h.OS)
	h.Arch = strings.TrimSpace(h.Arch)
	if h.Name == "" {
		return NewValidationError("name", "主机名称不能为空")
	}
	if h.Addr == "" {
		return NewValidationError("addr", "主机地址不能为空")
	}
	if h.OS == "" {
		return NewValidationError("os", "操作系统不能为空")
	}
	if h.Arch == "" {
		return NewValidationError("arch", "架构不能为空")
	}
	if h.Status == "" {
		h.Status = HostStatusOffline
	}
	if h.Status != HostStatusOnline && h.Status != HostStatusOffline && h.Status != HostStatusMaintenance {
		return NewValidationError("status", "主机状态不合法")
	}
	return nil
}

type HostFilter struct {
	Status  string
	OS      string
	Keyword string
}

func (f HostFilter) Match(h *Host) bool {
	if f.Status != "" && h.Status != f.Status {
		return false
	}
	if f.OS != "" && h.OS != f.OS {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(h.Name), k) &&
			!strings.Contains(strings.ToLower(h.Addr), k) {
			return false
		}
	}
	return true
}
