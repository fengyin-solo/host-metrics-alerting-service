package handler

import (
	"net/http"

	"sysmon/internal/model"
	"sysmon/pkg/httpx"
)

func (s *Server) registerSampleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/samples", s.createSample)
	mux.HandleFunc("POST /api/samples/batch", s.batchCreateSamples)
	mux.HandleFunc("GET /api/samples", s.listSamples)
	mux.HandleFunc("GET /api/samples/{id}", s.getSample)
	mux.HandleFunc("DELETE /api/samples/{id}", s.deleteSample)
}

type createSampleRequest struct {
	HostID   string  `json:"host_id"`
	MetricID string  `json:"metric_id"`
	Value    float64 `json:"value"`
}

func (s *Server) createSample(w http.ResponseWriter, r *http.Request) {
	var req createSampleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sa, err := s.svc.CreateSample(model.Sample{HostID: req.HostID, MetricID: req.MetricID, Value: req.Value})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sa)
}

type batchCreateSamplesRequest struct {
	Items []createSampleRequest `json:"items"`
}

func (s *Server) batchCreateSamples(w http.ResponseWriter, r *http.Request) {
	var req batchCreateSamplesRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	inputs := make([]model.Sample, 0, len(req.Items))
	for _, item := range req.Items {
		inputs = append(inputs, model.Sample{HostID: item.HostID, MetricID: item.MetricID, Value: item.Value})
	}
	results, err := s.svc.BatchCreateSamples(inputs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}

func (s *Server) listSamples(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.SampleFilter{
		HostID:   r.URL.Query().Get("host_id"),
		MetricID: r.URL.Query().Get("metric_id"),
	}
	items, total, err := s.svc.ListSamples(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sa, err := s.svc.GetSample(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sa)
}

func (s *Server) deleteSample(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteSample(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
