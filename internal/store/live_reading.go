package store

import "sync"

type LiveReading struct {
	Value int
}

type LiveReadingStore struct {
	mu      sync.RWMutex
	reading *LiveReading
}

func NewLiveReadingStore(value int) *LiveReadingStore {
	return &LiveReadingStore{reading: &LiveReading{Value: value}}
}

func (s *LiveReadingStore) Get() *LiveReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.reading
}

func (s *LiveReadingStore) Save(reading *LiveReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reading = reading
}
