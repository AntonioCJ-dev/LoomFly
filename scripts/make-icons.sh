#!/usr/bin/env sh
# Regenerates the Windows icon sizes in winres/ from web/icon.svg (needs rsvg-convert).
set -e
cd "$(dirname "$0")/.."
for s in 16 24 32 48 64 128 256; do rsvg-convert -w $s -h $s web/icon.svg -o winres/icon$s.png; done
echo "icons updated"
