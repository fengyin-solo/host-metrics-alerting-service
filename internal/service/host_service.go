package service

import (
	"sort"
	"time"

	"sysmon/internal/model"
	"sysmon/pkg/idgen"
)

func (s *Service) CreateHost(input model.Host) (*model.Host, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	h := &model.Host{
		ID:         idgen.Hex(),
		Name:       input.Name,
		Addr:       input.Addr,
		OS:         input.OS,
		Arch:       input.Arch,
		Status:     input.Status,
		LastSeenAt: time.Now(),
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateHost(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *Service) GetHost(id string) (*model.Host, error) {
	return s.store.GetHost(id)
}

func (s *Service) ListHosts(filter model.HostFilter, page, size int) ([]*model.Host, int, error) {
	all := s.store.ListHosts()
	matched := make([]*model.Host, 0, len(all))
	for _, h := range all {
		if filter.Match(h) {
			matched = append(matched, h)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Host{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateHost(id string, input model.Host) (*model.Host, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	h, err := s.store.GetHost(id)
	if err != nil {
		return nil, err
	}
	if input.Status != h.Status && !model.HostCanTransition(h.Status, input.Status) {
		return nil, model.NewValidationError("status", "非法的状态流转")
	}
	h.Name = input.Name
	h.Addr = input.Addr
	h.OS = input.OS
	h.Arch = input.Arch
	h.Status = input.Status
	if err := s.store.UpdateHost(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *Service) DeleteHost(id string) error {
	return s.store.DeleteHost(id)
}
