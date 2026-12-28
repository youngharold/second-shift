#!/usr/bin/env python3
"""Run commands on the test system over the USB cable and print the answers.

phone-shell.py [--wait SECONDS] [--timeout SECONDS] [--put FILE] [COMMAND ...]
Each command gets its own time limit. A command that never answers is
reported, and the ones after it are not sent. --put first writes what comes in
on standard input to FILE on the phone. It never prints the contents.
"""
import argparse
import base64
import glob
import hashlib
import os
import select
import sys
import termios
import time

p = argparse.ArgumentParser()
p.add_argument("--wait", type=float, default=5, help="wait this long for the phone to appear")
p.add_argument("--timeout", type=float, default=15, help="time limit for each command")
p.add_argument("--put", metavar="FILE", help="write standard input to this file on the phone")
p.add_argument("commands", nargs="*")
a = p.parse_args()
put = sys.stdin.buffer.read() if a.put else None

end = time.time() + a.wait
while True:
    # The name comes from the serial number the test system gives itself.
    ports = [d for d in glob.glob("/dev/cu.usbmodem*") if "test" in d and "kernel" in d]
    if ports or time.time() > end:
        break
    time.sleep(0.5)
if not ports:
    sys.exit("the phone's shell is not on the USB cable")

fd = os.open(ports[0], os.O_RDWR | os.O_NOCTTY | os.O_NONBLOCK)
t = termios.tcgetattr(fd)
t[0] = t[1] = t[3] = 0
t[2] = termios.CS8 | termios.CREAD | termios.CLOCAL
t[4] = t[5] = termios.B115200
termios.tcsetattr(fd, termios.TCSANOW, t)


def read_until(mark, limit):
    got = b""
    stop = time.time() + limit
    while time.time() < stop:
        if select.select([fd], [], [], 0.2)[0]:
            try:
                part = os.read(fd, 65536)
            except BlockingIOError:
                continue
            except OSError:
                return got, False
            got += part
            if mark in got:
                return got, True
    return got, False


def send(text):
    data = text.encode()
    while data:
        select.select([], [fd], [], 5)
        try:
            data = data[os.write(fd, data[:256]):]
        except BlockingIOError:
            time.sleep(0.05)


# A word that nothing else prints, so an old answer is never taken for this one
word = f"shell-{os.getpid()}-{os.urandom(4).hex()}"
send(f"\nstty -echo; PS1=; : >/tmp/contact; echo {word[:4]}''{word[4:]}\n")
if not read_until(word.encode(), 8)[1]:
    sys.exit(f"{ports[0]} does not answer")
read_until(b"\x00", 0.5)
if a.put:
    # The name is not quoted, so keep it simple
    if not all(c.isalnum() or c in "/._-" for c in a.put):
        sys.exit("--put: only letters, digits and /._- in the file name")
    send(f"rm -f {a.put}.new; umask 077; base64 -d >{a.put}.new <<'E_O_F'\n{base64.encodebytes(put).decode()}E_O_F\n")
    want = hashlib.sha256(put).hexdigest()
    send(f"umask 022; sha256sum {a.put}.new | cut -c1-64; echo; echo put''done\n")
    out, ok = read_until(b"putdone", 10 + len(put) / 20000)
    if not ok or want.encode() not in out:
        sys.exit(f"{a.put} did not arrive intact, the old one is still there")
    # In one step, so that there is always a whole file
    send(f"sync; mv {a.put}.new {a.put} && sync; echo moved''-$?\n")
    if not read_until(b"moved-0", 10)[1]:
        sys.exit(f"{a.put} could not be put in place")
    print(f"{a.put}: {len(put)} bytes, arrived intact", flush=True)
for n, c in enumerate(a.commands):
    mark = f"end-of-{n}-{os.getpid()}"
    print(f"$ {c}", flush=True)
    send(f"{c}\necho; echo {mark[:4]}''{mark[4:]} $?\n")
    out, ok = read_until(mark.encode(), a.timeout)
    print(out.decode(errors="replace").replace("\r", "").split(mark)[0].strip("\n"), flush=True)
    if not ok:
        sys.exit("NO ANSWER, stopped here")
    read_until(b"\n", 0.3)
