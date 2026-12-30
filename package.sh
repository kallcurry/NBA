#!/bin/sh
set -eu
export CGO_LDFLAGS_ALLOW='-l:lib(gtk-3|gdk-3|webkit2gtk-4\.1|gobject-2\.0)\.so\.0'
mkdir -p dist
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
dest="$PWD/dist"
root="$work/linux"
mkdir -p "$root/DEBIAN" "$root/usr/bin" "$root/usr/share/applications" "$root/usr/share/icons/hicolor/512x512/apps" "$root/usr/share/doc/courtside"
go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$root/usr/bin/courtside" .
cp web/icon.png "$root/usr/share/icons/hicolor/512x512/apps/courtside.png"
cp -R licenses LICENSE README.md "$root/usr/share/doc/courtside/"
cat >"$root/DEBIAN/control" <<'CONTROL'
Package: courtside
Version: 2.0.0~beta2
Architecture: amd64
Maintainer: kallcurry <kallcurry@users.noreply.github.com>
Depends: libc6 (>= 2.34), libgtk-3-0, libwebkit2gtk-4.1-0 (>= 2.42), xdg-utils
Description: Courtside NBA desktop scoreboard
CONTROL
cat >"$root/usr/share/applications/courtside.desktop" <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=Courtside
Name[zh_CN]=场边 Courtside
Exec=/usr/bin/courtside
Icon=courtside
Categories=Sports;Utility;
Terminal=false
DESKTOP
dpkg-deb --root-owner-group --build "$root" "$dest/Courtside-linux-amd64.deb"
mkdir "$work/windows"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-H windowsgui -s -w" -o "$work/windows/Courtside.exe" .
cp -R licenses LICENSE README.md "$work/windows/"
(cd "$work/windows" && zip -qr "$work/windows.zip" .)
mv "$work/windows.zip" "$dest/Courtside-windows-amd64.zip"
(cd dist && sha256sum Courtside-linux-amd64.deb Courtside-windows-amd64.zip > SHA256SUMS)
