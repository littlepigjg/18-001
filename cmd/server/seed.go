package main

import (
	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/internal/store"
	"time"
)

// seedData 在首次启动（数据目录为空）时写入示例数据，便于演示与验收。
func seedData(st *store.Store, authSvc *service.AuthService) error {
	// 已存在 admin 用户则视为已初始化，跳过
	if _, ok := st.User.GetByUsername("admin"); ok {
		return nil
	}

	// 创建管理员账号
	if _, err := authSvc.Register(&model.RegisterRequest{
		Username: "admin",
		Password: "admin123",
		Role:     model.RoleAdmin,
		Name:     "管理员",
	}); err != nil {
		return err
	}

	now := time.Now().Unix()
	samples := []*model.Question{
		{
			ID: "q-sample-1", Type: model.QuestionSingle,
			Content: "以下哪个 Go 标准库类型用于实现互斥锁？",
			Options: []string{"sync.Mutex", "sync.Once", "sync.WaitGroup", "context.Context"},
			Answer:  []string{"sync.Mutex"},
			Score:   10, Difficulty: 1, Category: "Go语言", Tags: []string{"并发"},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "q-sample-2", Type: model.QuestionSingle,
			Content: "HTTP 状态码 404 表示什么含义？",
			Options: []string{"未找到资源", "服务器内部错误", "请求成功", "未授权"},
			Answer:  []string{"未找到资源"},
			Score:   10, Difficulty: 1, Category: "网络", Tags: []string{"HTTP"},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "q-sample-3", Type: model.QuestionMultiple,
			Content: "以下哪些属于 Go 标准库中的包？",
			Options: []string{"net/http", "encoding/json", "gin", "fmt"},
			Answer:  []string{"net/http", "encoding/json", "fmt"},
			Score:   20, Difficulty: 2, Category: "Go语言", Tags: []string{"标准库"},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "q-sample-4", Type: model.QuestionJudge,
			Content: "Go 语言支持使用 defer 语句延迟执行函数调用。",
			Options: []string{"正确", "错误"},
			Answer:  []string{"正确"},
			Score:   10, Difficulty: 1, Category: "Go语言", Tags: []string{"语法"},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "q-sample-5", Type: model.QuestionSingle,
			Content: "解析 JSON 数据应使用标准库中的哪个包？",
			Options: []string{"encoding/json", "encoding/xml", "encoding/csv", "net/url"},
			Answer:  []string{"encoding/json"},
			Score:   10, Difficulty: 2, Category: "Go语言", Tags: []string{"JSON"},
			CreatedAt: now, UpdatedAt: now,
		},
		{
			ID: "q-sample-6", Type: model.QuestionJudge,
			Content: "Go 语言中 map 的遍历顺序是确定的。",
			Options: []string{"正确", "错误"},
			Answer:  []string{"错误"},
			Score:   10, Difficulty: 3, Category: "Go语言", Tags: []string{"map"},
			CreatedAt: now, UpdatedAt: now,
		},
	}

	for _, q := range samples {
		if err := st.Question.Create(q); err != nil {
			return err
		}
	}
	return nil
}
