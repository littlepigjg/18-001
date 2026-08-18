#!/usr/bin/env bash
#
# 用法：./build_benzhi_docker.sh [镜像名] [标签] [平台]
#   镜像名默认：exam-system
#   标签默认：latest
#   平台默认：linux/amd64
#
set -euo pipefail

IMAGE_NAME="${1:-exam-system}"
TAG="${2:-latest}"
PLATFORM="${3:-linux/amd64}"

# 检查 Docker 是否可用
if ! command -v docker >/dev/null 2>&1; then
  echo "错误：未检测到 Docker，请先安装并启动 Docker。" >&2
  exit 1
fi

echo "构建镜像：${IMAGE_NAME}:${TAG}（平台：${PLATFORM}）"
docker build -f benzhi.Dockerfile --platform "${PLATFORM}" -t "${IMAGE_NAME}:${TAG}" .

echo ""
echo "构建成功。运行示例："
echo "  docker run -p 8080:8080 ${IMAGE_NAME}:${TAG}"
echo "  访问健康检查：http://localhost:8080/health"
