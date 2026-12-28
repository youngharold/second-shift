# Nightlight
An operating system for one phone, the Nexus 6P, and one job: a clock for the night. It is not Linux and has no parts of it, except the letters (Terminus, from the kernel's font folder).

| File | What is in it |
| --- | --- |
| [start.S](start.S) | The first instructions. Watchdog on, copy itself to its place, memory protection and caches, saving and restoring tasks |
| [main.c](main.c) | Everything else a system needs: memory map, log, tasks, timer, screen, watchdog |
| [draw.c](draw.c) | Smooth lines, rings and digits, and letters |
| [face.c](face.c) | The clock itself |
| [try-face.c](try-face.c) | Draws the clock into a file on a normal computer |

## How it works
- The bootloader takes it for a Linux kernel, because it has the same 64 bytes at the start.
- The bootloader's picture memory stays where it is. Nightlight draws into it, writes the changed lines back from the cache and tells the display to send the picture. The panel remembers it.
- There is no regular tick. The timer is set for the next moment somebody has work, and until then the processor sleeps.
- Only the memory it uses is mapped. Anything else is a fault, and a fault ends in the log and the start menu.
- The log goes where Linux looks for the messages of a crashed kernel: `/sys/fs/pstore/console-ramoops-0` after the next start.
- The very first thing it does is to start the watchdog, so a mistake costs ten seconds and not the phone.

## Try it
```sh
nightlight/build.sh                 # makes out/nightlight.img
tools/nightlight.sh SERIAL 60       # start it from memory for 60 seconds
```
Without the seconds it runs until somebody holds power and volume down.

It runs on one core and leaves the clocks as the bootloader set them. It cannot do anything about the battery, so do not leave it alone for long.
