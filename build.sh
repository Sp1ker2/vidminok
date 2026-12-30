#!/bin/sh
# Rules to WebAssembly, then the site, then the server with the site inside: one file, ./vidminok.
set -eu
cd "$(dirname "$0")"
engine=web/src/engine
mkdir -p "$engine"
(cd server && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "../$engine/engine.wasm" ./cmd/engine && cp -f "$(go env GOROOT)/lib/wasm/wasm_exec.js" "../$engine/")
gzip -9nf "$engine/engine.wasm"
(cd web && { [ -d node_modules ] || npm ci --no-audit --no-fund; } && npm run build)
find server/cmd/server/site -mindepth 1 ! -name .keep -delete
cp -R web/dist/. server/cmd/server/site/
(cd server && go build -trimpath -o ../vidminok ./cmd/server)
echo "Готово: ./vidminok"
