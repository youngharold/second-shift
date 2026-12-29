#!/bin/sh
# Pack a kernel and the test system into a boot image. Runs inside the builder.
# make-image.sh KERNEL_DIR OUT.img     KERNEL_DIR holds Image, angler.dtb, panel.ko
set -eu
k=$1; out=$2; here=$(cd "$(dirname "$0")/.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT

r=$w/root
mkdir -p "$r/bin" "$r/lib" "$r/proc" "$r/sys" "$r/dev" "$r/tmp"
cp "$(command -v busybox)" "$r/bin/busybox"
ln -s busybox "$r/bin/sh"
cp "$here/initramfs/init" "$r/init"
cp "$here/initramfs/report" "$here/initramfs/wake-core" "$here/initramfs/screen" "$here/initramfs/power" "$here/initramfs/speed-test" \
    "$here/initramfs/wifi-start" "$here/initramfs/wifi-hook" "$r/bin/"
mkdir -p "$r/etc"; ln -s /tmp/resolv.conf "$r/etc/resolv.conf"
cp "$here/initramfs/setup" "$here/initramfs/usb-shell" "$here/initramfs/status-screen" "$here/initramfs/go-to-work" \
    "$here/initramfs/battery-test" "$here/initramfs/draw" "$here/initramfs/sleep-test" "$here/initramfs/cache-test" "$here/initramfs/nap" "$here/initramfs/job-wifi" "$here/initramfs/job-watch" "$here/initramfs/job-start" "$here/initramfs/keep-log" \
    "$here/initramfs/storage" "$here/initramfs/at-home" "$here/initramfs/rest" "$here/initramfs/keys" "$here/initramfs/plug" "$here/initramfs/own-model" "$here/initramfs/sound" "$here/initramfs/listen" "$r/bin/"
# The watcher is optional: tools/build-watcher.sh makes it
if [ -s "$here/out/watcher" ]; then
    cp "$here/out/watcher" "$r/bin/"
    mkdir -p "$r/etc/ssl"; cp "$here/out/cert.pem" "$r/etc/ssl/cert.pem"
fi
# The start screen is optional, too: it comes from the BytesOS repository
[ -s "$here/out/start" ] && cp "$here/out/start" "$r/bin/"
# The phone as a helper for a computer that runs: bytesos, helper/phone/gadget/helper
[ ! -s "$here/out/helper" ] || cp "$here/out/helper" "$r/bin/"
gcc -Os -Wall -static -nostdlib -ffreestanding -fno-stack-protector -Wl,--build-id=none,-z,noseparate-code -s \
    -o "$r/bin/to-menu" "$here/initramfs/to-menu.c"
gcc -O2 -Wall -static -s -o "$r/bin/caretaker" "$here/initramfs/caretaker.c"
gcc -O2 -Wall -static -s -o "$r/bin/mhz" "$here/initramfs/mhz.c"
gcc -O2 -Wall -static -s -o "$r/bin/wifi" "$here/initramfs/wifi.c"
gcc -O2 -Wall -static -s -o "$r/bin/tilt" "$here/initramfs/tilt.c"
gcc -O2 -Wall -static -s -o "$r/bin/mic" "$here/initramfs/mic.c" -lm
cp "$k"/*.ko "$r/lib/"
chmod 755 "$r/init" "$r/bin/"*
(cd "$r" && find . | LC_ALL=C sort | cpio --quiet -o -H newc -R 0:0) | gzip -9n >"$w/ramdisk"

# The bootloader puts the device tree at 30 MiB and the test system at 32 MiB.
python3 - "$k/Image" "$k/angler.dtb" <<'PY'
import os, struct, sys
size = struct.unpack_from("<Q", open(sys.argv[1], "rb").read(64), 16)[0]
room = 0x1e00000 - 0x8000
print(f"kernel in memory: {size/1048576:.1f} of {room/1048576:.1f} MiB")
assert 0 < size <= room, "kernel too large"
assert os.path.getsize(sys.argv[2]) <= 0x200000, "device tree too large"
PY
gzip -9nc "$k/Image" >"$w/kernel"
cat "$k/angler.dtb" >>"$w/kernel"

cmd="console=tty0 fbcon=font:TER16x32 rdinit=/init panic=10 reboot=warm maxcpus=1"
cmd="$cmd fw_devlink.sync_state=timeout loglevel=7 deferred_probe_timeout=8 msm.separate_gpu_kms=1"
# The Wi-Fi chip must not change access points by itself: wifi does that, with new keys
cmd="$cmd brcmfmac.roamoff=1"
# The radio may doze 0.4 s after a packet instead of 2 s. Awake, it needs 0.8 W
cmd="$cmd brcmfmac.ps_timeout=400"
# And the link to its chip may sleep whenever nothing moves. That saves 0.1 W
cmd="$cmd pcie_aspm.policy=powersave"
# A core that hangs while the phone falls asleep or wakes up: the watchdog must see it
cmd="$cmd qcom_wdt.run_in_suspend=1"
# The watchdog in the power chip has its own clock. It must see everything else
cmd="$cmd pm8916_wdt.run_in_suspend=1 pm8916_wdt.warm_reset=1"
# A mistake in the kernel leaves it half alive. Better start again at once
cmd="$cmd oops=panic"
mkbootimg --header_version 0 --pagesize 4096 --base 0 --kernel_offset 0x8000 \
    --ramdisk_offset 0x02000000 --tags_offset 0x01e00000 \
    --kernel "$w/kernel" --ramdisk "$w/ramdisk" --cmdline "$cmd" --output "$out"
test "$(stat -c %s "$out")" -le 33554432
ls -l "$out"
