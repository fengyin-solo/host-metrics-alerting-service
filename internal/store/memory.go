package store

import (
	"sync"

	"sysmon/internal/model"
)

type MemoryStore struct {
	mu         sync.RWMutex
	hosts      map[string]*model.Host
	metrics    map[string]*model.Metric
	samples    map[string]*model.Sample
	thresholds map[string]*model.Threshold
	alerts     map[string]*model.Alert
	collectors map[string]*model.Collector
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		hosts:      make(map[string]*model.Host),
		metrics:    make(map[string]*model.Metric),
		samples:    make(map[string]*model.Sample),
		thresholds: make(map[string]*model.Threshold),
		alerts:     make(map[string]*model.Alert),
		collectors: make(map[string]*model.Collector),
	}
}

var _ Store = (*MemoryStore)(nil)
