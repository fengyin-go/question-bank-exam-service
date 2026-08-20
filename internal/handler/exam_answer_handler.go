package handler

import (
	"net/http"

	"exam/pkg/httpx"
)

func (s *Server) registerExamAnswerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/exam-answers/{examID}", s.getExamAnswers)
	mux.HandleFunc("GET /api/questions/stats", s.questionStats)
}

// getExamAnswers 返回某次考试的逐题答题记录与判定结果。
func (s *Server) getExamAnswers(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.GetExamAnswers(r.PathValue("examID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, view)
}

// questionStats 返回试卷的题目正确率报表。
func (s *Server) questionStats(w http.ResponseWriter, r *http.Request) {
	paperID := r.URL.Query().Get("paper_id")
	if paperID == "" {
		httpx.BadRequest(w, "paper_id 不能为空")
		return
	}
	report, err := s.svc.GetQuestionStats(paperID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, report)
}

func (s *Server) registerExamPaperRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/papers/{id}/snapshot", s.snapshotPaper)
	mux.HandleFunc("GET /api/exam-papers", s.listExamPapers)
	mux.HandleFunc("GET /api/exam-papers/{id}", s.getExamPaper)
}

func (s *Server) snapshotPaper(w http.ResponseWriter, r *http.Request) {
	snap, err := s.svc.SnapshotPaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, snap)
}

func (s *Server) listExamPapers(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.ListExamPapers()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) getExamPaper(w http.ResponseWriter, r *http.Request) {
	snap, err := s.svc.GetExamPaper(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, snap)
}

// registerQuestionStatRoutes 题目正确率与试卷明细路由。
func (s *Server) registerQuestionStatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/papers/{id}/detail", s.paperDetail)
	mux.HandleFunc("GET /api/papers/{id}/detail-with-answer", s.paperDetailWithAnswer)
}

func (s *Server) paperDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetPaperDetail(r.PathValue("id"), false)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, detail)
}

func (s *Server) paperDetailWithAnswer(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetPaperDetail(r.PathValue("id"), true)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, detail)
}
