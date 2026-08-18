package handler

import (
	"net/http"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// PaperHandler 试卷管理接口。
type PaperHandler struct {
	svc *service.PaperService
}

// NewPaperHandler 创建试卷处理器。
func NewPaperHandler(svc *service.PaperService) *PaperHandler {
	return &PaperHandler{svc: svc}
}

// List GET /api/v1/papers
func (h *PaperHandler) List(w http.ResponseWriter, r *http.Request) {
	response.Success(w, h.svc.ListPapers())
}

// Get GET /api/v1/papers/{id}
func (h *PaperHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	paper, err := h.svc.GetPaper(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, paper)
}

// Create POST /api/v1/papers
func (h *PaperHandler) Create(w http.ResponseWriter, r *http.Request) {
	creator := currentUser(r).ID
	var req model.CreatePaperRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	paper, err := h.svc.CreatePaper(creator, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(w, paper)
}

// AutoGenerate POST /api/v1/papers/auto
func (h *PaperHandler) AutoGenerate(w http.ResponseWriter, r *http.Request) {
	creator := currentUser(r).ID
	var req model.AutoPaperRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	paper, err := h.svc.AutoGenerate(creator, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(w, paper)
}

// Publish POST /api/v1/papers/{id}/publish
func (h *PaperHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	paper, err := h.svc.Publish(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, paper)
}

// Delete DELETE /api/v1/papers/{id}
func (h *PaperHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	if err := h.svc.Delete(id); err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, nil)
}
