package handler

import (
	"net/http"

	"sysmon/internal/model"
	"sysmon/pkg/httpx"
)

func (s *Server) registerHostRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/hosts", s.createHost)
	mux.HandleFunc("GET /api/hosts", s.listHosts)
	mux.HandleFunc("GET /api/hosts/{id}", s.getHost)
	mux.HandleFunc("PUT /api/hosts/{id}", s.updateHost)
	mux.HandleFunc("DELETE /api/hosts/{id}", s.deleteHost)
}

type createHostRequest struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

func (s *Server) createHost(w http.ResponseWriter, r *http.Request) {
	var req createHostRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.CreateHost(model.Host{Name: req.Name, Addr: req.Addr, OS: req.OS, Arch: req.Arch})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, h)
}

func (s *Server) listHosts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HostFilter{
		Status:  r.URL.Query().Get("status"),
		OS:      r.URL.Query().Get("os"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListHosts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h, err := s.svc.GetHost(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

type updateHostRequest struct {
	Name   string `json:"name"`
	Addr   string `json:"addr"`
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	Status string `json:"status"`
}

func (s *Server) updateHost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateHostRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.UpdateHost(id, model.Host{Name: req.Name, Addr: req.Addr, OS: req.OS, Arch: req.Arch, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) deleteHost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteHost(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
