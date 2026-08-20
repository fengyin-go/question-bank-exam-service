package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

func (s *Server) registerExamRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/exams", s.createExam)
	mux.HandleFunc("GET /api/exams", s.listExams)
	mux.HandleFunc("GET /api/exams/{id}", s.getExam)
	mux.HandleFunc("POST /api/exams/{id}/start", s.startExam)
	mux.HandleFunc("POST /api/exams/{id}/submit", s.submitExam)
	mux.HandleFunc("POST /api/exams/{id}/grade", s.gradeExam)
	mux.HandleFunc("DELETE /api/exams/{id}", s.deleteExam)
}

type createExamRequest struct {
	PaperID string `json:"paper_id"`
	UserID  string `json:"user_id"`
}

func (s *Server) createExam(w http.ResponseWriter, r *http.Request) {
	var req createExamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.CreateExam(model.Exam{PaperID: req.PaperID, UserID: req.UserID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, e)
}

func (s *Server) listExams(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ExamFilter{
		PaperID: r.URL.Query().Get("paper_id"),
		UserID:  r.URL.Query().Get("user_id"),
		Status:  r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListExamViews(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getExam(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.GetExamView(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) startExam(w http.ResponseWriter, r *http.Request) {
	e, err := s.svc.StartExam(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

type submitExamRequest struct {
	Answers map[string]string `json:"answers"`
}

func (s *Server) submitExam(w http.ResponseWriter, r *http.Request) {
	var req submitExamRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	e, err := s.svc.SubmitExam(r.PathValue("id"), req.Answers)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, e)
}

func (s *Server) gradeExam(w http.ResponseWriter, r *http.Request) {
	sc, err := s.svc.GradeExam(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sc)
}

func (s *Server) deleteExam(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteExam(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
