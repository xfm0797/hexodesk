#!/usr/bin/env bash
# 一条命令完成当前平台构建 + 可用格式打包。
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist

echo "========== 1/3 构建主程序 =========="
bash scripts/build.sh

echo "========== 2/3 平台打包 =========="
case "$(uname -s)" in
  Linux)
    bash scripts/package-linux.sh
    echo "========== 3/3 可选：Windows 交叉构建 =========="
    if command -v x86_64-w64-mingw32-gcc >/dev/null 2>&1; then
      bash scripts/build-windows.sh
    else
      echo "跳过 Windows 交叉构建（安装 mingw-w64 后可执行 scripts/build-windows.sh）"
    fi
    ;;
  Darwin)
    bash scripts/package-macos.sh
    echo "========== 3/3 macOS 完成 =========="
    ;;
  *)
    echo "当前系统请手动运行对应脚本；Windows 用户可运行 installer/windows/build-installer.bat"
    ;;
esac

echo "========== 全部完成 =========="
ls -lh dist || true
