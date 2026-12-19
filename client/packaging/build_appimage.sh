#!/bin/sh
# Build reStella-View-x86_64.AppImage from a static (no-cgo) Go binary. Usage: build_appimage.sh <version> <outdir>
set -eu
VERSION="${1:-dev}"; OUT="${2:-dist}"
cd "$(dirname "$0")/.."
mkdir -p "$OUT" build/AppDir/usr/bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o build/AppDir/usr/bin/restella-client .
cp packaging/restella-view.desktop packaging/restella-view.png build/AppDir/
cp packaging/restella-view.png build/AppDir/.DirIcon
cat > build/AppDir/AppRun <<'RUN'
#!/bin/sh
HERE="$(dirname "$(readlink -f "$0")")"
exec "$HERE/usr/bin/restella-client" "$@"
RUN
chmod +x build/AppDir/AppRun
if [ ! -x build/appimagetool ]; then
  curl -fsSL -o build/appimagetool "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
  chmod +x build/appimagetool
fi
ARCH=x86_64 APPIMAGE_EXTRACT_AND_RUN=1 build/appimagetool --no-appstream build/AppDir "$OUT/restella-view-linux-x86_64.AppImage"
ls -la "$OUT/restella-view-linux-x86_64.AppImage"
