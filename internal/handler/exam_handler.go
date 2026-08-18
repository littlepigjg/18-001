package handler

import (
	"net/http"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// ExamHandler 考试作答接口。
type ExamHandler struct {
	svc *service.ExamService
}

// NewExamHandler 创建考试处理器。
func NewExamHandler(svc *service.ExamService) *ExamHandler {
	return &ExamHandler{svc: svc}
}

// Start POST /api/v1/exams/start
func (h *ExamHandler) Start(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PaperID string `json:"paper_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	if req.PaperID == "" {
		response.Error(w, http.StatusBadRequest, 400, "缺少试卷 ID")
		return
	}
	exam, err := h.svc.StartExam(currentUser(r).ID, req.PaperID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(w, exam)
}

// Submit POST /api/v1/exams/{id}/submit
func (h *ExamHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	var req model.SubmitExamRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	exam, err := h.svc.SubmitExam(id, req.Answers)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Success(w, exam)
}

// Get GET /api/v1/exams/{id}
func (h *ExamHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := pathParam(r, "id")
	exam, err := h.svc.GetExam(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, 404, err.Error())
		return
	}
	response.Success(w, exam)
}

// ListMine GET /api/v1/exams
func (h *ExamHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	response.Success(w, h.svc.ListUserExams(currentUser(r).ID))
}
