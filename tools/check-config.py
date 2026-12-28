#!/usr/bin/env python3
"""check-config.py WANTED RESULT   Did the kernel take every setting we asked for?

The kernel's own tools drop a setting without a word when something it depends on
is missing, or when the source does not know it."""
import re, sys


def read(path):
    values = {}
    for line in open(path):
        if m := re.match(r"(CONFIG_\w+)=(.*)", line):
            values[m[1]] = m[2].strip()
        elif m := re.match(r"# (CONFIG_\w+) is not set", line):
            values[m[1]] = "n"
    return values


wanted, result = read(sys.argv[1]), read(sys.argv[2])
lost = [f"{k}: wanted {v}, got {result.get(k, 'n')}" for k, v in wanted.items() if result.get(k, "n") != v]
if lost:
    sys.exit("settings that did not arrive:\n  " + "\n  ".join(lost))
