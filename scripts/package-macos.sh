#!/usr/bin/env bash
# 把 .app 打包成 .dmg（需要 macOS 自带的 hdiutil）。
set -euo pipefail
cd "$(dirname "$0")/.."

APP="build/bin/HexoDesk.app"
[ -d "$APP" ] || APP="dist/HexoDesk.app"
[ -d "$APP" ] || { echo "未找到 HexoDesk.app，请先执行 build-macos.sh" >&2; exit 1; }

mkdir -p dist
rm -f dist/HexoDesk.dmg
echo "==> 生成 dmg ..."
hdiutil create -volname "HexoDesk" -srcfolder "$APP" -ov -format UDZO dist/HexoDesk.dmg
echo "==> 已生成 dist/HexoDesk.dmg"
