#!/usr/bin/env python3
"""edit-cmdline.py IN.img OUT.img [-WORD | +WORD ...]
Take words out of the kernel command line of a boot image, or add some, to try
a setting without a new build. A word to take out may leave off its value."""
import sys
d = bytearray(open(sys.argv[1], "rb").read())
c = (d[64:576].split(b"\0")[0] + (d[608:1632].split(b"\0")[0] if d[575] else b"")).decode().split()
for a in sys.argv[3:]:
    if a[0] == "+":
        c.append(a[1:])
    else:
        n = len(c)
        c = [w for w in c if w != a[1:] and not w.startswith(a[1:] + "=")]
        if len(c) == n:
            sys.exit(f"{a[1:]} is not in the command line")
c = " ".join(c).encode()
assert len(c) < 512, "too long"
d[64:576] = c.ljust(512, b"\0")
d[608:1632] = bytes(1024)
open(sys.argv[2], "wb").write(d)
print(c.decode())
