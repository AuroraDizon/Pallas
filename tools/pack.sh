#!/bin/bash
# Builds Pallas.exe for Windows and puts everything it needs in dist/Pallas.
set -e; cd "$(dirname "$0")/.."
rm -rf dist/Pallas; mkdir -p dist/Pallas
CGO_ENABLED=1 CC=${CC:-x86_64-w64-mingw32-gcc} GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -extldflags '-static-libgcc'" -o dist/Pallas/Pallas.exe .
L=$(go list -m -f '{{.Dir}}' github.com/k2-fsa/sherpa-onnx-go-windows)/lib/x86_64-pc-windows-gnu
cp "$L"/{onnxruntime,sherpa-onnx-c-api}.dll LICENSES.txt GPL-3.txt dist/Pallas/; chmod 644 dist/Pallas/*.dll
