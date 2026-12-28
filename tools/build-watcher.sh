#!/bin/sh
# Build the watcher for the phone. Needs Go 1.25 or newer.
# The result and the list of trusted certificate makers go into out/, where
# make-image.sh picks them up.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
[ -x build/go/bin/go ] && { export GOROOT="$root/build/go" GOCACHE="$root/build/gocache"; PATH="$GOROOT/bin:$PATH"; }
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off GOMAXPROCS="${CPUS:-3}"
mkdir -p out; cd watcher
go vet ./... && go test -count=1 ./...
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o ../out/watcher .
for f in "${CERTS:-}" /etc/ssl/cert.pem /etc/ssl/certs/ca-certificates.crt; do
    [ -n "$f" ] && [ -s "$f" ] && { cp "$f" ../out/cert.pem; break; }
done
ls -l ../out/watcher ../out/cert.pem
