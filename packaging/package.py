#!/usr/bin/env python3
"""Packages the Linux and macOS builds of Loomfly.

    python3 packaging/package.py <dist-dir> <version>

Expects dist/Loomfly-linux-<arch> and dist/Loomfly-macos-<arch> binaries and writes
  dist/Loomfly-linux-<arch>.tar.gz   binary + .desktop file + icon + README
  dist/Loomfly-macos-<arch>.zip      Loomfly.app (double-click to open)
"""
import io, os, struct, sys, tarfile, zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
dist, version = sys.argv[1], sys.argv[2]

def icns(pngs):
    # .icns with PNG payloads: ic08 = 256, ic09 = 512, ic10 = 1024 (512@2x)
    body = b''
    for kind, size in (('ic08', 256), ('ic09', 512), ('ic10', 1024)):
        data = open(pngs[size], 'rb').read()
        body += kind.encode() + struct.pack('>I', len(data) + 8) + data
    return b'icns' + struct.pack('>I', len(body) + 8) + body

PLIST = """<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleName</key><string>Loomfly</string>
  <key>CFBundleDisplayName</key><string>Loomfly</string>
  <key>CFBundleIdentifier</key><string>io.github.loomfly</string>
  <key>CFBundleVersion</key><string>{v}</string>
  <key>CFBundleShortVersionString</key><string>{v}</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleExecutable</key><string>Loomfly</string>
  <key>CFBundleIconFile</key><string>Loomfly</string>
  <key>LSMinimumSystemVersion</key><string>11.0</string>
  <key>LSUIElement</key><true/>
  <key>NSHighResolutionCapable</key><true/>
</dict></plist>
"""

DESKTOP = """[Desktop Entry]
Type=Application
Name=Loomfly
Comment=Mod manager for Hollow Knight and Hollow Knight: Silksong
Exec={exe}
Icon={icon}
Terminal=false
Categories=Game;Utility;
StartupWMClass=Loomfly
"""

README_LINUX = """Loomfly {v} for Linux

Run ./Loomfly. It opens in its own window when Chrome, Chromium, Edge, Brave or Vivaldi is
installed, otherwise in your default browser; closing the window quits Loomfly.

Steam Deck: do this in Desktop Mode. Run Loomfly, press "Get it ready" and, if a note about Steam's
launch options appears, "Do it for me". Then you can use it from Game Mode with the controller.

To add it to your applications menu, run ./install.sh (copies it to ~/.local/bin and adds a menu entry).
"""

INSTALL_SH = """#!/bin/sh
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/applications" "$HOME/.local/share/icons/hicolor/256x256/apps"
cp Loomfly "$HOME/.local/bin/Loomfly"
cp loomfly.png "$HOME/.local/share/icons/hicolor/256x256/apps/loomfly.png"
sed "s|^Exec=.*|Exec=$HOME/.local/bin/Loomfly|;s|^Icon=.*|Icon=loomfly|" Loomfly.desktop > "$HOME/.local/share/applications/loomfly.desktop"
echo "Loomfly installed: find it in your applications menu."
"""

def add_tar(tf, name, data, mode):
    ti = tarfile.TarInfo(name)
    ti.size, ti.mode = len(data), mode
    tf.addfile(ti, io.BytesIO(data))

def add_zip(zf, name, data, mode):
    zi = zipfile.ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0))
    zi.create_system = 3  # Unix, so the permissions below are kept
    zi.external_attr = (0o100000 | mode) << 16
    zi.compress_type = zipfile.ZIP_DEFLATED
    zf.writestr(zi, data)

pngs = {s: os.path.join(HERE, f'icon{s}.png') for s in (256, 512, 1024)}
made = []
for arch in ('amd64', 'arm64'):
    b = os.path.join(dist, f'Loomfly-linux-{arch}')
    if os.path.exists(b):
        out = os.path.join(dist, f'Loomfly-linux-{arch}.tar.gz')
        with tarfile.open(out, 'w:gz') as tf:
            d = 'Loomfly/'
            add_tar(tf, d + 'Loomfly', open(b, 'rb').read(), 0o755)
            add_tar(tf, d + 'loomfly.png', open(pngs[256], 'rb').read(), 0o644)
            add_tar(tf, d + 'Loomfly.desktop', DESKTOP.format(exe='Loomfly', icon='loomfly').encode(), 0o644)
            add_tar(tf, d + 'install.sh', INSTALL_SH.encode(), 0o755)
            add_tar(tf, d + 'README.txt', README_LINUX.format(v=version).encode(), 0o644)
        made.append(out)
    b = os.path.join(dist, f'Loomfly-macos-{arch}')
    if os.path.exists(b):
        out = os.path.join(dist, f'Loomfly-macos-{arch}.zip')
        with zipfile.ZipFile(out, 'w') as zf:
            a = 'Loomfly.app/Contents/'
            add_zip(zf, a + 'Info.plist', PLIST.format(v=version).encode(), 0o644)
            add_zip(zf, a + 'MacOS/Loomfly', open(b, 'rb').read(), 0o755)
            add_zip(zf, a + 'Resources/Loomfly.icns', icns(pngs), 0o644)
        made.append(out)
print('\n'.join(made))
