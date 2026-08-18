package handler

import (
	"net/http"

	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// StatisticHandler 成绩统计接口。
type StatisticHandler struct {
	svc *service.StatisticService
}

// NewStatisticHandler 创建统计处理器。
func NewStatisticHandler(svc *service.StatisticService) *StatisticHandler {
	return &StatisticHandler{svc: svc}
}

// Get GET /api/v1/statistics
func (h *StatisticHandler) Get(w http.ResponseWriter, r *http.Request) {
	response.Success(w, h.svc.GetStatistics())
}
