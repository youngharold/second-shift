#!/bin/bash
# Start several images one after another and measure what each uses while idle.
# power-steps.sh SERIAL IMAGE [IMAGE ...]     The charger ignores the cable meanwhile.
here=$(dirname "$0"); serial=$1; shift
for img in "$@"; do
    "$here/start-test.sh" "$serial" "$img" 1 | grep -v "^1 of 1" | cut -c1-160
    "$here/phone-shell.py" --timeout 50 "sleep 25; draw 10; cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_cur_freq; grep . /sys/devices/system/cpu/cpu*/cpuidle/state*/usage 2>/dev/null | tr '\n' ' '" |
        grep -v '^\$' | sed "s|^|$(basename "$img"): |"
done
