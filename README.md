# Second Shift

A current Linux kernel for the Google Nexus 6P (`angler`, Snapdragon 810), and a second job for a phone from 2015: it watches your websites and machines from the outside, and shows on its own screen what works and what does not.

<img src="docs/screen.png" alt="Sample of the phone's screen: a large clock, the line 1 of 22 has a problem, and a list of machines and websites with a green dot each, one of them red" width="320">

**Status: it runs and it works, on one phone, from its own storage.** Linux 7.4 with all four small cores, speed control, heat sensors, battery reading, Wi-Fi and the screen. Switched on or restarted, it goes to work by itself, without a computer. You can also start it from memory first, which writes nothing to the phone. [How to install it, and how to get Android back](docs/install.md).

It is the first device of [BytesOS](https://github.com/youngharold/bytesos), an operating system for AI agents on local models.

## What it does
| | First start | Now |
| --- | --- | --- |
| Cores in use | 4 small ones | 4 small ones |
| Speed | fixed at 768 MHz | 384 to 1555 MHz, chosen by the kernel |
| Heat sensors | power chip only | one in each core, slows down at 75 °C |
| Power when idle, screen off | 1.2 W | 0.8 W |
| Power at work with Wi-Fi, the screen left as the bootloader set it | 1.3 W with the first version | 0.85 W |
| Power at work with Wi-Fi and our own picture on the screen | 1.05 W, before the display engine could rest | 0.79 W |
| Power with the whole phone asleep, until its own clock wakes it | not tried | 0.27 W |
| Battery | not read | read, and at work kept about half full, so that it ages slowly |
| Wi-Fi | not set up | WPA2, about 200 Mbit/s, comes back by itself |
| When it crashes or hangs | stays that way | back at work by itself, about a minute after a crash. Three watchdogs look after the quieter ways to hang |
| After a restart | an Android phone | has looked at all 37 machines and websites after 49 seconds |
| Its job | none | watches machines and websites |

At work it is idle nearly all the time and needs about 100 MB of memory with the screen on. All measurements are in [docs/results.md](docs/results.md).

<img src="docs/power.svg" alt="Chart: what the idle phone draws from its battery. Before 1171 mW, memory and speed come down and unused parts are off 848 mW, idle cores switch off 781 mW" width="640">

Most of that was found by asking what keeps running when nothing happens. The display driver wanted fast memory with the screen off. The speed governor left the cores at the speed of their last burst. Reading the battery kept a core awake for seconds. And the idle cores only stopped their clocks, although the chip can switch them off, even without the firmware interface that Linux normally uses for this. [How each step was measured](docs/results.md).

The four large cores stay off on purpose. They use the most power, and they are the part that fails on many of these phones.

## The parts
- **Kernel:** Linux 7.4 with 103 patches, [83 of them here](docs/patches.md).
- **[caretaker](initramfs/caretaker.c):** the first program on the phone. It looks after the battery, feeds the watchdog and starts everything else again when it ends.
- **[wifi](initramfs/wifi.c):** a WPA2 client in one file, about 1100 lines, that uses the kernel's own encryption. It [has a test](tests/wifi-test.c) with a made-up attacker.
- **[tilt](initramfs/tilt.c):** asks the phone's sensor hub which side is up, so that the picture turns with the phone. The hub is a small processor of its own and still runs the software Google left on it.
- **[own-model](initramfs/own-model):** a small language model on the phone itself, for the moments when nothing stronger can be reached. `tools/put-model.sh` puts it there. With `tools/put-mind.sh` it also goes along when the phone [puts BytesOS on a computer](https://github.com/youngharold/bytesos/blob/main/docs/plug.md#copy-yourself). [What it can do](https://github.com/youngharold/bytesos/blob/main/docs/small-models.md)
- **[mic](initramfs/mic.c), [sound](initramfs/sound), [listen](initramfs/listen):** the phone's microphones, the processor and the chip behind them, and one spoken sentence as text, worked out on the phone. The microphone is on only while `listen` runs, whatever ends it. `tools/put-hear.sh` brings the part that understands speech. [How it works](https://github.com/youngharold/bytesos/blob/main/docs/voice.md)
- **[plug](initramfs/plug):** makes the phone the drive, keyboard and network card from which an old computer starts BytesOS. The computer can only read that drive, and it never gets the phone's own USB shell, also not after a restart. [How it works](https://github.com/youngharold/bytesos/blob/main/docs/plug.md)
- **[keys](initramfs/keys):** makes the phone a USB keyboard for the computer it is plugged into, in the simple language a BIOS understands. The first piece of a phone that starts old computers. Tried on one computer that was already running, and with two [simulated ones](tools/virtual-pc.py): the UEFI there (OVMF) takes its keys, the old BIOS (SeaBIOS) only looks at the drive beside it. It writes down how often its key was taken, so that the start screen can say which of the two it is. No real BIOS has tried it yet.
- **[watcher](watcher/):** one Go program without other libraries. It looks at web pages, ports and certificates, waits for three failures in a row before it believes one, and can tell a broken website from a broken internet connection or name server at home. How to set it up: [docs/watcher.md](docs/watcher.md).

## Nightlight: a whole system in 21 KB
<img src="docs/nightlight.png" alt="Nightlight's screen: a thin orange ring that fills with the seconds, large digits, the date, and below it the size of the system and how long it was awake" width="240">

The same phone also runs an operating system that is not Linux. [Nightlight](nightlight/) was written from nothing for this one phone: its first instructions, memory protection, interrupts, tasks that take turns, a log that survives a restart, a watchdog and the screen. It is a night clock, and it sleeps between two seconds. On the phone, 12 of 12 pictures reached the screen, and it was awake for 3.5 % of the time. The picture above is drawn by the same code on a computer.

It exists to show how little is needed, and as a place to try things on the bare chip. Watching websites stays the job of Linux.

## What this builds on
- [angler-mainline](https://github.com/theshubhamp/angler-mainline) by Shubham Patil: 20 patches for the screen, graphics, touch and Wi-Fi on Linux 7.4. This project starts from them.
- [msm8994-mainline](https://github.com/msm8994-mainline/linux) by davigamer987 and sonic011gamer, made for the OnePlus 2, which has the same chip: the processor clock, the heat sensors, the battery gauge, giving back clocks that nobody uses, and the driver for the sound chip with its microphones. Their patches are here under their names, fitted to this phone.
- The first Linux support for this phone by Jeremy McNicoll, and later work by Petr Vorel, both in the official kernel.
- Google's original kernel for the phone, the reference for its voltages and wiring.
- The letters on the phone's screen are from the font [Inter](https://rsms.me/inter/) ([license](watcher/OFL-Inter.txt)).

## Build
On a computer with Docker, about 10 GB of free space and a disk that tells upper and lower case apart:

```sh
tools/get-source.sh     # Linux 7.4, checked, with all patches
tools/build-watcher.sh  # needs Go 1.25; leave it out for a kernel without the watcher
tools/build.sh          # makes out/second-shift.img
```

Then follow [docs/first-boot.md](docs/first-boot.md). The image starts from memory and opens a shell over the USB cable. After 30 minutes the phone goes back to its fastboot menu by itself, unless it has been given a job. When that works, [install it](docs/install.md).

On an Apple silicon Mac, [tools/try-vm.swift](tools/try-vm.swift) starts the same kernel in a small virtual machine. That tests the kernel, the test system and its commands, but not the parts that need the phone.

[tools/virtual.sh](tools/virtual.sh) goes further. There the kernel also gets a USB socket whose other end is in the same kernel. The phone's own script offers the drive of [BytesOS](https://github.com/youngharold/bytesos) there, a pretended computer reads it, stands still, and starts again, and the start screen has to notice all of it:

```sh
MORE=configs/virtual.config tools/build.sh virtual    # once
tools/virtual.sh START.TEST PLUG.IMG                  # about six minutes
tools/virtual.sh START.TEST PLUG.IMG whole@secure     # about two and a half
```

With `whole@old`, `whole@new` or `whole@secure` a whole simulated computer is on that cable. Its USB device is the one that the phone's kernel makes, with drive, keyboard and network card in one. A test program operates the page of the start screen, by its buttons and without a finger. With `new` and `secure` the phone's keys open the settings of the computer and choose BytesOS there, with `old` the computer's own keyboard has to do it, because that BIOS does not hear the phone. Then the computer starts BytesOS from the phone, the phone puts it on the disk and is taken off, and the computer starts again without it. More words make it harder: `whole@old@alone` takes the phone only as a drive until BytesOS runs, `@usb3` has the newer socket, `@slow` a cable at the speed of USB 1.1, `@small` 512 MB of memory, `@desk` a USB keyboard, a mouse and a second stick beside the phone, and `@slow@hub` an old USB hub in between. With `@walk` somebody taps on the phone first and switches the computer on 50 seconds later, and with `@drowsy` the BIOS does not look at the keyboard for eight seconds. With `@taps` the whole program of the start screen runs on the phone, and all that happens is a finger on its pages, from "Be the plug" to "You are off". `@then-new` goes on with a second computer right after the first one. With `@pulled` the cable comes out while BytesOS loads, and somebody has to begin once more. With `@again` the phone is plugged in a second time at the end, when the computer has BytesOS on its disk as well.

> [!WARNING]
> Starting it needs an unlocked bootloader, and unlocking **erases the phone**. This is experimental work on old hardware with an old battery. Use a phone you can afford to lose, and look at its battery first.

> [!NOTE]
> The Wi-Fi chip runs its maker's software from 2017, taken from the phone itself. Nobody fixes faults in it any more. Put the phone in a guest network if you have one, and give it nothing secret.

## License
[GPL-2.0-only](LICENSE), like the kernel. Not connected with Google, Huawei or Qualcomm.
