package handler

import (
	"net/http"
	"strconv"

	"exam/pkg/httpx"
)

func (s *Server) registerReportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/reports/scores", s.scoreReport)
	mux.HandleFunc("GET /api/reports/users", s.userReport)
	mux.HandleFunc("GET /api/reports/papers", s.paperReport)
	mux.HandleFunc("GET /api/reports/users/{id}/average", s.userAverageScore)
	mux.HandleFunc("GET /api/stats/global", s.globalStats)
}

func (s *Server) userReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.svc.GenerateUserReport()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

func (s *Server) paperReport(w http.ResponseWriter, r *http.Request) {
	report, err := s.svc.GeneratePaperReport()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

func (s *Server) userAverageScore(w http.ResponseWriter, r *http.Request) {
	avg, err := s.svc.AverageScoreByUser(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"user_id": r.PathValue("id"), "average_score": avg})
}

func (s *Server) scoreReport(w http.ResponseWriter, r *http.Request) {
	paperID := r.URL.Query().Get("paper_id")
	if paperID == "" {
		httpx.BadRequest(w, "paper_id 不能为空")
		return
	}
	topN := 10
	if v := r.URL.Query().Get("top_n"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			topN = n
		}
	}
	report, err := s.svc.GenerateScoreReport(paperID, topN)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

func (s *Server) globalStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.GlobalStats())
}
