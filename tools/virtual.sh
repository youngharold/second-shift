#!/bin/bash
# The phone's kernel in a virtual machine of a Mac, to try the phone's side of the plug without
# the phone: its script, its drive, and what the start screen sees of a computer that reads it.
#   MORE=configs/virtual.config tools/build.sh virtual      once, and after a change of the kernel
#   tools/virtual.sh START.TEST PLUG.IMG [WORD...]
# With the word port it only looks at whether the phone notices that a computer is switched off.
# With whole@old, whole@new or whole@secure a whole simulated computer is on the cable, from its BIOS
# to BytesOS on its disk. whole@old@alone: the phone is only a drive for it, whole@old@usb3: its socket
# is the newer kind. The simulator comes from the builder of BytesOS, pictures of its screen go to $SHOTS
# START.TEST is the test program of the start screen for linux/arm64, PLUG.IMG the drive of BytesOS
set -eu
cd "$(dirname "$0")/.."
test=${1:?}; plug=${2:?}; shift 2
w=$(mktemp -d "${TMPDIR:-/tmp}/virtual.XXXXXX"); trap 'rm -rf "${w:?}"' EXIT
swiftc -O -o "$w/virtual" tools/virtual.swift
printf '<plist version="1.0"><dict><key>com.apple.security.virtualization</key><true/></dict></plist>' >"$w/may.plist"
codesign -s - --entitlements "$w/may.plist" "$w/virtual" 2>/dev/null
mkdir -p "$w/in"; cp "$test" "$w/in/start.test"; cp "$plug" "$w/in/plug.img"
docker run --rm -i --network none -v "$PWD:/work:ro" -v "$w:/w" -v second-shift-out:/out:ro second-shift-builder:1 sh -s <<'SH'
set -e
cp /out/virtual/arch/arm64/boot/Image /w/Image
r=$(mktemp -d); mkdir -p $r/bin $r/proc $r/sys $r/dev $r/tmp $r/data
cp "$(command -v busybox)" $r/bin/busybox; for n in $($r/bin/busybox --list); do [ -e $r/bin/$n ] || ln -s busybox $r/bin/$n; done
cp /work/initramfs/plug /work/initramfs/keys /w/in/start.test $r/bin/; cp /work/tools/virtual-init $r/init; chmod 755 $r/init $r/bin/*
(cd $r && find . | cpio -o -H newc 2>/dev/null) >/w/initramfs
SH
# The storage, made by the tool that comes with fastboot, as on a real phone
mkdir -p "$w/data/plug"; mv "$w/in/plug.img" "$w/data/plug/"; (cd "$w/data/plug" && shasum -a 256 plug.img >plug.sha256)
mk() { "${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/mke2fs" -q -t ext4 -d "$1" "$2" "$3"; }
mk "$w/data" "$w/disk" 3G; disks=$w/disk
case "${1:-}" in whole@*)
    mkdir "$w/pc"; docker run --rm -i --pull never --network none -v "$w/pc:/to" "${PLUG_BUILDER:-bytesos-plug:1}" sh -s <<'SH'
set -e
cd /; l=$(echo /usr/lib/*/qemu/hw-usb-host.so); b="/usr/bin/qemu-system-x86_64 /usr/bin/python3 $l"
{ echo $b /usr/lib/python3.*/ /usr/share/qemu /usr/share/seabios /usr/share/OVMF /usr/lib/*/libgcc_s.so.1 | tr ' ' '\n'; readlink -f /usr/bin/python3
  ldd $b | grep -o '/[^ :]*' | sed 's,^/lib/,/usr/lib/,'; } | sort -u >/tmp/list
xargs -r readlink -f </tmp/list >>/tmp/list; sort -u /tmp/list | grep -v "^/lib" | tar c --exclude=__pycache__ --exclude=test --hard-dereference -T - 2>/dev/null | tar x -C /to
SH
    cp tools/virtual-pc.py "$w/pc/"; mk "$w/pc" "$w/disk2" 9G; dd if=/dev/zero of="$w/shots" bs=1m count=0 seek=200 2>/dev/null
    disks=$disks,$w/disk2,$w/shots; export MEMORY_GB=${MEMORY_GB:-6} CORES=${CORES:-6}
    case $1 in *usb1*|*slow*) set -- "$@" dummy_hcd.is_high_speed=0 ;; esac # the cable itself is as slow
    set -- "$@" usb-storage.quirks=1d6b:0104:i ;;
esac
"$w/virtual" "$w/Image" "$w/initramfs" "$disks" "${SECONDS_MOST:-420}" "$@" | tr -du '\r' | tee "$w/log"
[ ! -s "$w/shots" ] || [ -z "${SHOTS:-}" ] || { mkdir -p "$SHOTS"; tar xf "$w/shots" -C "$SHOTS"; }
grep -q '^computer: PASS' "$w/log"
