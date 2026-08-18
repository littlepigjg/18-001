// Package response 提供统一的 HTTP JSON 响应格式。
package response

import (
	"encoding/json"
	"net/http"
)

// Response 统一响应结构。Code 为 0 表示成功，非 0 表示业务错误码。
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Success 返回成功响应（HTTP 200）。
func Success(w http.ResponseWriter, data interface{}) {
	write(w, http.StatusOK, &Response{Code: 0, Message: "success", Data: data})
}

// Created 返回创建成功响应（HTTP 201）。
func Created(w http.ResponseWriter, data interface{}) {
	write(w, http.StatusCreated, &Response{Code: 0, Message: "created", Data: data})
}

// Error 返回错误响应。
func Error(w http.ResponseWriter, status int, code int, message string) {
	write(w, status, &Response{Code: code, Message: message})
}

// write 写入 JSON 响应。
func write(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
