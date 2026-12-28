#!/usr/bin/env python3
"""Turn a Wi-Fi password into the key file for the phone.

wifi-key.py NAME <password     writes the name and the network's master key

The key comes from the password and the name (PBKDF2, as WPA2 defines it), so
the password itself never has to leave this computer. On a Mac:

    security find-generic-password -s my-wifi -w | tools/wifi-key.py "My network" |
        tools/phone-shell.py --put /tmp/wifi.key
"""
import hashlib
import sys

if len(sys.argv) != 2 or sys.stdin.isatty():
    sys.exit(__doc__)
name = sys.argv[1].encode()
word = sys.stdin.buffer.readline().rstrip(b"\r\n")
if not 1 <= len(name) <= 32 or b"\n" in name:
    sys.exit("a network name has 1 to 32 bytes")
if not 8 <= len(word) <= 63:
    sys.exit("a WPA2 password has 8 to 63 characters, this one does not")
sys.stdout.buffer.write(name + b"\n" + hashlib.pbkdf2_hmac("sha1", word, name, 4096, 32).hex().encode() + b"\n")
