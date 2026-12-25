#!/bin/sh
# Builds release/ for Linux (needs gcc, X11, GL and ALSA headers) and Windows (cross-compiled, needs nothing extra).
set -e
cd "$(dirname "$0")"
python3 tools/gen.py && gofmt -w data_gen.go
mkdir -p release
rm -f release/tappojoulu-linux-x64.tar.gz release/tappojoulu-windows-x64.zip
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$T/tappojoulu" . &
L=$!
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o "$T/tappojoulu.exe" .
wait $L
cp assets/fonts/LICENSE "$T/FONT-LICENSE.txt"
tar -C "$T" -czf release/tappojoulu-linux-x64.tar.gz tappojoulu FONT-LICENSE.txt
python3 - "$T" release/tappojoulu-windows-x64.zip <<'EOF'
import sys, zipfile
with zipfile.ZipFile(sys.argv[2], 'w', zipfile.ZIP_DEFLATED) as z:
    for n in ('tappojoulu.exe', 'FONT-LICENSE.txt'):
        z.write(sys.argv[1] + '/' + n, n)
EOF
ls -l release
