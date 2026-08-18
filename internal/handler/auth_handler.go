package handler

import (
	"net/http"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/pkg/response"
)

// AuthHandler 认证相关接口。
type AuthHandler struct {
	auth *service.AuthService
}

// NewAuthHandler 创建认证处理器。
func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register POST /api/v1/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	user, err := h.auth.Register(&req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, 400, err.Error())
		return
	}
	response.Created(w, user)
}

// Login POST /api/v1/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, 400, "请求体格式错误")
		return
	}
	token, user, err := h.auth.Login(req.Username, req.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, 401, "用户名或密码错误")
		return
	}
	response.Success(w, &model.LoginResponse{Token: token, User: user})
}
