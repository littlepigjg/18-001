package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/pkg/logger"
	"exam-system/pkg/response"
)

type contextKey string

const contextKeyUser contextKey = "auth-user"

// Middleware 存放中间件依赖。
type Middleware struct {
	auth *service.AuthService
	log  *logger.Logger
}

// NewMiddleware 创建中间件。
func NewMiddleware(auth *service.AuthService, log *logger.Logger) *Middleware {
	return &Middleware{auth: auth, log: log}
}

// Authenticate 认证中间件：校验 Bearer Token 并将用户注入上下文。
func (m *Middleware) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			response.Error(w, http.StatusUnauthorized, 401, "缺少认证信息")
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(w, http.StatusUnauthorized, 401, "认证格式错误")
			return
		}
		user, err := m.auth.VerifyToken(parts[1])
		if err != nil {
			response.Error(w, http.StatusUnauthorized, 401, "认证失败")
			return
		}
		ctx := context.WithValue(r.Context(), contextKeyUser, user)
		next(w, r.WithContext(ctx))
	}
}

// RequireAdmin 管理员权限中间件。
func (m *Middleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := userFromContext(r.Context())
		if !ok || user.Role != model.RoleAdmin {
			response.Error(w, http.StatusForbidden, 403, "需要管理员权限")
			return
		}
		next(w, r)
	}
}

// Logging 访问日志中间件。
func (m *Middleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		m.log.Info("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

// Recover panic 恢复中间件。
func (m *Middleware) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				m.log.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				response.Error(w, http.StatusInternalServerError, 500, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// userFromContext 从上下文取出当前用户。
func userFromContext(ctx context.Context) (*model.User, bool) {
	user, ok := ctx.Value(contextKeyUser).(*model.User)
	return user, ok
}
