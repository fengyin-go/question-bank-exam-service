package handler

import (
	"net/http"

	"exam/internal/model"
	"exam/pkg/httpx"
)

func (s *Server) registerBankRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/banks", s.createBank)
	mux.HandleFunc("GET /api/banks", s.listBanks)
	mux.HandleFunc("GET /api/banks/{id}", s.getBank)
	mux.HandleFunc("GET /api/banks/{id}/detail", s.getBankDetail)
	mux.HandleFunc("PUT /api/banks/{id}", s.updateBank)
	mux.HandleFunc("DELETE /api/banks/{id}", s.deleteBank)
}

type createBankRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

func (s *Server) createBank(w http.ResponseWriter, r *http.Request) {
	var req createBankRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.CreateBank(model.Bank{Name: req.Name, Description: req.Description, Category: req.Category})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, b)
}

func (s *Server) listBanks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.BankFilter{
		Category: r.URL.Query().Get("category"),
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListBanks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBank(w http.ResponseWriter, r *http.Request) {
	b, err := s.svc.GetBank(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) updateBank(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Category    string `json:"category"`
		Status      string `json:"status"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.UpdateBank(r.PathValue("id"), model.Bank{Name: req.Name, Description: req.Description, Category: req.Category, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) deleteBank(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteBank(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) getBankDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := s.svc.GetBankDetail(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, detail)
}
