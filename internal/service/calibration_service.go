package service

import "sysmon/internal/store"

type CalibrationService struct {
	store *store.LiveReadingStore
}

func NewCalibrationService(st *store.LiveReadingStore) *CalibrationService {
	return &CalibrationService{store: st}
}

// Calibrate 在 store 锁保护下原子地完成读取-修改-写回，
// 避免与并发的 Snapshot 之间产生数据竞争，也防止并发校准互相覆盖（lost update）。
func (s *CalibrationService) Calibrate(delta int) {
	s.store.Update(func(value int) int {
		return value + delta
	})
}

func (s *CalibrationService) Snapshot() *store.LiveReading {
	return s.store.Get()
}
