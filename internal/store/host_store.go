package store

import (
	"strings"

	"sysmon/internal/model"
)

func (s *MemoryStore) CreateHost(h *model.Host) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.hosts {
		if strings.EqualFold(exist.Addr, h.Addr) {
			return ErrConflict
		}
	}
	s.hosts[h.ID] = h
	return nil
}

func (s *MemoryStore) GetHost(id string) (*model.Host, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	h, ok := s.hosts[id]
	if !ok {
		return nil, ErrNotFound
	}
	return h, nil
}

func (s *MemoryStore) ListHosts() []*model.Host {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Host, 0, len(s.hosts))
	for _, h := range s.hosts {
		list = append(list, h)
	}
	return list
}

func (s *MemoryStore) UpdateHost(h *model.Host) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hosts[h.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.hosts {
		if exist.ID != h.ID && strings.EqualFold(exist.Addr, h.Addr) {
			return ErrConflict
		}
	}
	s.hosts[h.ID] = h
	return nil
}

func (s *MemoryStore) DeleteHost(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hosts[id]; !ok {
		return ErrNotFound
	}
	delete(s.hosts, id)
	return nil
}
