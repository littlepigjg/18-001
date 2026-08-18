package handler

import (
	"net/http"

	"exam-system/pkg/response"
)

// HealthHandler 健康检查接口。
type HealthHandler struct {
	ready func() bool
}

// NewHealthHandler 创建健康检查处理器。
func NewHealthHandler(ready func() bool) *HealthHandler {
	if ready == nil {
		ready = func() bool { return true }
	}
	return &HealthHandler{ready: ready}
}

// Health GET /health
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.Success(w, map[string]string{"status": "ok"})
}

// Ready GET /ready
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	if !h.ready() {
		response.Error(w, http.StatusServiceUnavailable, 503, "not ready")
		return
	}
	response.Success(w, map[string]string{"status": "ready"})
}
