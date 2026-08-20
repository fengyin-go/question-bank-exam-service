package handler

import (
	"net/http"
	"strconv"

	"exam/internal/model"
	"exam/pkg/httpx"
)

func (s *Server) registerScoreRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/scores", s.listScores)
	mux.HandleFunc("GET /api/scores/{id}", s.getScore)
	mux.HandleFunc("GET /api/exams/{id}/score", s.getScoreByExam)
	mux.HandleFunc("GET /api/scores/ranking", s.scoreRanking)
}

func (s *Server) listScores(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ScoreFilter{
		UserID:  r.URL.Query().Get("user_id"),
		PaperID: r.URL.Query().Get("paper_id"),
	}
	if v := r.URL.Query().Get("passed"); v != "" {
		passed := v == "true"
		filter.Passed = &passed
	}
	items, total, err := s.svc.ListScores(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getScore(w http.ResponseWriter, r *http.Request) {
	sc, err := s.svc.GetScore(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

func (s *Server) getScoreByExam(w http.ResponseWriter, r *http.Request) {
	sc, err := s.svc.GetScoreByExam(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

func (s *Server) scoreRanking(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := s.svc.ScoreRanking(r.URL.Query().Get("paper_id"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
