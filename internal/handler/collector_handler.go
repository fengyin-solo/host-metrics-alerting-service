package handler

import (
	"net/http"

	"sysmon/internal/model"
	"sysmon/pkg/httpx"
)

func (s *Server) registerCollectorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/collectors", s.createCollector)
	mux.HandleFunc("GET /api/collectors", s.listCollectors)
	mux.HandleFunc("GET /api/collectors/{id}", s.getCollector)
	mux.HandleFunc("PUT /api/collectors/{id}", s.updateCollector)
	mux.HandleFunc("POST /api/collectors/batch-toggle", s.batchToggleCollectors)
	mux.HandleFunc("DELETE /api/collectors/{id}", s.deleteCollector)
}

type createCollectorRequest struct {
	Name            string `json:"name"`
	HostID          string `json:"host_id"`
	IntervalSeconds int    `json:"interval_seconds"`
	Enabled         bool   `json:"enabled"`
}

func (s *Server) createCollector(w http.ResponseWriter, r *http.Request) {
	var req createCollectorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateCollector(model.Collector{Name: req.Name, HostID: req.HostID, IntervalSeconds: req.IntervalSeconds, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCollectors(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.CollectorFilter{
		HostID: r.URL.Query().Get("host_id"),
	}
	if r.URL.Query().Has("enabled") {
		v := r.URL.Query().Get("enabled") == "true"
		filter.Enabled = &v
	}
	items, total, err := s.svc.ListCollectors(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := s.svc.GetCollector(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type updateCollectorRequest struct {
	Name            string `json:"name"`
	HostID          string `json:"host_id"`
	IntervalSeconds int    `json:"interval_seconds"`
	Enabled         bool   `json:"enabled"`
}

func (s *Server) updateCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateCollectorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.UpdateCollector(id, model.Collector{Name: req.Name, HostID: req.HostID, IntervalSeconds: req.IntervalSeconds, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, c)
}

type batchToggleCollectorsRequest struct {
	IDs     []string `json:"ids"`
	Enabled bool     `json:"enabled"`
}

func (s *Server) batchToggleCollectors(w http.ResponseWriter, r *http.Request) {
	var req batchToggleCollectorsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchToggleCollectors(req.IDs, req.Enabled)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"updated": count})
}

func (s *Server) deleteCollector(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteCollector(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
