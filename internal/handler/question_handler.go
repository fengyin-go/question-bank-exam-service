package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

func (s *Server) registerQuestionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/questions", s.createQuestion)
	mux.HandleFunc("POST /api/questions/import", s.importQuestions)
	mux.HandleFunc("GET /api/questions", s.listQuestions)
	mux.HandleFunc("GET /api/questions/{id}", s.getQuestion)
	mux.HandleFunc("PUT /api/questions/{id}", s.updateQuestion)
	mux.HandleFunc("DELETE /api/questions/{id}", s.deleteQuestion)
	mux.HandleFunc("GET /api/question-types", s.listQuestionTypes)
}

type createQuestionRequest struct {
	BankID     string   `json:"bank_id"`
	Type       string   `json:"type"`
	Content    string   `json:"content"`
	Options    []string `json:"options"`
	Answer     string   `json:"answer"`
	Difficulty string   `json:"difficulty"`
	Score      int      `json:"score"`
}

func (s *Server) createQuestion(w http.ResponseWriter, r *http.Request) {
	var req createQuestionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	q, err := s.svc.CreateQuestion(model.Question{
		BankID: req.BankID, Type: req.Type, Content: req.Content,
		Options: req.Options, Answer: req.Answer, Difficulty: req.Difficulty, Score: req.Score,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, q)
}

func (s *Server) listQuestions(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.QuestionFilter{
		BankID:     r.URL.Query().Get("bank_id"),
		Type:       r.URL.Query().Get("type"),
		Difficulty: r.URL.Query().Get("difficulty"),
		Status:     r.URL.Query().Get("status"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListQuestions(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getQuestion(w http.ResponseWriter, r *http.Request) {
	q, err := s.svc.GetQuestion(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, q)
}

func (s *Server) updateQuestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BankID     string   `json:"bank_id"`
		Type       string   `json:"type"`
		Content    string   `json:"content"`
		Options    []string `json:"options"`
		Answer     string   `json:"answer"`
		Difficulty string   `json:"difficulty"`
		Score      int      `json:"score"`
		Status     string   `json:"status"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	q, err := s.svc.UpdateQuestion(r.PathValue("id"), model.Question{
		BankID: req.BankID, Type: req.Type, Content: req.Content,
		Options: req.Options, Answer: req.Answer, Difficulty: req.Difficulty, Score: req.Score, Status: req.Status,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, q)
}

func (s *Server) deleteQuestion(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteQuestion(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type importQuestionsRequest struct {
	Questions []createQuestionRequest `json:"questions"`
}

func (s *Server) importQuestions(w http.ResponseWriter, r *http.Request) {
	var req importQuestionsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	questions := make([]model.Question, 0, len(req.Questions))
	for _, q := range req.Questions {
		questions = append(questions, model.Question{
			BankID: q.BankID, Type: q.Type, Content: q.Content,
			Options: q.Options, Answer: q.Answer, Difficulty: q.Difficulty, Score: q.Score,
		})
	}
	result, err := s.svc.BatchImportQuestions(questions)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, result)
}

func (s *Server) listQuestionTypes(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListQuestionTypes())
}
