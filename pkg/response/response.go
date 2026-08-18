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
//
// 注意：必须在写入 body 前完成序列化。若先 WriteHeader 再用 Encoder.Encode
// 直接写 ResponseWriter，一旦编码失败（如值含 NaN/Inf），头部已提交无法回退，
// 调用方又吞掉错误，最终会返回已设状态码但响应体为空的响应（例如 HTTP 200 + 0 字节）。
// 因此先 Marshal 到 buffer：成功后再写头与体；失败则返回 500 错误响应。
func write(w http.ResponseWriter, status int, body interface{}) {
	payload, err := json.Marshal(body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":500,"message":"响应序列化失败"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}
