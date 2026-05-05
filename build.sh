#!/usr/bin/env bash
# Build del Administrador de Podman para Linux.
# Genera build/bin/podman-launcher junto con la carpeta templates/.
#
# Requisitos:
#   - Go 1.22+:   https://go.dev/dl/
#   - Wails v2:   go install github.com/wailsapp/wails/v2/cmd/wails@latest
#   - WebKit2GTK: sudo apt install libwebkit2gtk-4.0-dev   (Ubuntu/Debian)
set -euo pipefail

cd "$(dirname "$0")"

if ! command -v wails >/dev/null 2>&1; then
  echo "[error] No encuentro la herramienta 'wails' en el PATH." >&2
  echo "Instalala con: go install github.com/wailsapp/wails/v2/cmd/wails@latest" >&2
  exit 1
fi

echo "=== wails build -platform linux/amd64 ==="
wails build -platform linux/amd64 -clean -trimpath

echo "=== Copiando carpeta templates/ junto al ejecutable ==="
mkdir -p build/bin/templates
cp -R templates/. build/bin/templates/

echo
echo "Build OK -> build/bin/podman-launcher"
echo "Recuerda colocar los .zip de plantillas en build/bin/templates/ junto al binario."
