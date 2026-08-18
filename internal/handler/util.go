package handler

import (
	"encoding/json"
	"net/http"

	"exam-system/internal/model"
)

// decodeJSON 解析 JSON 请求体。
func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

// pathParam 返回路由中的路径参数。
func pathParam(r *http.Request, name string) string {
	return r.PathValue(name)
}

// currentUser 从上下文取当前登录用户。
func currentUser(r *http.Request) *model.User {
	user, _ := userFromContext(r.Context())
	return user
}
