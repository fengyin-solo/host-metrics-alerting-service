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

// Get 返回当前读数的一份独立拷贝。
// 返回值与 store 内部状态互不影响：后续的校准不会改写已返回的历史读数，
// 持有历史读数的调用方也不会污染 store。返回指针仅为与现有 API 保持一致，
// 指向的是一个全新结构体，调用方可安全使用与修改。
func (s *LiveReadingStore) Get() *LiveReading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return &LiveReading{Value: s.reading.Value}
}

// Save 用传入读数的拷贝替换当前读数，store 不会持有传入指针，
// 避免调用方后续修改波及 store 内部状态。
func (s *LiveReadingStore) Save(reading *LiveReading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reading = &LiveReading{Value: reading.Value}
}

// Update 在 store 锁的保护下原子地读取-修改-写回当前读数。
// fn 接收当前值并返回新值。校准等读改写场景必须走 Update，
// 既避免并发校准互相覆盖（lost update），也避免与 Get 并发时的数据竞争。
func (s *LiveReadingStore) Update(fn func(value int) int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reading = &LiveReading{Value: fn(s.reading.Value)}
}
