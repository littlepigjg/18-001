# 评测专用 Dockerfile（企业在线考试系统）
# 说明：保留完整 Go 工具链，可在容器内继续 go build / go run。
FROM golang:1.22

WORKDIR /app

# 拷贝全部源代码
COPY . .

# 预下载依赖并编译验证（纯标准库，无第三方依赖）
RUN go mod download && go build ./...

EXPOSE 8080

# 启动服务（容器内重新编译运行）
CMD ["go", "run", "./cmd/server"]
