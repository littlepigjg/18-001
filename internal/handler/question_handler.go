package handler

import (
	"errors"
	"net/http"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// QuestionHandler 题库管理接口。
type QuestionHandler struct {
	svc *service.QuestionService
}

// NewQuestionHandler 创建题库处理器。
func NewQuestionHandler(svc *service.QuestionService) *QuestionHandler {
	return &QuestionHandler{svc: svc}
}

// List GET /api/v1/questions
func (h *QuestionHandler) List(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	keyword := r.URL.Query().Get("keyword")
	questions, err := h.svc.ListQuestions(category, keyword)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(w, questions)
}

// Create POST /api/v1/questions
func (h *QuestionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateQuestionRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	q, err := h.svc.CreateQuestion(&req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(w, q)
}

// Get GET /api/v1/questions/{id}
func (h *QuestionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	q, err := h.svc.GetQuestion(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, q)
}

// Update PUT /api/v1/questions/{id}
func (h *QuestionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	var req model.CreateQuestionRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	q, err := h.svc.UpdateQuestion(id, &req)
	if err != nil {
		if errors.Is(err, service.ErrQuestionNotFound) {
			response.Error(w, http.StatusNotFound, 404, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(w, q)
}

// Delete DELETE /api/v1/questions/{id}
func (h *QuestionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	if err := h.svc.DeleteQuestion(id); err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, nil)
}
