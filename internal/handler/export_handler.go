package handler

import (
	"net/http"

	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// ExportHandler 数据导出接口。
type ExportHandler struct {
	svc *service.ExportService
}

// NewExportHandler 创建导出处理器。
func NewExportHandler(svc *service.ExportService) *ExportHandler {
	return &ExportHandler{svc: svc}
}

// Export GET /api/v1/export?file=xxx
func (h *ExportHandler) Export(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")
	if fileName == "" {
		response.Error(w, http.StatusBadRequest, 400, "缺少文件名")
		return
	}
	data, err := h.svc.ExportReport(fileName)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=\"report.json\"")
	_, _ = w.Write(data)
}
