#!/usr/bin/env bash
# 在 macOS 上构建通用二进制（Intel + Apple Silicon）并生成 .app / .dmg。
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ "$(uname -s)" != "Darwin" ]]; then
  echo "错误：macOS 应用必须在 macOS 机器上构建（Apple 交叉编译限制）。" >&2
  exit 1
fi
if command -v wails >/dev/null 2>&1; then WAILS=wails; else WAILS="$(go env GOPATH)/bin/wails"; fi

echo "==> 构建 macOS/universal ..."
"$WAILS" build -clean -platform darwin/universal
mkdir -p dist
cp -R build/bin/HexoDesk.app dist/ 2>/dev/null || true
bash scripts/package-macos.sh
