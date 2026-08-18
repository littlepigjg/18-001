# BUG_CATALOG — 企业在线考试系统缺陷候选清单

> 本项目采用「0-1 自研生成完整项目 → 给出可注入缺陷位置」模式。
> 以下清单列出 **10 个后端（Go）缺陷候选**，均未实际植入代码中，供后续按 `bug_id` 进行缺陷注入。
>
> - 项目规模：标准规模（Go 代码 2393 行、35 个 `.go` 文件），对应提交 **10 个缺陷**。
> - 所有缺陷均为运行时缺陷：注入后项目仍能 `go build ./...` 编译通过，且能稳定复现。
> - 单文件缺陷占比：单个文件最多 2 个缺陷（20%），满足 ≤ 30% 要求。

## 缺陷总览

| 字段 | 内容 |
|------|------|
| bug_id | exam-concur-001 |
| bug_category | concurrency |
| 缺陷描述 | 提交判分写入考试 map 时未加写锁，并发写入触发 map 并发写崩溃 |
| 植入位置 | internal/store/exam_store.go.(*ExamStore).Save |
| 预期表现 | 高并发提交考试时 panic "concurrent map writes" |
| 触发方式 | 并发调用 `POST /api/v1/exams/{id}/submit` 提交多份考试，map 并发写入崩溃 |
| 缺陷难度 | 4 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-slice-001 |
| bug_category | slice |
| 缺陷描述 | 自动组卷抽取数量未校验上限，超过候选池大小导致切片越界 |
| 植入位置 | internal/service/paper_service.go.(*PaperService).AutoGenerate |
| 预期表现 | 抽题数量大于候选池时 panic "slice bounds out of range" |
| 触发方式 | 调用 `POST /api/v1/papers/auto`，count 设为大于候选池题数的值 |
| 缺陷难度 | 2 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-slice-002 |
| bug_category | slice |
| 缺陷描述 | 判分比较答案前未校验作答与标准答案长度，直接按下标访问越界 |
| 植入位置 | internal/service/grade_service.go.compareAnswer |
| 预期表现 | 提交与正确答案数量不同的作答时 panic "index out of range" |
| 触发方式 | 提交考试时某道题作答项数量多于/少于标准答案数量 |
| 缺陷难度 | 3 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-nilptr-001 |
| bug_category | nil-pointer |
| 缺陷描述 | 提交考试时忽略 Get 返回的 ok，考试不存在仍访问其字段 |
| 植入位置 | internal/service/exam_service.go.(*ExamService).SubmitExam |
| 预期表现 | 提交不存在的考试 ID 时 panic "nil pointer dereference" |
| 触发方式 | 对不存在的 exam_id 调用 `POST /api/v1/exams/{id}/submit` |
| 缺陷难度 | 2 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-nilptr-002 |
| bug_category | nil-pointer |
| 缺陷描述 | 更新题目时忽略 Get 返回的 ok，题目不存在仍访问其字段 |
| 植入位置 | internal/service/question_service.go.(*QuestionService).UpdateQuestion |
| 预期表现 | 更新不存在的题目 ID 时 panic "nil pointer dereference" |
| 触发方式 | 对不存在的题目 ID 调用 `PUT /api/v1/questions/{id}` |
| 缺陷难度 | 2 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-logic-001 |
| bug_category | logic |
| 缺陷描述 | 成绩统计平均分计算未校验考试数量，无数据时除以 0 产生 NaN |
| 植入位置 | internal/service/statistic_service.go.(*StatisticService).GetStatistics |
| 预期表现 | 无已判分考试时统计接口 JSON 序列化失败，返回 500 |
| 触发方式 | 清空已判分考试后调用 `GET /api/v1/statistics` |
| 缺陷难度 | 3 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-logic-002 |
| bug_category | logic |
| 缺陷描述 | 判分累加总分用赋值代替累加，最终得分只等于最后一道正确题分值 |
| 植入位置 | internal/service/grade_service.go.(*GradeService).Grade |
| 预期表现 | 多道题全对时得分远低于满分，仅等于最后一题分值 |
| 触发方式 | 提交一份多题且多题正确的考试，观察得分统计错误 |
| 缺陷难度 | 3 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-leak-001 |
| bug_category | resource-leak |
| 缺陷描述 | JSON 持久化写入文件后未关闭文件句柄，长时间运行耗尽文件描述符 |
| 植入位置 | internal/store/jsonfile.go.(*jsonFileStore).save |
| 预期表现 | 频繁写操作后进程报 "too many open files"，无法继续持久化 |
| 触发方式 | 持续大量创建题目/提交考试触发写文件，观察文件描述符持续增长 |
| 缺陷难度 | 4 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-auth-001 |
| bug_category | auth-bypass |
| 缺陷描述 | 管理员中间件只校验用户存在而未校验角色，普通考生越权访问管理接口 |
| 植入位置 | internal/handler/middleware.go.(*Middleware).RequireAdmin |
| 预期表现 | 普通学生可访问题目/试卷管理及统计等管理员接口 |
| 触发方式 | 以 student 角色登录后直接调用 `GET /api/v1/statistics` 等管理接口 |
| 缺陷难度 | 3 |

| 字段 | 内容 |
|------|------|
| bug_id | exam-inject-001 |
| bug_category | injection |
| 缺陷描述 | 导出接口文件名未做路径穿越校验，可读取服务器任意文件 |
| 植入位置 | internal/service/export_service.go.(*ExportService).ExportReport |
| 预期表现 | 通过 `../` 构造文件名读取 data 目录之外的任意文件内容 |
| 触发方式 | 调用 `GET /api/v1/export?file=../../etc/passwd`（或任意敏感文件路径） |
| 缺陷难度 | 3 |

## 缺陷分布统计

| 缺陷类别 | 数量 | 涉及文件 |
|----------|------|----------|
| concurrency | 1 | internal/store/exam_store.go |
| slice | 2 | internal/service/paper_service.go、internal/service/grade_service.go |
| nil-pointer | 2 | internal/service/exam_service.go、internal/service/question_service.go |
| logic | 2 | internal/service/statistic_service.go、internal/service/grade_service.go |
| resource-leak | 1 | internal/store/jsonfile.go |
| auth-bypass | 1 | internal/handler/middleware.go |
| injection | 1 | internal/service/export_service.go |

> 单文件最多缺陷数：`internal/service/grade_service.go` 含 2 个（20%），满足单文件缺陷占比 ≤ 30% 的硬性要求。
