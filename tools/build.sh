#!/bin/sh
# Build the kernel and the test image. CPUS=n limits the processor use.
# REF=branch builds another state of the source, MORE=configs/x.config adds settings.
# Then what is compiled goes into a folder of its own.
set -eu
cd "$(dirname "$0")/.."
cpus=${CPUS:-4}; name=${1:-second-shift}; img=second-shift-builder:1; vol=second-shift-out
docker image inspect "$img" >/dev/null 2>&1 || docker build -t "$img" tools/builder
docker volume create "$vol" >/dev/null
mkdir -p out
# The source is copied to the container's own disk. A shared folder is far slower.
# sync-tree.py keeps the time stamps, so a second build compiles only what changed.
git -C build/linux-7.4 archive "${REF:-HEAD}" | docker run --rm -i --network none -v "$vol:/out" \
    -v "$PWD/tools:/tools:ro" "$img" python3 /tools/sync-tree.py /out/src
docker run --rm --network none --cpus "$cpus" --memory 8g -v "$PWD:/work:ro" -v "$PWD/tools:/tools:ro" -v "$PWD/out:/img" -v "$vol:/out" \
    -e ARCH=arm64 -e KBUILD_BUILD_USER=builder -e KBUILD_BUILD_HOST=second-shift -e MORE="${MORE:-}" "$img" sh -c '
    set -e; name=$1; j=$2; o=/out/base; [ -z "$MORE" ] || o=/out/$(basename "$MORE" .config); mkdir -p $o; cd /out/src
    cat /work/configs/baseline_defconfig /work/configs/second-shift.config ${MORE:+"/work/$MORE"} >/tmp/config
    # Always from our own settings. A build of an older source drops the settings it
    # does not know, and what is left over would quietly go into the next kernel.
    cp /tmp/config $o/.config
    m="make -s O=$o LOCALVERSION=-second-shift"
    $m olddefconfig
    python3 /tools/check-config.py /work/configs/second-shift.config $o/.config
    [ -z "$MORE" ] || python3 /tools/check-config.py "/work/$MORE" $o/.config
    $m -j"$j" Image qcom/msm8994-huawei-angler-rev-101.dtb
    mods="drivers/gpu/drm/panel/panel-samsung-s6e3ha3-angler.ko
        drivers/phy/qualcomm/phy-qcom-msm8994-pcie.ko
        drivers/soc/qcom/rpm-vote.ko
        drivers/soc/qcom/power-log.ko
        drivers/soc/qcom/hang-test.ko"
    $m -j"$j" $mods
    k=$(mktemp -d); cp $o/arch/arm64/boot/Image $k/Image
    cp $o/arch/arm64/boot/dts/qcom/msm8994-huawei-angler-rev-101.dtb $k/angler.dtb
    for f in $mods; do cp $o/$f $k/; done
    mv $k/panel-samsung-s6e3ha3-angler.ko $k/panel.ko
    /work/tools/make-image.sh $k /img/$name.img' sh "$name" "$((cpus + 1))"
