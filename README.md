# Second Shift

A current Linux kernel for the Google Nexus 6P (`angler`, Snapdragon 810), so a phone from 2015 can take a second job as a small, quiet, always-on computer.

**Status: early. The kernel builds. It has not been started on a phone yet.** This page will say so when that changes.

## Why
The phone has a battery, a very good screen, Wi-Fi and eight cores, and it uses little power. Its last Android security update was in December 2018. With a current kernel it can be useful again.

The goal is a kernel that is efficient, not only one that starts:

| | Now | Goal |
| --- | --- | --- |
| Cores in use | 1 | the 4 small ones |
| Heat sensors | none | read, with a safe limit |
| Speed control | none | slow down when idle |
| Battery | not read | read, then a charge limit |

The four large cores stay off on purpose. They use the most power, and they are the part that fails on many of these phones.

Every step gets a measurement before and after. Results go in [docs/results.md](docs/results.md).

## What this builds on
- [angler-mainline](https://github.com/theshubhamp/angler-mainline) by Shubham Patil: 20 patches for the screen, graphics, touch and Wi-Fi on Linux 7.4. This project starts from them.
- The first Linux support for this phone by Jeremy McNicoll, and later work by Petr Vorel, both in the official kernel.
- Google's original kernel for the phone, which is the reference for the hardware.

## What is new here
| Patch | What it does |
| --- | --- |
| [0001](patches/) | Matches the board number of the H1511 ("Angler VN2") |
| [0002](patches/) | Starts the small cores the way this phone's firmware expects |
| [0003](patches/) | Uses the four small cores and leaves the large ones off |

## Build
On a computer with Docker, about 10 GB of free space and a disk that tells upper and lower case apart:

```sh
tools/get-source.sh     # Linux 7.4, checked, with all patches
tools/build.sh          # makes out/second-shift.img
```

The image is a test system. It runs from memory, writes nothing to the phone's storage, and opens a shell over the USB cable.

> [!WARNING]
> Starting it needs an unlocked bootloader, and unlocking **erases the phone**. This is experimental work on old hardware with an old battery. Use a phone you can afford to lose.

## License
[GPL-2.0-only](LICENSE), like the kernel. Not connected with Google, Huawei or Qualcomm.
