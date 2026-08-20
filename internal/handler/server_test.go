package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"exam/internal/config"
	"exam/internal/model"
	"exam/internal/service"
	"exam/internal/store"
	"exam/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100, PassScore: 60}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(store.NewMemoryStore(), log, cfg)
	return NewServer(svc, log, cfg)
}

func (s *Server) doJSON(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Routes().ServeHTTP(w, req)
	return w
}

// decodeData 解析统一响应并返回 data 字段。
func decodeData(t *testing.T, rec *httptest.ResponseRecorder, data interface{}) {
	t.Helper()
	var resp struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v, body=%s", err, rec.Body.String())
	}
	if resp.Code != 0 {
		t.Fatalf("want code 0, got %d (%s), body=%s", resp.Code, resp.Message, rec.Body.String())
	}
	if data != nil && len(resp.Data) > 0 {
		if err := json.Unmarshal(resp.Data, data); err != nil {
			t.Fatalf("decode data: %v, body=%s", err, rec.Body.String())
		}
	}
}

func decodeErrorCode(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()
	var resp struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	return resp.Code
}

func (s *Server) seedBankViaAPI(t *testing.T) string {
	t.Helper()
	rec := s.doJSON(t, "POST", "/api/banks", `{"name":"数学题库","category":"理科"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create bank status=%d body=%s", rec.Code, rec.Body.String())
	}
	var b struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &b)
	return b.ID
}

func (s *Server) seedQuestionViaAPI(t *testing.T, bankID string) string {
	t.Helper()
	body := `{"bank_id":"` + bankID + `","type":"single_choice","content":"1+1=?","options":["A","B"],"answer":"2","score":10}`
	rec := s.doJSON(t, "POST", "/api/questions", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create question status=%d body=%s", rec.Code, rec.Body.String())
	}
	var q struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &q)
	return q.ID
}

func (s *Server) seedUserViaAPI(t *testing.T) string {
	t.Helper()
	rec := s.doJSON(t, "POST", "/api/users", `{"username":"alice","password":"secret123","email":"alice@x.com"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", rec.Code, rec.Body.String())
	}
	var u struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &u)
	return u.ID
}

func TestCreateBankViaAPI(t *testing.T) {
	s := newTestServer()
	rec := s.doJSON(t, "POST", "/api/banks", `{"name":"英语","category":"文科"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 缺少分类 -> 400
	rec = s.doJSON(t, "POST", "/api/banks", `{"name":"无分类"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestBankListAndDetailViaAPI(t *testing.T) {
	s := newTestServer()
	bankID := s.seedBankViaAPI(t)
	q1 := s.seedQuestionViaAPI(t, bankID)
	q2 := s.seedQuestionViaAPI(t, bankID)
	_ = q1
	_ = q2

	rec := s.doJSON(t, "GET", "/api/banks?category=理科", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d", rec.Code)
	}
	rec = s.doJSON(t, "GET", "/api/banks/"+bankID+"/detail", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", rec.Code, rec.Body.String())
	}
	var detail struct {
		QuestionCount int `json:"question_count"`
		ActiveCount   int `json:"active_count"`
	}
	decodeData(t, rec, &detail)
	if detail.QuestionCount != 2 || detail.ActiveCount != 2 {
		t.Fatalf("want 2 questions, got %+v", detail)
	}
}

func TestQuestionCRUDViaAPI(t *testing.T) {
	s := newTestServer()
	bankID := s.seedBankViaAPI(t)
	rec := s.doJSON(t, "POST", "/api/questions", `{"bank_id":"`+bankID+`","type":"true_false","content":"地球是圆的","options":["对","错"],"answer":"对","score":5}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	var q struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &q)

	rec = s.doJSON(t, "GET", "/api/questions/"+q.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status=%d", rec.Code)
	}
	// 筛选
	rec = s.doJSON(t, "GET", "/api/questions?type=true_false&bank_id="+bankID, "")
	var page struct {
		Pagination struct {
			Total int `json:"total"`
		} `json:"pagination"`
	}
	decodeData(t, rec, &page)
	if page.Pagination.Total != 1 {
		t.Fatalf("want 1, got %d", page.Pagination.Total)
	}
	// 题库不存在 -> 400
	rec = s.doJSON(t, "POST", "/api/questions", `{"bank_id":"nope","content":"x","answer":"A","score":5}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for missing bank, got %d", rec.Code)
	}
}

func TestPaperGenerateAndLifecycleViaAPI(t *testing.T) {
	s := newTestServer()
	bankID := s.seedBankViaAPI(t)
	for i := 0; i < 5; i++ {
		s.seedQuestionViaAPI(t, bankID)
	}
	// 随机组卷
	rec := s.doJSON(t, "POST", "/api/papers/generate", `{"bank_id":"`+bankID+`","name":"随机卷","count":3,"duration":30}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("generate status=%d body=%s", rec.Code, rec.Body.String())
	}
	var p struct {
		ID         string   `json:"id"`
		TotalScore int      `json:"total_score"`
		Status     string   `json:"status"`
		QuestionIDs []string `json:"question_ids"`
	}
	decodeData(t, rec, &p)
	if len(p.QuestionIDs) != 3 || p.TotalScore != 30 {
		t.Fatalf("want 3 questions/30 score, got %+v", p)
	}
	// 快照
	rec = s.doJSON(t, "POST", "/api/papers/"+p.ID+"/snapshot", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("snapshot status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 题库题目不足 -> 400
	rec = s.doJSON(t, "POST", "/api/papers/generate", `{"bank_id":"`+bankID+`","name":"超量","count":99,"duration":30}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for insufficient, got %d", rec.Code)
	}
}

func TestPaperDetailViaAPI(t *testing.T) {
	s := newTestServer()
	bankID := s.seedBankViaAPI(t)
	qid := s.seedQuestionViaAPI(t, bankID)
	rec := s.doJSON(t, "POST", "/api/papers", `{"bank_id":"`+bankID+`","name":"期末","duration_minutes":60,"question_ids":["`+qid+`"]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create paper status=%d body=%s", rec.Code, rec.Body.String())
	}
	var p struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &p)
	rec = s.doJSON(t, "GET", "/api/papers/"+p.ID+"/detail", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail status=%d", rec.Code)
	}
	var detail struct {
		Total int `json:"total"`
		Items []struct {
			Content string `json:"content"`
		} `json:"items"`
	}
	decodeData(t, rec, &detail)
	if detail.Total != 10 || len(detail.Items) != 1 {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	// 带答案
	rec = s.doJSON(t, "GET", "/api/papers/"+p.ID+"/detail-with-answer", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail-with-answer status=%d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"answers"`) {
		t.Fatalf("want answers field, body=%s", rec.Body.String())
	}
}

func TestExamFlowViaAPI(t *testing.T) {
	s := newTestServer()
	userID := s.seedUserViaAPI(t)
	bankID := s.seedBankViaAPI(t)
	q1 := s.seedQuestionViaAPI(t, bankID)
	q2 := s.seedQuestionViaAPI(t, bankID)
	rec := s.doJSON(t, "POST", "/api/papers", `{"bank_id":"`+bankID+`","name":"期中","duration_minutes":30,"question_ids":["`+q1+`","`+q2+`"]}`)
	var p struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &p)

	// 创建考试
	rec = s.doJSON(t, "POST", "/api/exams", `{"paper_id":"`+p.ID+`","user_id":"`+userID+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create exam status=%d body=%s", rec.Code, rec.Body.String())
	}
	var e struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	decodeData(t, rec, &e)
	if e.Status != model.ExamNotStarted {
		t.Fatalf("want not_started, got %s", e.Status)
	}
	// 开始
	rec = s.doJSON(t, "POST", "/api/exams/"+e.ID+"/start", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 提交
	rec = s.doJSON(t, "POST", "/api/exams/"+e.ID+"/submit", `{"answers":{"`+q1+`":"2","`+q2+`":"3"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 判分
	rec = s.doJSON(t, "POST", "/api/exams/"+e.ID+"/grade", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("grade status=%d body=%s", rec.Code, rec.Body.String())
	}
	var score struct {
		TotalScore int    `json:"total_score"`
		MaxScore   int    `json:"max_score"`
		Passed     bool   `json:"passed"`
		ID         string `json:"id"`
	}
	decodeData(t, rec, &score)
	if score.TotalScore != 10 || score.MaxScore != 20 {
		t.Fatalf("want 10/20, got %+v", score)
	}
	// 答题记录
	rec = s.doJSON(t, "GET", "/api/exam-answers/"+e.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("answers status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "正确") {
		t.Fatalf("want answer details, body=%s", rec.Body.String())
	}
	// 题目正确率
	rec = s.doJSON(t, "GET", "/api/questions/stats?paper_id="+p.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 非法的作答题目 -> 400
	rec = s.doJSON(t, "POST", "/api/exams", `{"paper_id":"`+p.ID+`","user_id":"`+userID+`"}`)
	var e2 struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &e2)
	s.doJSON(t, "POST", "/api/exams/"+e2.ID+"/start", "")
	rec = s.doJSON(t, "POST", "/api/exams/"+e2.ID+"/submit", `{"answers":{"not-exist":"x"}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for invalid answer, got %d body=%s", rec.Code, rec.Body.String())
	}
	// 不存在考试的答题记录 -> 404
	rec = s.doJSON(t, "GET", "/api/exam-answers/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	// 不存在试卷的题目统计 -> 404
	rec = s.doJSON(t, "GET", "/api/questions/stats?paper_id=nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	// 缺 paper_id 的题目统计 -> 400
	rec = s.doJSON(t, "GET", "/api/questions/stats", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestScoresAndReportsViaAPI(t *testing.T) {
	s := newTestServer()
	userID := s.seedUserViaAPI(t)
	bankID := s.seedBankViaAPI(t)
	qid := s.seedQuestionViaAPI(t, bankID)
	rec := s.doJSON(t, "POST", "/api/papers", `{"bank_id":"`+bankID+`","name":"考试","duration_minutes":30,"question_ids":["`+qid+`"]}`)
	var p struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &p)
	rec = s.doJSON(t, "POST", "/api/exams", `{"paper_id":"`+p.ID+`","user_id":"`+userID+`"}`)
	var e struct {
		ID string `json:"id"`
	}
	decodeData(t, rec, &e)
	s.doJSON(t, "POST", "/api/exams/"+e.ID+"/start", "")
	s.doJSON(t, "POST", "/api/exams/"+e.ID+"/submit", `{"answers":{"`+qid+`":"2"}}`)
	s.doJSON(t, "POST", "/api/exams/"+e.ID+"/grade", "")

	// 成绩列表
	rec = s.doJSON(t, "GET", "/api/scores?user_id="+userID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("scores status=%d", rec.Code)
	}
	// 考试视图（含 paper_name 与成绩）
	rec = s.doJSON(t, "GET", "/api/exams/"+e.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("exam view status=%d", rec.Code)
	}
	var examView struct {
		PaperName string `json:"paper_name"`
		Status    string `json:"status"`
	}
	decodeData(t, rec, &examView)
	if examView.PaperName != "考试" {
		t.Fatalf("want paper name 考试, got %s", examView.PaperName)
	}
	if examView.Status != model.ExamGraded {
		t.Fatalf("want graded, got %s", examView.Status)
	}
	// 按考试查成绩
	rec = s.doJSON(t, "GET", "/api/exams/"+e.ID+"/score", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("exam score status=%d", rec.Code)
	}
	// 排行榜
	rec = s.doJSON(t, "GET", "/api/scores/ranking?paper_id="+p.ID+"&limit=5", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("ranking status=%d", rec.Code)
	}
	// 成绩报表
	rec = s.doJSON(t, "GET", "/api/reports/scores?paper_id="+p.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("report status=%d body=%s", rec.Code, rec.Body.String())
	}
	var report struct {
		TotalCount int `json:"total_count"`
	}
	decodeData(t, rec, &report)
	if report.TotalCount != 1 {
		t.Fatalf("want 1, got %d", report.TotalCount)
	}
	// 用户报表
	rec = s.doJSON(t, "GET", "/api/reports/users", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("user report status=%d", rec.Code)
	}
	var userReport struct {
		Items []struct {
			UserID       string  `json:"user_id"`
			ExamCount    int     `json:"exam_count"`
			AverageScore float64 `json:"average_score"`
		} `json:"items"`
	}
	decodeData(t, rec, &userReport)
	if len(userReport.Items) != 1 || userReport.Items[0].ExamCount != 1 {
		t.Fatalf("unexpected user report: %+v", userReport)
	}
	if userReport.Items[0].AverageScore != 10 {
		t.Fatalf("want average 10, got %f", userReport.Items[0].AverageScore)
	}
	// 试卷报表
	rec = s.doJSON(t, "GET", "/api/reports/papers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("paper report status=%d", rec.Code)
	}
	var paperReport struct {
		Items []struct {
			PaperID    string  `json:"paper_id"`
			Name       string  `json:"name"`
			ExamCount  int     `json:"exam_count"`
			PassRate   float64 `json:"pass_rate"`
		} `json:"items"`
	}
	decodeData(t, rec, &paperReport)
	if len(paperReport.Items) != 1 || paperReport.Items[0].Name != "考试" {
		t.Fatalf("unexpected paper report: %+v", paperReport)
	}
	if paperReport.Items[0].PassRate != 100 {
		t.Fatalf("want pass rate 100, got %f", paperReport.Items[0].PassRate)
	}
	// 用户平均分
	rec = s.doJSON(t, "GET", "/api/reports/users/"+userID+"/average", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("average status=%d body=%s", rec.Code, rec.Body.String())
	}
	var avg struct {
		AverageScore float64 `json:"average_score"`
	}
	decodeData(t, rec, &avg)
	if avg.AverageScore != 10 {
		t.Fatalf("want average 10, got %f", avg.AverageScore)
	}
	// 不存在的用户平均分 -> 400
	rec = s.doJSON(t, "GET", "/api/reports/users/nope/average", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for missing user, got %d", rec.Code)
	}
	// 全局统计
	rec = s.doJSON(t, "GET", "/api/stats/global", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("global stats status=%d", rec.Code)
	}
}

func TestAuthAndUsersViaAPI(t *testing.T) {
	s := newTestServer()
	rec := s.doJSON(t, "POST", "/api/users", `{"username":"bob","password":"pass123"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 登录
	rec = s.doJSON(t, "POST", "/api/auth/login", `{"username":"bob","password":"pass123"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 错误密码 -> 400
	rec = s.doJSON(t, "POST", "/api/auth/login", `{"username":"bob","password":"wrong"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
	// 改密
	var u struct {
		ID string `json:"id"`
	}
	decodeData(t, s.doJSON(t, "POST", "/api/auth/login", `{"username":"bob","password":"pass123"}`), &u)
	rec = s.doJSON(t, "POST", "/api/users/"+u.ID+"/change-password", `{"old_password":"pass123","new_password":"newpass"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("change password status=%d body=%s", rec.Code, rec.Body.String())
	}
	// 用户列表筛选
	rec = s.doJSON(t, "GET", "/api/users?keyword=bob", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list users status=%d", rec.Code)
	}
}

func TestNotFoundAndConflictViaAPI(t *testing.T) {
	s := newTestServer()
	// 404
	rec := s.doJSON(t, "GET", "/api/banks/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	rec = s.doJSON(t, "GET", "/api/scores/ranking?paper_id=nope", "")
	// 排行榜对不存在的试卷不报错（返回空）
	if rec.Code != http.StatusOK {
		t.Fatalf("ranking status=%d", rec.Code)
	}
	// 更新不存在 -> 404
	rec = s.doJSON(t, "PUT", "/api/questions/nope", `{"content":"x"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	// 删除不存在 -> 404
	rec = s.doJSON(t, "DELETE", "/api/exams/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	// 非法 JSON -> 400
	rec = s.doJSON(t, "POST", "/api/banks", `{bad json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for bad json, got %d", rec.Code)
	}
	// 重复用户名 -> 400
	_ = s.doJSON(t, "POST", "/api/users", `{"username":"dup","password":"x"}`)
	rec = s.doJSON(t, "POST", "/api/users", `{"username":"dup","password":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for duplicate username, got %d", rec.Code)
	}
}

func TestWriteServiceErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"validation", model.NewValidationError("f", "m"), http.StatusBadRequest},
		{"not found", store.ErrNotFound, http.StatusNotFound},
		{"conflict", store.ErrConflict, http.StatusConflict},
		{"internal", errInternal("boom"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			writeServiceError(w, c.err)
			if w.Code != c.want {
				t.Fatalf("want %d, got %d", c.want, w.Code)
			}
		})
	}
}

type errInternal string

func (e errInternal) Error() string { return string(e) }

func TestMaxPageSizeConfig(t *testing.T) {
	cfg := &config.Config{MaxPageSize: 5}
	log := logger.NewLevel(logger.LevelError)
	svc := service.New(store.NewMemoryStore(), log, cfg)
	s := NewServer(svc, log, cfg)
	if s.maxPageSize() != 5 {
		t.Fatalf("want 5, got %d", s.maxPageSize())
	}
	s2 := NewServer(svc, log, nil)
	if s2.maxPageSize() != 100 {
		t.Fatalf("want default 100, got %d", s2.maxPageSize())
	}
}

func TestImportQuestionsViaAPI(t *testing.T) {
	s := newTestServer()
	bankID := s.seedBankViaAPI(t)
	body := `{"questions":[
		{"bank_id":"` + bankID + `","type":"single_choice","content":"1+1=?","options":["2","3"],"answer":"2","score":5},
		{"bank_id":"` + bankID + `","type":"single_choice","content":"2+2=?","options":["4","5"],"answer":"4","score":5},
		{"type":"single_choice","content":"无题库","options":["A","B"],"answer":"A","score":5}
	]}`
	rec := s.doJSON(t, "POST", "/api/questions/import", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("import status=%d body=%s", rec.Code, rec.Body.String())
	}
	var result struct {
		Success []interface{} `json:"success"`
		Failed  []struct {
			Index int `json:"index"`
		} `json:"failed"`
	}
	decodeData(t, rec, &result)
	if len(result.Success) != 2 || len(result.Failed) != 1 {
		t.Fatalf("success=%d failed=%d", len(result.Success), len(result.Failed))
	}
	if result.Failed[0].Index != 2 {
		t.Fatalf("want failed index 2, got %d", result.Failed[0].Index)
	}
	// 空列表 -> 400
	rec = s.doJSON(t, "POST", "/api/questions/import", `{"questions":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for empty import, got %d", rec.Code)
	}
	// 题型列表
	rec = s.doJSON(t, "GET", "/api/question-types", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("types status=%d", rec.Code)
	}
}
