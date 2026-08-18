package handler

import "net/http"

// Router 构建 HTTP 路由并挂载中间件。
type Router struct {
	mid    *Middleware
	auth   *AuthHandler
	quest  *QuestionHandler
	paper  *PaperHandler
	exam   *ExamHandler
	stat   *StatisticHandler
	export *ExportHandler
	health *HealthHandler
	webDir string
}

// NewRouter 创建路由。
func NewRouter(
	mid *Middleware,
	auth *AuthHandler,
	quest *QuestionHandler,
	paper *PaperHandler,
	exam *ExamHandler,
	stat *StatisticHandler,
	export *ExportHandler,
	health *HealthHandler,
) *Router {
	return &Router{
		mid:    mid,
		auth:   auth,
		quest:  quest,
		paper:  paper,
		exam:   exam,
		stat:   stat,
		export: export,
		health: health,
		webDir: "./web",
	}
}

// Handler 返回装配好中间件的 HTTP Handler。
func (rt *Router) Handler() http.Handler {
	mux := http.NewServeMux()

	// 健康检查（公开）
	mux.HandleFunc("GET /health", rt.health.Health)
	mux.HandleFunc("GET /ready", rt.health.Ready)

	// 认证（公开）
	mux.HandleFunc("POST /api/v1/register", rt.auth.Register)
	mux.HandleFunc("POST /api/v1/login", rt.auth.Login)

	// 题库：查询需登录，写操作需管理员
	mux.HandleFunc("GET /api/v1/questions", rt.mid.Authenticate(rt.quest.List))
	mux.HandleFunc("GET /api/v1/questions/{id}", rt.mid.Authenticate(rt.quest.Get))
	mux.HandleFunc("POST /api/v1/questions", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.quest.Create)))
	mux.HandleFunc("PUT /api/v1/questions/{id}", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.quest.Update)))
	mux.HandleFunc("DELETE /api/v1/questions/{id}", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.quest.Delete)))

	// 试卷
	mux.HandleFunc("GET /api/v1/papers", rt.mid.Authenticate(rt.paper.List))
	mux.HandleFunc("GET /api/v1/papers/{id}", rt.mid.Authenticate(rt.paper.Get))
	mux.HandleFunc("POST /api/v1/papers", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.paper.Create)))
	mux.HandleFunc("POST /api/v1/papers/auto", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.paper.AutoGenerate)))
	mux.HandleFunc("POST /api/v1/papers/{id}/publish", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.paper.Publish)))
	mux.HandleFunc("DELETE /api/v1/papers/{id}", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.paper.Delete)))

	// 考试作答
	mux.HandleFunc("POST /api/v1/exams/start", rt.mid.Authenticate(rt.exam.Start))
	mux.HandleFunc("POST /api/v1/exams/{id}/submit", rt.mid.Authenticate(rt.exam.Submit))
	mux.HandleFunc("GET /api/v1/exams/{id}", rt.mid.Authenticate(rt.exam.Get))
	mux.HandleFunc("GET /api/v1/exams", rt.mid.Authenticate(rt.exam.ListMine))

	// 成绩统计（管理员）
	mux.HandleFunc("GET /api/v1/statistics", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.stat.Get)))

	// 数据导出（管理员）
	mux.HandleFunc("GET /api/v1/export", rt.mid.Authenticate(rt.mid.RequireAdmin(rt.export.Export)))

	// 静态前端页面
	mux.Handle("/", http.FileServer(http.Dir(rt.webDir)))

	return rt.mid.Recover(rt.mid.Logging(mux))
}
