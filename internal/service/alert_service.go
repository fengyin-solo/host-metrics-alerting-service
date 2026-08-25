package service

import (
	"sort"
	"time"

	"sysmon/internal/model"
	"sysmon/pkg/idgen"
)

func (s *Service) CreateAlert(input model.Alert) (*model.Alert, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	a := &model.Alert{
		ID:          idgen.Hex(),
		HostID:      input.HostID,
		MetricID:    input.MetricID,
		ThresholdID: input.ThresholdID,
		Message:     input.Message,
		Severity:    input.Severity,
		Status:      input.Status,
		FiredAt:     time.Now(),
	}
	if err := s.store.CreateAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAlert(id string) (*model.Alert, error) {
	return s.store.GetAlert(id)
}

func (s *Service) ListAlerts(filter model.AlertFilter, page, size int) ([]*model.Alert, int, error) {
	all := s.store.ListAlerts()
	matched := make([]*model.Alert, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].FiredAt.After(matched[j].FiredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Alert{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAlert(id string, input model.Alert) (*model.Alert, error) {
	a, err := s.store.GetAlert(id)
	if err != nil {
		return nil, err
	}
	if input.Status != a.Status && !model.AlertCanTransition(a.Status, input.Status) {
		return nil, model.NewValidationError("status", "非法的状态流转")
	}
	a.Message = input.Message
	a.Severity = input.Severity
	a.Status = input.Status
	if a.Status == model.AlertStatusResolved && a.ResolvedAt.IsZero() {
		a.ResolvedAt = time.Now()
	}
	if err := a.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) BatchResolveAlerts(ids []string) (int, error) {
	resolved := 0
	for _, id := range ids {
		a, err := s.store.GetAlert(id)
		if err != nil {
			return resolved, err
		}
		if a.Status == model.AlertStatusResolved {
			continue
		}
		if !model.AlertCanTransition(a.Status, model.AlertStatusResolved) {
			return resolved, model.NewValidationError("status", "无法将告警转为已解决")
		}
		a.Status = model.AlertStatusResolved
		a.ResolvedAt = time.Now()
		if err := s.store.UpdateAlert(a); err != nil {
			return resolved, err
		}
		resolved++
	}
	return resolved, nil
}

func (s *Service) DeleteAlert(id string) error {
	return s.store.DeleteAlert(id)
}
