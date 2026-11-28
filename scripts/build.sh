#!/usr/bin/env bash
# 通用构建入口：自动定位或安装 Wails CLI，然后构建当前平台。
set -euo pipefail
cd "$(dirname "$0")/.."

if command -v wails >/dev/null 2>&1; then
  WAILS=wails
else
  WAILS="$(go env GOPATH)/bin/wails"
  if [ ! -x "$WAILS" ]; then
    echo "==> 未检测到 Wails CLI，正在安装 v2.10.2 ..."
    GOTOOLCHAIN=auto go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
  fi
fi

FLAGS=()
case "$(uname -s)" in
  Linux)
    # Ubuntu 24.04 只提供 webkit2gtk-4.1；老系统可去掉此 tag。
    FLAGS+=(-tags webkit2_41)
    ;;
esac

echo "==> 构建 HexoDesk（$(uname -s)）..."
"$WAILS" build -clean "${FLAGS[@]}" "$@"
echo "==> 构建完成，产物在 build/bin/"
