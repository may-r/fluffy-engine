#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p dist

echo "Building fluffy-engine..."

# x86-64 Linux (servers, x86 routers)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
  go build -ldflags="-s -w" -o dist/fluffy-engine-amd64 ./cmd/fluffy-engine/

# MIPS soft-float (TP-Link, Netgear, Archer — OpenWrt)
# GOMIPS=softfloat is required for routers without FPU (MT7621, AR71xx)
GOOS=linux GOARCH=mips GOMIPS=softfloat CGO_ENABLED=0 \
  go build -ldflags="-s -w" -o dist/fluffy-engine-mips ./cmd/fluffy-engine/

# MIPS little-endian (some MediaTek SoCs)
GOOS=linux GOARCH=mipsle GOMIPS=softfloat CGO_ENABLED=0 \
  go build -ldflags="-s -w" -o dist/fluffy-engine-mipsle ./cmd/fluffy-engine/

# ARMv7 (Raspberry Pi 2/3, many ARM routers, DD-WRT ARM builds)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -ldflags="-s -w" -o dist/fluffy-engine-armv7 ./cmd/fluffy-engine/

# ARM64 (Raspberry Pi 4, newer routers)
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
  go build -ldflags="-s -w" -o dist/fluffy-engine-arm64 ./cmd/fluffy-engine/

echo ""
echo "Binaries:"
ls -lh dist/
