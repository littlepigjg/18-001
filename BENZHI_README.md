# 企业在线考试系统（Go 后端）

一个使用纯 Go 标准库实现的在线考试系统后端，覆盖**题库管理、在线组卷、考试作答、自动判分、成绩统计**五大业务场景。数据持久化统一使用本地 JSON 文件（`data/*.json`），不依赖任何数据库与第三方库。

## 技术栈与特性

- 纯 Go 标准库（`net/http`、`encoding/json`、`sync` 等），无第三方依赖
- 端口 `8080`，基于 Go 1.22 `http.ServeMux` 的路由（支持方法路由与路径参数）
- 优雅关闭（监听 `SIGINT` / `SIGTERM`）
- 健康检查端点 `/health`、`/ready`
- 结构化 JSON 日志（`pkg/logger`）
- 统一响应格式（`pkg/response`）
- 参数校验、错误处理、认证与权限中间件
- 内置前端页面（`web/index.html`）

## 目录结构

```
.
├── cmd/server/               # 入口
│   ├── main.go               # 服务启动、优雅关闭
│   └── seed.go               # 首次启动示例数据
├── internal/
│   ├── config/               # 配置加载
│   ├── model/                # 数据模型
│   ├── store/                # 存储层（JSON 持久化）
│   ├── service/              # 业务逻辑
│   └── handler/              # HTTP 处理器、路由、中间件
├── pkg/
│   ├── logger/               # 结构化日志
│   └── response/             # 统一响应
├── web/                      # 前端页面（不计入 Go 代码统计）
├── data/                     # 运行时生成的本地 JSON 数据
├── go.mod
├── BUG_CATALOG.md            # 缺陷候选清单
├── benzhi.Dockerfile         # 评测 Dockerfile
├── build_benzhi_docker.sh    # 构建脚本
└── BENZHI_README.md
```

## 快速开始

### 本地运行

```bash
# 要求：Go 1.22+
go run ./cmd/server
```

启动后默认监听 `http://localhost:8080`，首次启动会写入示例数据（管理员账号 `admin / admin123` 及 6 道示例题目）。前端页面访问 `http://localhost:8080/`。

可通过环境变量覆盖配置：

```bash
PORT=8080 DATA_DIR=./data AUTH_SECRET=my-secret go run ./cmd/server
```

### Docker 构建与运行

```bash
# 方式一：使用构建脚本（默认镜像名 exam-system，标签 latest，平台 linux/amd64）
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh

# 方式二：手动构建
docker build -f benzhi.Dockerfile -t exam-system:latest .

# 运行
docker run -p 8080:8080 exam-system:latest
```

## API 文档

统一响应格式：

```json
{ "code": 0, "message": "success", "data": {} }
```

- `code = 0` 表示成功，非 0 表示业务错误码。
- 除认证与健康检查外，均需在请求头携带 `Authorization: Bearer <token>`。

### 健康检查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 存活检查 |
| GET | `/ready` | 就绪检查 |

### 认证

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/register` | 注册（body：`username`、`password`、`name`、`role`） |
| POST | `/api/v1/login` | 登录（body：`username`、`password`），返回 `token` 与用户信息 |

登录示例：

```bash
curl -s -X POST http://localhost:8080/api/v1/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}'
```

### 题库管理

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/questions` | 登录 | 题目列表（可选 `category`、`keyword` 查询参数） |
| GET | `/api/v1/questions/{id}` | 登录 | 题目详情 |
| POST | `/api/v1/questions` | 管理员 | 创建题目 |
| PUT | `/api/v1/questions/{id}` | 管理员 | 更新题目 |
| DELETE | `/api/v1/questions/{id}` | 管理员 | 删除题目 |

创建题目示例：

```bash
curl -s -X POST http://localhost:8080/api/v1/questions \
  -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"type":"single","content":"1+1=?","options":["1","2","3"],"answer":["2"],"score":5,"difficulty":1,"category":"数学"}'
```

### 试卷管理（组卷）

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/papers` | 登录 | 试卷列表 |
| GET | `/api/v1/papers/{id}` | 登录 | 试卷详情 |
| POST | `/api/v1/papers` | 管理员 | 手工组卷（body：`title`、`question_ids`、`duration`） |
| POST | `/api/v1/papers/auto` | 管理员 | 自动组卷（body：`title`、`category`、`difficulty`、`count`、`duration`） |
| POST | `/api/v1/papers/{id}/publish` | 管理员 | 发布试卷 |
| DELETE | `/api/v1/papers/{id}` | 管理员 | 删除试卷 |

### 考试作答与判分

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| POST | `/api/v1/exams/start` | 登录 | 开始考试（body：`paper_id`） |
| POST | `/api/v1/exams/{id}/submit` | 登录 | 提交并自动判分（body：`answers`） |
| GET | `/api/v1/exams/{id}` | 登录 | 考试详情 |
| GET | `/api/v1/exams` | 登录 | 我的考试记录 |

### 成绩统计与导出

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| GET | `/api/v1/statistics` | 管理员 | 成绩统计 |
| GET | `/api/v1/export?file=xxx.json` | 管理员 | 导出数据文件 |

## 测试命令示例

```bash
# 编译验证
go build ./...

# 静态检查
go vet ./...

# 运行单元测试（如需添加 _test.go 文件后）
go test ./...
```

## 默认账号

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin | admin123 | 管理员 |
