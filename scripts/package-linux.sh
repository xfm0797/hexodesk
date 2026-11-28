#!/usr/bin/env bash
# 把 Wails 产物打包为 AppImage 与 .deb。
set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p dist
BIN=""
for candidate in build/bin/HexoDesk/HexoDesk build/bin/HexoDesk build/bin/HexoDesk-linux-amd64/HexoDesk; do
  if [ -f "$candidate" ]; then BIN="$candidate"; break; fi
done
[ -n "$BIN" ] || { echo "未找到构建产物，请先执行 scripts/build.sh" >&2; exit 1; }
VERSION="1.0.0"
ICON="build/appicon.png"

# ---------- AppImage ----------
if command -v appimagetool >/dev/null 2>&1; then
  APPDIR="dist/HexoDesk.AppDir"
  rm -rf "$APPDIR"
  mkdir -p "$APPDIR/usr/bin" "$APPDIR/usr/share/icons/hicolor/512x512/apps"
  cp "$BIN" "$APPDIR/usr/bin/HexoDesk"
  chmod +x "$APPDIR/usr/bin/HexoDesk"
  cp "$ICON" "$APPDIR/usr/share/icons/hicolor/512x512/apps/hexodesk.png"
  cp "$ICON" "$APPDIR/hexodesk.png"
  cat > "$APPDIR/hexodesk.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=HexoDesk
Comment=Hexo 博客桌面管理器
Exec=HexoDesk
Icon=hexodesk
Categories=Development;IDE;
Terminal=false
EOF
  cp "$APPDIR/hexodesk.desktop" "$APPDIR/usr/share/applications/hexodesk.desktop" 2>/dev/null || true
  cat > "$APPDIR/AppRun" <<'EOF'
#!/bin/sh
SELF=$(readlink -f "$0")
HERE=${SELF%/*}
export LD_LIBRARY_PATH="$HERE/usr/lib:${LD_LIBRARY_PATH:-}"
exec "$HERE/usr/bin/HexoDesk" "$@"
EOF
  chmod +x "$APPDIR/AppRun"
  appimagetool "$APPDIR" "dist/HexoDesk-${VERSION}-x86_64.AppImage"
  rm -rf "$APPDIR"
  echo "==> 已生成 AppImage"
else
  echo "提示：未安装 appimagetool，跳过 AppImage。可从 https://github.com/AppImage/AppImageKit/releases 下载。"
fi

# ---------- .deb ----------
if command -v dpkg-deb >/dev/null 2>&1; then
  DEBROOT="dist/deb-root"
  rm -rf "$DEBROOT"
  mkdir -p "$DEBROOT/DEBIAN" "$DEBROOT/usr/bin" \
    "$DEBROOT/usr/share/applications" "$DEBROOT/usr/share/icons/hicolor/512x512/apps"
  cp "$BIN" "$DEBROOT/usr/bin/HexoDesk"
  chmod +x "$DEBROOT/usr/bin/HexoDesk"
  cp "$ICON" "$DEBROOT/usr/share/icons/hicolor/512x512/apps/hexodesk.png"
  cat > "$DEBROOT/usr/share/applications/hexodesk.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=HexoDesk
Comment=Hexo 博客桌面管理器
Exec=/usr/bin/HexoDesk
Icon=hexodesk
Categories=Development;IDE;
Terminal=false
EOF
  cat > "$DEBROOT/DEBIAN/control" <<EOF
Package: hexodesk
Version: ${VERSION}
Section: devel
Priority: optional
Architecture: amd64
Depends: libwebkit2gtk-4.1-0, libgtk-3-0
Maintainer: HexoDesk Team <hexodesk@example.com>
Description: Hexo 博客桌面管理器
 纯图形界面管理 Hexo 博客：站点、文章、配置、主题、构建、预览与部署。
EOF
  dpkg-deb --build "$DEBROOT" "dist/hexodesk_${VERSION}_amd64.deb"
  rm -rf "$DEBROOT"
  echo "==> 已生成 .deb"
else
  echo "提示：未找到 dpkg-deb，跳过 .deb 打包。"
fi
