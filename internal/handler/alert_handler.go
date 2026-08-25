package handler

import (
	"net/http"

	"sysmon/internal/model"
	"sysmon/pkg/httpx"
)

func (s *Server) registerAlertRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/alerts", s.createAlert)
	mux.HandleFunc("GET /api/alerts", s.listAlerts)
	mux.HandleFunc("GET /api/alerts/{id}", s.getAlert)
	mux.HandleFunc("PUT /api/alerts/{id}", s.updateAlert)
	mux.HandleFunc("POST /api/alerts/batch-resolve", s.batchResolveAlerts)
	mux.HandleFunc("DELETE /api/alerts/{id}", s.deleteAlert)
}

type createAlertRequest struct {
	HostID      string `json:"host_id"`
	MetricID    string `json:"metric_id"`
	ThresholdID string `json:"threshold_id"`
	Message     string `json:"message"`
	Severity    string `json:"severity"`
	Status      string `json:"status"`
}

func (s *Server) createAlert(w http.ResponseWriter, r *http.Request) {
	var req createAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.CreateAlert(model.Alert{HostID: req.HostID, MetricID: req.MetricID, ThresholdID: req.ThresholdID, Message: req.Message, Severity: req.Severity, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, a)
}

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AlertFilter{
		Status:   r.URL.Query().Get("status"),
		Severity: r.URL.Query().Get("severity"),
		HostID:   r.URL.Query().Get("host_id"),
	}
	items, total, err := s.svc.ListAlerts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.svc.GetAlert(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type updateAlertRequest struct {
	Message  string `json:"message"`
	Severity string `json:"severity"`
	Status   string `json:"status"`
}

func (s *Server) updateAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAlertRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	a, err := s.svc.UpdateAlert(id, model.Alert{Message: req.Message, Severity: req.Severity, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, a)
}

type batchResolveAlertsRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchResolveAlerts(w http.ResponseWriter, r *http.Request) {
	var req batchResolveAlertsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchResolveAlerts(req.IDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"resolved": count})
}

func (s *Server) deleteAlert(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAlert(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
