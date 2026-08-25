package service

import (
	"sort"
	"time"

	"sysmon/internal/model"
	"sysmon/internal/store"
	"sysmon/pkg/idgen"
)

func (s *Service) CreateCollector(input model.Collector) (*model.Collector, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetHost(input.HostID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("host_id", "主机不存在")
		}
		return nil, err
	}
	c := &model.Collector{
		ID:              idgen.Hex(),
		Name:            input.Name,
		HostID:          input.HostID,
		IntervalSeconds: input.IntervalSeconds,
		Enabled:         input.Enabled,
		CreatedAt:       time.Now(),
	}
	if err := s.store.CreateCollector(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetCollector(id string) (*model.Collector, error) {
	return s.store.GetCollector(id)
}

func (s *Service) ListCollectors(filter model.CollectorFilter, page, size int) ([]*model.Collector, int, error) {
	all := s.store.ListCollectors()
	matched := make([]*model.Collector, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Collector{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCollector(id string, input model.Collector) (*model.Collector, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	c, err := s.store.GetCollector(id)
	if err != nil {
		return nil, err
	}
	if input.HostID != c.HostID {
		if _, err := s.store.GetHost(input.HostID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("host_id", "主机不存在")
			}
			return nil, err
		}
	}
	c.Name = input.Name
	c.HostID = input.HostID
	c.IntervalSeconds = input.IntervalSeconds
	c.Enabled = input.Enabled
	if err := s.store.UpdateCollector(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) BatchToggleCollectors(ids []string, enabled bool) (int, error) {
	updated := 0
	for _, id := range ids {
		c, err := s.store.GetCollector(id)
		if err != nil {
			return updated, err
		}
		if c.Enabled == enabled {
			continue
		}
		c.Enabled = enabled
		if err := s.store.UpdateCollector(c); err != nil {
			return updated, err
		}
		updated++
	}
	return updated, nil
}

func (s *Service) DeleteCollector(id string) error {
	return s.store.DeleteCollector(id)
}
