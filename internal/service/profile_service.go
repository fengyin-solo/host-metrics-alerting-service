package service

import "sysmon/internal/store"

type ProfileService struct {
	builder *store.ProfileBuilder
	ready   map[string]bool
}

func NewProfileService(builder *store.ProfileBuilder) *ProfileService {
	return &ProfileService{builder: builder, ready: make(map[string]bool)}
}

func (s *ProfileService) Import(key string, labels []string) error {
	profile, err := s.builder.Build(key, labels)
	if profile != nil {
		s.ready[key] = true
	}
	return err
}

func (s *ProfileService) Touch(key string) error {
	if !s.ready[key] {
		return store.ErrNotFound
	}
	profile, err := s.builder.Get(key)
	if err != nil {
		return err
	}
	profile.Labels["last_seen"] = "now"
	return nil
}
