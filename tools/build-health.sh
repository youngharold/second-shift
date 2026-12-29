#!/bin/bash
# Build health, the small program that says how a server is, for the usual kinds of servers.
# With Docker there, also an image for each, to be loaded on the server with "docker load".
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
[ -x build/go/bin/go ] && { export GOROOT="$root/build/go" GOCACHE="$root/build/gocache"; PATH="$GOROOT/bin:$PATH"; }
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${CPUS:-3}" CGO_ENABLED=0
mkdir -p out
cd health
go vet .
go test -count=1 .
for on in linux/amd64 linux/arm64 darwin/arm64; do
    GOOS=${on%/*} GOARCH=${on#*/} go build -trimpath -ldflags="-s -w" -o "../out/health-${on/\//-}" .
done
cd ..
if command -v docker >/dev/null; then
    for cpu in amd64 arm64; do
        d=$(mktemp -d)
        cp health/Dockerfile "$d/"
        cp "out/health-linux-$cpu" "$d/health"
        docker build -q --platform "linux/$cpu" -t "health:$cpu" "$d" >/dev/null
        docker save "health:$cpu" | gzip -9n >"out/health-$cpu.tar.gz"
        rm -r "$d"
    done
fi
ls -l out/health-*
