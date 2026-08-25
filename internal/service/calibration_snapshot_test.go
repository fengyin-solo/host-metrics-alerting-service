package service

import (
	"sync"
	"testing"

	"sysmon/internal/store"
)

func TestCalibrationDoesNotMutatePublishedSnapshot(t *testing.T) {
	svc := NewCalibrationService(store.NewLiveReadingStore(10))
	snapshot := svc.Snapshot()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			svc.Calibrate(1)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			_ = snapshot.Value
		}
	}()
	wg.Wait()
	if snapshot.Value != 10 {
		t.Fatalf("已发布的历史读数被后续校准改写: got=%d", snapshot.Value)
	}
}
