package handler

import (
	"net/http"

	"sysmon/internal/model"
	"sysmon/pkg/httpx"
)

func (s *Server) registerThresholdRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/thresholds", s.createThreshold)
	mux.HandleFunc("GET /api/thresholds", s.listThresholds)
	mux.HandleFunc("GET /api/thresholds/{id}", s.getThreshold)
	mux.HandleFunc("PUT /api/thresholds/{id}", s.updateThreshold)
	mux.HandleFunc("DELETE /api/thresholds/{id}", s.deleteThreshold)
}

type createThresholdRequest struct {
	HostID   string  `json:"host_id"`
	MetricID string  `json:"metric_id"`
	Operator string  `json:"operator"`
	Value    float64 `json:"value"`
	Severity string  `json:"severity"`
	Enabled  bool    `json:"enabled"`
}

func (s *Server) createThreshold(w http.ResponseWriter, r *http.Request) {
	var req createThresholdRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateThreshold(model.Threshold{HostID: req.HostID, MetricID: req.MetricID, Operator: req.Operator, Value: req.Value, Severity: req.Severity, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listThresholds(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ThresholdFilter{
		HostID:   r.URL.Query().Get("host_id"),
		MetricID: r.URL.Query().Get("metric_id"),
	}
	if r.URL.Query().Has("enabled") {
		v := r.URL.Query().Get("enabled") == "true"
		filter.Enabled = &v
	}
	items, total, err := s.svc.ListThresholds(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getThreshold(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, err := s.svc.GetThreshold(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type updateThresholdRequest struct {
	HostID   string  `json:"host_id"`
	MetricID string  `json:"metric_id"`
	Operator string  `json:"operator"`
	Value    float64 `json:"value"`
	Severity string  `json:"severity"`
	Enabled  bool    `json:"enabled"`
}

func (s *Server) updateThreshold(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateThresholdRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.UpdateThreshold(id, model.Threshold{HostID: req.HostID, MetricID: req.MetricID, Operator: req.Operator, Value: req.Value, Severity: req.Severity, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteThreshold(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteThreshold(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
