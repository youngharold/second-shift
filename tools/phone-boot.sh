#!/bin/bash
# Start an image on the phone from memory and wait for its shell.
# phone-boot.sh SERIAL IMAGE
P=${ANDROID_HOME:-$HOME/Library/Android/sdk}/platform-tools/fastboot
"$P" devices | grep -q "$1" || { echo "the phone is not in its fastboot menu"; exit 1; }
"$P" -s "$1" getvar product 2>&1 | grep -q "^product: *angler" || { echo "this is not a Nexus 6P"; exit 1; }
"$P" -s "$1" boot "$2" 2>&1 | grep -E "OKAY|FAILED|error" | tail -1
for i in $(seq 1 40); do
    for d in /dev/cu.usbmodem*test*kernel*; do [ -e "$d" ] && { echo "shell after about $i s"; exit 0; }; done
    sleep 1
done
echo "no shell after 40 s"; exit 1
