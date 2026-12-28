#!/usr/bin/env python3
"""Run commands on the test system over the USB cable and print the answers.

phone-shell.py [--wait SECONDS] [--timeout SECONDS] COMMAND [COMMAND ...]
Each command gets its own time limit. A command that never answers is
reported, and the ones after it are not sent.
"""
import argparse
import glob
import os
import select
import sys
import termios
import time

p = argparse.ArgumentParser()
p.add_argument("--wait", type=float, default=5, help="wait this long for the phone to appear")
p.add_argument("--timeout", type=float, default=15, help="time limit for each command")
p.add_argument("commands", nargs="+")
a = p.parse_args()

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


send("\nstty -echo; PS1=; echo rea''dy\n")
if not read_until(b"ready", 8)[1]:
    sys.exit(f"{ports[0]} does not answer")
read_until(b"\x00", 0.5)
for n, c in enumerate(a.commands):
    mark = f"end-of-{n}-{os.getpid()}"
    print(f"$ {c}", flush=True)
    send(f"{c}\necho; echo {mark[:4]}''{mark[4:]} $?\n")
    out, ok = read_until(mark.encode(), a.timeout)
    print(out.decode(errors="replace").replace("\r", "").split(mark)[0].strip("\n"), flush=True)
    if not ok:
        sys.exit("NO ANSWER, stopped here")
    read_until(b"\n", 0.3)
