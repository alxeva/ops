#!/usr/bin/env bash
# Linux 构建：编译 Linux 单二进制并打包可部署目录
# 用法：
#   ./build-linux.sh          # 默认 amd64
#   ./build-linux.sh arm64    # 交叉编译 ARM64（如国产化服务器/树莓派）
# 产物：
#   build/ops-linux-<arch>.tar.gz   含 server/ops、配置示例、迁移脚本与前端构建产物
#   解压后 cd server && ./ops 即可运行（前端按 ../web/dist 相对路径查找）
set -euo pipefail

ARCH="${1:-amd64}"
case "$ARCH" in
  amd64|arm64) ;;
  *) echo "不支持的架构: $ARCH（可选 amd64 | arm64）" >&2; exit 1 ;;
esac

root="$(cd "$(dirname "$0")" && pwd)"
out="$root/build/ops-linux-$ARCH"
rm -rf "$out"
mkdir -p "$out/server/configs" "$out/server/migrations" "$out/web"

# 1. 前端构建（SKIP_WEB=1 可跳过，复用已有 web/dist）
if [ "${SKIP_WEB:-0}" != "1" ]; then
  echo "==> 构建前端..."
  npm --prefix "$root/web" ci --no-audit --no-fund
  npm --prefix "$root/web" run build
fi
cp -r "$root/web/dist" "$out/web/dist"

# 2. 交叉编译 Linux 后端（CGO 关闭得到静态二进制；-C 指定模块目录）
echo "==> 编译后端 linux/$ARCH..."
CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" \
  go build -C "$root/server" -trimpath -ldflags="-s -w" -o "$out/server/ops" ./cmd/api

# 3. 复制配置与迁移脚本
cp "$root/server/configs/config.example.yaml" "$out/server/configs/config.example.yaml"
if [ -f "$root/server/configs/config.yaml" ]; then
  cp "$root/server/configs/config.yaml" "$out/server/configs/config.yaml"
fi
cp -r "$root/server/migrations/." "$out/server/migrations/"

# 4. 打包
echo "==> 打包..."
tar -czf "$out.tar.gz" -C "$(dirname "$out")" "$(basename "$out")"

echo ""
echo "构建完成:"
echo "  目录: $out"
echo "  压缩包: $out.tar.gz"
echo "部署: 上传解压后按 README「快速开始」填写 server/configs/config.yaml，"
echo "  然后 cd server && ./ops 启动（默认监听 :8080）"
