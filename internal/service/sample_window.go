package service

import "sysmon/internal/store"

type SampleWindowService struct {
	store *store.SampleWindowStore
}

func NewSampleWindowService(st *store.SampleWindowStore) *SampleWindowService {
	return &SampleWindowService{store: st}
}

func (s *SampleWindowService) Save(host string, values []float64) {
	s.store.Put(host, values)
}

func (s *SampleWindowService) Read(host string) []float64 {
	return s.store.Get(host)
}
