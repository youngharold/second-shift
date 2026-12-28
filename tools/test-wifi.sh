#!/bin/sh
# Build the key exchange test. The result is out/wifi-test, for the phone:
#   phone-shell.py --put /tmp/wifi-test <out/wifi-test; phone-shell.py "chmod 700 /tmp/wifi-test; /tmp/wifi-test"
set -eu
cd "$(dirname "$0")/.."; mkdir -p out
docker run --rm --network none -v "$PWD:/w:ro" -v "$PWD/out:/img" second-shift-builder:1 sh -c '
    # The kernel is asked through one function. The test has its own.
    sed "s/^static int ask(struct msg/static int ask(struct msg *m, void (*fn)(int cmd, const u8 *d, int len));\nstatic __attribute__((unused)) int ask_kernel(struct msg/" \
        /w/initramfs/wifi.c >/tmp/wifi-under-test.c
    grep -q ask_kernel /tmp/wifi-under-test.c
    cp /w/tests/wifi-test.c /tmp/ && gcc -O2 -Wall -Wno-unused-function -static -s -o /img/wifi-test /tmp/wifi-test.c'
ls -l out/wifi-test
