#!/usr/bin/env bash
set -e

# Repo root
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

# Go app source folder
APP_DIR="$ROOT_DIR/golang-app"

# Output rootfs folder
OUT_DIR="$ROOT_DIR/rootfs-golang"

# Output binary name
BIN_NAME="app"

# Linux binary arch: default from this machine (Mac arm64 → arm64 Colima VM).
if [[ -z "${GOARCH:-}" ]]; then
  case "$(uname -m)" in
    arm64 | aarch64) GOARCH=arm64 ;;
    *) GOARCH=amd64 ;;
  esac
fi

echo "Step 1: Build static Linux Go binary (GOOS=linux GOARCH=$GOARCH)"
(
  cd "$APP_DIR"
  CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" \
    go build -trimpath -ldflags="-s -w" -o "$BIN_NAME" .
)

echo "Step 2: Create rootfs-golang and copy binary"
rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"
cp "$APP_DIR/$BIN_NAME" "$OUT_DIR/app"
chmod +x "$OUT_DIR/app"

echo "Done."
echo "Rootfs created at: $OUT_DIR"
echo "Command to run inside container rootfs:"
echo "/app"