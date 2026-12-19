#!/bin/sh
# Build a single-file, cross-platform launcher: dist/restella-launcher.pyz (needs Python >= 3.11 to run).
set -eu
rm -rf build/launcher && mkdir -p build/launcher dist
cp -r launcher/restella_launcher build/launcher/
find build/launcher -name __pycache__ -prune -exec rm -rf {} +
python3 -m zipapp build/launcher -m "restella_launcher.cli:main" -p "/usr/bin/env python3" -o dist/restella-launcher.pyz
echo "built dist/restella-launcher.pyz"
