#!/bin/sh
# roads-test.sh BYTESOS   Can this kernel learn the way to lamps with Thread, and nothing else? About 10 s.
# It starts the phone's kernel in a small virtual machine, with one test of BytesOS as its first program:
# start/roads_linux_test.go. Run tools/build.sh first. Needs a Mac with Apple silicon, see try-vm.swift.
set -eu
cd "$(dirname "$0")/.."; from=$(cd "${1:?folder of BytesOS}" && pwd); t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
docker run --rm --pull never --network none -v second-shift-out:/out:ro second-shift-builder:1 cat /out/base/arch/arm64/boot/Image >"$t/Image" </dev/null
mkdir -p "$t/r/proc" "$t/r/dev/net" "$t/r/tmp"
(cd "$from/start" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go test -c -o "$t/r/init" .)
(cd "$t/r" && find . | cpio -o -H newc 2>/dev/null) >"$t/ramdisk"
"${VM:-out/try-vm}" "$t/Image" "$t/ramdisk" 9 "loglevel=4 panic=60 -- -test.v -test.timeout=20s -test.run=^TestRoads$" 2>&1 | tr -d '\r' | grep -v "^\[" >"$t/said" || true
cat "$t/said"; grep -q -- "^--- PASS: TestRoads" "$t/said"
