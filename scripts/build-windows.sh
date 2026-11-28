#!/usr/bin/env bash
# 交叉编译 Windows x64 可执行文件（需要在 Linux 上安装 MinGW-w64）。
set -euo pipefail
cd "$(dirname "$0")/.."

if ! command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1; then
  echo "错误：缺少 MinGW-w64。请先安装：sudo apt install mingw-w64" >&2
  exit 1
fi

if command -v wails >/dev/null 2>&1; then WAILS=wails; else WAILS="$(go env GOPATH)/bin/wails"; fi

echo "==> 交叉构建 Windows/amd64 ..."
CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ \
  "$WAILS" build -clean -platform windows/amd64

mkdir -p dist
for candidate in build/bin/HexoDesk-windows-amd64/HexoDesk.exe build/bin/HexoDesk.exe; do
  if [ -f "$candidate" ]; then
    cp -f "$candidate" dist/HexoDesk.exe
    echo "==> 已输出到 dist/HexoDesk.exe"
    exit 0
  fi
done
echo "警告：未找到 Windows 可执行文件，请检查 build/bin/ 目录" >&2
