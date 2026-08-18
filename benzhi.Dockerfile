# syntax=docker/dockerfile:1
# 评测专用 Dockerfile（企业在线考试系统）
# 支持 amd64 / arm64 两种架构：
#   - 构建阶段固定在宿主机架构（BUILDPLATFORM）上运行，通过 Go 交叉编译产出目标架构的静态二进制，
#     无需在容器内借助 QEMU 运行目标架构。
#   - amd64 运行阶段保留完整 Go 工具链，容器内可继续 go build / go vet / go run。
#   - arm64 运行阶段使用 scratch 精简镜像，直接运行静态二进制。

# ---- 构建阶段：交叉编译静态二进制 ----
FROM --platform=$BUILDPLATFORM golang:1.22 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -o /out/server ./cmd/server

# ---- amd64 运行阶段：保留 Go 工具链 ----
FROM golang:1.22 AS runtime-toolchain
WORKDIR /app
COPY . .
COPY --from=build /out/server /app/server
EXPOSE 8080
CMD ["go", "run", "./cmd/server"]

# ---- arm64 运行阶段：精简静态镜像 ----
FROM scratch AS runtime-scratch
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
