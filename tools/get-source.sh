#!/bin/sh
# Fetch Linux 7.4, check it, and apply the base patches and ours.
set -eu
cd "$(dirname "$0")/.."
v=7.4
sum=59e4a4492710120c2bbbb4308a230137d40e5c3addfda656ef443153f02c5db6
base=d0973238e356f5d19c1f16669c4994186f5c00d953bfef08e6a82fec6f30dbdc
mkdir -p build; cd build
touch .case; if [ -e .CASE ]; then rm -f .case; echo "This disk does not tell upper and lower case apart. Linux needs one that does." >&2; exit 1; fi; rm -f .case
[ -e "linux-$v" ] && { echo "build/linux-$v exists already"; exit 1; }
[ -f "linux-$v.tar.xz" ] || curl -fL -O "https://cdn.kernel.org/pub/linux/kernel/v7.x/linux-$v.tar.xz"
if command -v sha256sum >/dev/null; then have=$(sha256sum "linux-$v.tar.xz"); else have=$(shasum -a 256 "linux-$v.tar.xz"); fi
[ "${have%% *}" = "$sum" ] || { echo "linux-$v.tar.xz has the wrong checksum" >&2; exit 1; }
[ -d angler-mainline ] || git clone -q https://github.com/theshubhamp/angler-mainline.git
git -C angler-mainline checkout -q "$base"
tar xJf "linux-$v.tar.xz"
cd "linux-$v"
git init -q
git config user.name second-shift; git config user.email second-shift@localhost
git add -A -f . ; git commit -q -m "Linux $v"
git am -q ../angler-mainline/patches/*.patch
git am -q ../../patches/*.patch
echo "Ready: build/linux-$v"
