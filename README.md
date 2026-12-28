# Second Shift

A current Linux kernel for the Google Nexus 6P (`angler`, Snapdragon 810), so a phone from 2015 can take a second job as a small, quiet, always-on computer.

**Status: early, but it runs.** On December 28, 2026 this kernel started on a real Nexus 6P (H1511) with all four small cores. It runs from memory as a test system. There is no Wi-Fi setup, battery reading or installer yet.

![The phone's screen: Linux 7.4.0, cores online 0-3, 2638 MB of memory free, 41 C](docs/screen.png)

## Why
The phone has a battery, a very good screen, Wi-Fi and eight cores, and it uses little power. Its last Android security update was in December 2018. With a current kernel it can be useful again.

The goal is a kernel that is efficient, not only one that starts:

| | Now | Goal |
| --- | --- | --- |
| Cores in use | **the 4 small ones** | done |
| Heat sensors | power chip only | read, with a safe limit |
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
| [0001](patches/0001-arm64-dts-qcom-angler-Match-the-Angler-VN2-board.patch) | Matches the board number of the H1511 ("Angler VN2") |
| [0002](patches/0002-firmware-qcom-scm-Set-the-start-address-of-64-bit-co.patch) | Tells the phone's firmware that new cores run 64-bit code |
| [0003](patches/0003-arm64-Start-the-MSM8994-Cortex-A53-cores-without-PSC.patch) | Starts the small cores the way this phone's firmware expects |
| [0004](patches/0004-arm64-dts-qcom-angler-Use-the-four-small-cores.patch) | Uses the four small cores and leaves the large ones off |

## Build
On a computer with Docker, about 10 GB of free space and a disk that tells upper and lower case apart:

```sh
tools/get-source.sh     # Linux 7.4, checked, with all patches
tools/build.sh          # makes out/second-shift.img
```

The image is a test system. It runs from memory, writes nothing to the phone's storage, and opens a shell over the USB cable. After 30 minutes it restarts the phone by itself.

On an Apple silicon Mac, [tools/try-vm.swift](tools/try-vm.swift) starts the same kernel in a small virtual machine. That tests the kernel, the test system and its commands. It does not test the new core start code, because a virtual machine starts its cores the standard way.

The steps for a first start on a phone are in [docs/first-boot.md](docs/first-boot.md).

> [!WARNING]
> Starting it needs an unlocked bootloader, and unlocking **erases the phone**. This is experimental work on old hardware with an old battery. Use a phone you can afford to lose.

## License
[GPL-2.0-only](LICENSE), like the kernel. Not connected with Google, Huawei or Qualcomm.
