package service

import (
	"fmt"
	"sort"
	"time"

	"sysmon/internal/model"
	"sysmon/internal/store"
	"sysmon/pkg/idgen"
)

func (s *Service) CreateSample(input model.Sample) (*model.Sample, error) {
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
	sa := &model.Sample{
		ID:          idgen.Hex(),
		HostID:      input.HostID,
		MetricID:    input.MetricID,
		Value:       input.Value,
		CollectedAt: time.Now(),
	}
	if err := s.store.CreateSample(sa); err != nil {
		return nil, err
	}
	s.checkThresholds(sa)
	return sa, nil
}

func (s *Service) BatchCreateSamples(inputs []model.Sample) ([]*model.Sample, error) {
	results := make([]*model.Sample, 0, len(inputs))
	for _, input := range inputs {
		sa, err := s.CreateSample(input)
		if err != nil {
			return nil, err
		}
		results = append(results, sa)
	}
	return results, nil
}

func (s *Service) checkThresholds(sa *model.Sample) {
	all := s.store.ListThresholds()
	for _, th := range all {
		if !th.Enabled {
			continue
		}
		if th.HostID != sa.HostID || th.MetricID != sa.MetricID {
			continue
		}
		if th.Check(sa.Value) {
			msg := fmt.Sprintf("主机 %s 指标 %s 值 %.2f 触发阈值规则 %s %.2f",
				sa.HostID, sa.MetricID, sa.Value, th.Operator, th.Value)
			alert := &model.Alert{
				ID:          idgen.Hex(),
				HostID:      sa.HostID,
				MetricID:    sa.MetricID,
				ThresholdID: th.ID,
				Message:     msg,
				Severity:    th.Severity,
				Status:      model.AlertStatusFiring,
				FiredAt:     time.Now(),
			}
			_ = s.store.CreateAlert(alert)
		}
	}
}

func (s *Service) GetSample(id string) (*model.Sample, error) {
	return s.store.GetSample(id)
}

func (s *Service) ListSamples(filter model.SampleFilter, page, size int) ([]*model.Sample, int, error) {
	all := s.store.ListSamples()
	matched := make([]*model.Sample, 0, len(all))
	for _, sa := range all {
		if filter.Match(sa) {
			matched = append(matched, sa)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CollectedAt.After(matched[j].CollectedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Sample{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteSample(id string) error {
	return s.store.DeleteSample(id)
}
