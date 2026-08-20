package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

func (s *Server) registerPaperRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/papers", s.createPaper)
	mux.HandleFunc("POST /api/papers/generate", s.generatePaper)
	mux.HandleFunc("POST /api/papers/generate-by-selections", s.generatePaperBySelections)
	mux.HandleFunc("GET /api/papers", s.listPapers)
	mux.HandleFunc("GET /api/papers/{id}", s.getPaper)
	mux.HandleFunc("PUT /api/papers/{id}", s.updatePaper)
	mux.HandleFunc("DELETE /api/papers/{id}", s.deletePaper)
	mux.HandleFunc("POST /api/papers/{id}/publish", s.publishPaper)
	mux.HandleFunc("POST /api/papers/{id}/archive", s.archivePaper)
}

type createPaperRequest struct {
	BankID          string   `json:"bank_id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	DurationMinutes int      `json:"duration_minutes"`
	QuestionIDs     []string `json:"question_ids"`
}

func (s *Server) createPaper(w http.ResponseWriter, r *http.Request) {
	var req createPaperRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreatePaper(model.Paper{
		BankID: req.BankID, Name: req.Name, Description: req.Description,
		DurationMinutes: req.DurationMinutes, QuestionIDs: req.QuestionIDs,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

type generatePaperRequest struct {
	BankID      string `json:"bank_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Count       int    `json:"count"`
	Duration    int    `json:"duration"`
	Difficulty  string `json:"difficulty"`
}

func (s *Server) generatePaper(w http.ResponseWriter, r *http.Request) {
	var req generatePaperRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.GeneratePaper(req.BankID, req.Name, req.Description, req.Count, req.Duration, req.Difficulty)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPapers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.PaperFilter{
		BankID:  r.URL.Query().Get("bank_id"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListPapers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPaper(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetPaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePaper(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name            string   `json:"name"`
		Description     string   `json:"description"`
		DurationMinutes int      `json:"duration_minutes"`
		QuestionIDs     []string `json:"question_ids"`
		Status          string   `json:"status"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdatePaper(r.PathValue("id"), model.Paper{
		Name: req.Name, Description: req.Description,
		DurationMinutes: req.DurationMinutes, QuestionIDs: req.QuestionIDs, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePaper(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeletePaper(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type generatePaperSelectionsRequest struct {
	BankID      string                      `json:"bank_id"`
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Duration    int                         `json:"duration"`
	Selections  []model.QuestionSelection   `json:"selections"`
}

func (s *Server) generatePaperBySelections(w http.ResponseWriter, r *http.Request) {
	var req generatePaperSelectionsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.GeneratePaperBySelections(req.BankID, req.Name, req.Description, req.Duration, req.Selections)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) publishPaper(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.PublishPaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) archivePaper(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.ArchivePaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}
