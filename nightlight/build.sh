#!/bin/sh
# Build nightlight.img. Start it with tools/nightlight.sh, only from memory.
set -eu
cd "$(dirname "$0")/.."
docker run --rm --network none -v "$PWD:/work:ro" -v "$PWD/out:/img" -v second-shift-out:/out:ro second-shift-builder:1 sh -c '
    set -e; cd /tmp; n=/work/nightlight
    # The letters are Terminus, from the Linux source
    { echo "const unsigned char font[128 * 64] = {"; grep -oE "0x[0-9a-f]{2}" /out/src/lib/fonts/font_ter16x32.c | tail -16384 | head -8192 | tr "\n" ","; echo "};"; } >font.c
    gcc -Os -Wall -Wextra -ffreestanding -fno-builtin -fno-pic -fno-pie -no-pie -mcmodel=large -mstrict-align -fno-stack-protector \
        -fno-asynchronous-unwind-tables -nostdlib -static -Wl,--build-id=none -T $n/link.ld -DTREE_ROOM=0x40000 -o nightlight \
        $n/start.S $n/main.c $n/draw.c $n/face.c font.c
    objcopy -O binary nightlight nightlight.bin
    size nightlight; nm nightlight | grep -E " (_head|_bss|_end|vectors|tree)$"
    gzip -9nc nightlight.bin >kernel
    cat /out/base/arch/arm64/boot/dts/qcom/msm8994-huawei-angler-rev-101.dtb >>kernel
    echo >ramdisk
    mkbootimg --header_version 0 --pagesize 4096 --base 0 --kernel_offset 0x8000 --ramdisk_offset 0x02000000 \
        --tags_offset 0x01e00000 --kernel kernel --ramdisk ramdisk --cmdline "nightlight" --output /img/nightlight.img
    ls -l nightlight.bin /img/nightlight.img; objdump -d nightlight | sed -n "/<start>:/,/<_head>/p" | head -30'
