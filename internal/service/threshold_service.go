package service

import (
	"sort"
	"time"

	"sysmon/internal/model"
	"sysmon/internal/store"
	"sysmon/pkg/idgen"
)

func (s *Service) CreateThreshold(input model.Threshold) (*model.Threshold, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetHost(input.HostID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("host_id", "主机不存在")
		}
		return nil, err
	}
	if _, err := s.store.GetMetric(input.MetricID); err != nil {
		if err == store.ErrNotFound {
			return nil, model.NewValidationError("metric_id", "指标不存在")
		}
		return nil, err
	}
	t := &model.Threshold{
		ID:        idgen.Hex(),
		HostID:    input.HostID,
		MetricID:  input.MetricID,
		Operator:  input.Operator,
		Value:     input.Value,
		Severity:  input.Severity,
		Enabled:   input.Enabled,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateThreshold(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) GetThreshold(id string) (*model.Threshold, error) {
	return s.store.GetThreshold(id)
}

func (s *Service) ListThresholds(filter model.ThresholdFilter, page, size int) ([]*model.Threshold, int, error) {
	all := s.store.ListThresholds()
	matched := make([]*model.Threshold, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Threshold{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateThreshold(id string, input model.Threshold) (*model.Threshold, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	t, err := s.store.GetThreshold(id)
	if err != nil {
		return nil, err
	}
	if input.HostID != t.HostID {
		if _, err := s.store.GetHost(input.HostID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("host_id", "主机不存在")
			}
			return nil, err
		}
	}
	if input.MetricID != t.MetricID {
		if _, err := s.store.GetMetric(input.MetricID); err != nil {
			if err == store.ErrNotFound {
				return nil, model.NewValidationError("metric_id", "指标不存在")
			}
			return nil, err
		}
	}
	t.HostID = input.HostID
	t.MetricID = input.MetricID
	t.Operator = input.Operator
	t.Value = input.Value
	t.Severity = input.Severity
	t.Enabled = input.Enabled
	if err := s.store.UpdateThreshold(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) DeleteThreshold(id string) error {
	return s.store.DeleteThreshold(id)
}
