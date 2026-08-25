package service

import (
	"sort"
	"time"

	"sysmon/internal/model"
)

type OverviewStats struct {
	HostStatusCounts    map[string]int    `json:"host_status_counts"`
	AlertSeverityCounts map[string]int    `json:"alert_severity_counts"`
	AlertStatusCounts   map[string]int    `json:"alert_status_counts"`
	TotalSamples        int               `json:"total_samples"`
	TopHosts            []HostSampleCount `json:"top_hosts"`
}

type HostSampleCount struct {
	HostID   string `json:"host_id"`
	HostName string `json:"host_name"`
	Count    int    `json:"count"`
}

func (s *Service) OverviewStats() (*OverviewStats, error) {
	stats := &OverviewStats{
		HostStatusCounts:    make(map[string]int),
		AlertSeverityCounts: make(map[string]int),
		AlertStatusCounts:   make(map[string]int),
	}

	hosts := s.store.ListHosts()
	for _, h := range hosts {
		stats.HostStatusCounts[h.Status]++
	}

	alerts := s.store.ListAlerts()
	for _, a := range alerts {
		stats.AlertSeverityCounts[a.Severity]++
		stats.AlertStatusCounts[a.Status]++
	}

	samples := s.store.ListSamples()
	stats.TotalSamples = len(samples)

	hostSampleCounts := make(map[string]int)
	for _, sa := range samples {
		hostSampleCounts[sa.HostID]++
	}

	top := make([]HostSampleCount, 0, len(hostSampleCounts))
	for hostID, count := range hostSampleCounts {
		name := ""
		if h, err := s.store.GetHost(hostID); err == nil {
			name = h.Name
		}
		top = append(top, HostSampleCount{HostID: hostID, HostName: name, Count: count})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count != top[j].Count {
			return top[i].Count > top[j].Count
		}
		return top[i].HostID < top[j].HostID
	})
	if len(top) > 10 {
		top = top[:10]
	}
	stats.TopHosts = top

	return stats, nil
}

func (s *Service) TouchHostLastSeen(hostID string) error {
	h, err := s.store.GetHost(hostID)
	if err != nil {
		return err
	}
	h.LastSeenAt = time.Now()
	if h.Status == model.HostStatusOffline {
		h.Status = model.HostStatusOnline
	}
	return s.store.UpdateHost(h)
}
