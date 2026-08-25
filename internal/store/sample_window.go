package store

import "sync"

type SampleWindowStore struct {
	mu      sync.RWMutex
	windows map[string][]float64
}

func NewSampleWindowStore() *SampleWindowStore {
	return &SampleWindowStore{windows: make(map[string][]float64)}
}

func (s *SampleWindowStore) Put(host string, values []float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.windows[host] = values
}

func (s *SampleWindowStore) Get(host string) []float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.windows[host]
}
