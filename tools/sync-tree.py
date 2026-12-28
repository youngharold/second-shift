#!/usr/bin/env python3
"""Unpack a tar stream over a folder. Unchanged files keep their time stamp,
so the next build compiles only what changed. Files not in the stream go."""
import os
import sys
import tarfile

dest = sys.argv[1]
seen = set()
changed = 0
with tarfile.open(fileobj=sys.stdin.buffer, mode="r|") as tar:
    for m in tar:
        name = os.path.normpath(m.name)
        if name.startswith(("..", "/")):
            sys.exit(f"unsafe path: {m.name}")
        path = os.path.join(dest, name)
        if m.isdir():
            os.makedirs(path, exist_ok=True)
            continue
        if not (m.isfile() or m.issym()):
            continue
        seen.add(name)
        if m.issym():
            if os.path.islink(path) and os.readlink(path) == m.linkname:
                continue
            data = None
        else:
            data = tar.extractfile(m).read()
            if os.path.isfile(path) and not os.path.islink(path) and os.path.getsize(path) == len(data):
                with open(path, "rb") as old:
                    if old.read() == data:
                        continue
        os.makedirs(os.path.dirname(path), exist_ok=True)
        if os.path.lexists(path):
            os.remove(path)
        if data is None:
            os.symlink(m.linkname, path)
        else:
            with open(path, "wb") as new:
                new.write(data)
            os.chmod(path, m.mode & 0o777)
        changed += 1
gone = 0
for root, _, files in os.walk(dest):
    for f in files:
        path = os.path.join(root, f)
        if os.path.relpath(path, dest) not in seen:
            os.remove(path)
            gone += 1
print(f"source: {changed} files changed, {gone} removed, {len(seen)} in all")
if not seen:
    sys.exit("empty stream")
