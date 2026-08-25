package service

import "sysmon/internal/store"

type CalibrationService struct {
	store *store.LiveReadingStore
}

func NewCalibrationService(st *store.LiveReadingStore) *CalibrationService {
	return &CalibrationService{store: st}
}

func (s *CalibrationService) Calibrate(delta int) {
	reading := s.store.Get()
	reading.Value += delta
	s.store.Save(reading)
}

func (s *CalibrationService) Snapshot() *store.LiveReading {
	return s.store.Get()
}
