# Results
Measured on one phone: Nexus 6P, model H1511, 64 GB ("Angler VN2"), bootloader angler-03.84.

## December 28, 2026: speed, heat, battery, Wi-Fi and the first job
| Test | Before | Now |
| --- | --- | --- |
| Speed of the small cores | fixed, 765 MHz measured | ten steps, 381 to 1552 MHz measured |
| Calculations at every speed, all four cores | | 120 of 120 right |
| Core supply | 1000 mV | 1000 mV up to 768 MHz, 1115 mV up to 960, 1180 mV above |
| Hottest core, four cores at full load | not measured | 39 °C at 384 MHz, 49 °C at 1555 MHz |
| Hottest seen in any test | | 64 °C, at 1555 MHz with all four cores |
| Speed while working as a watcher | 768 MHz | 89 % of the time at 384 MHz |
| Load while working, screen on | | processor idle, 104 MB of memory in use |
| Time until the shell answers | about 5 s | about 5 s |

| Wi-Fi | Result |
| --- | --- |
| Chip ready | 1 s after the command |
| Joined | first try, WPA2 with AES |
| 25 MB from the internet | 0.99 s, about 200 Mbit/s |
| Wi-Fi program killed | back after 9 s |
| Interface switched off | back after 5 s |
| Wrong password | says so, keeps trying, joins once the right one is there |
| Key exchange against a made-up attacker | everything right, on the phone |

| Watcher | Result |
| --- | --- |
| 37 machines and websites | looked at within 30 s of the start |
| A page taken away on purpose | reported after 3 failures in a row |
| The same page back | reported after 2 good looks |
| Its own Wi-Fi gone | one line about itself, no false alarms |

| When it fails | Back in the fastboot menu after |
| --- | --- |
| Kernel busy for ever | 34 s |
| Kernel waits quietly for ever, all cores asleep | 33 s |
| Start hangs, limit set to 12 s for the test | 14 s |
| First program ends during the start | 14 s |

It takes two watchdogs. The counter of the one in the chip stands still while all four cores sleep, so it never notices a quiet hang. A second one in the kernel catches that. `tools/fail-test.sh` repeats these tests.

| Work repairs itself | After |
| --- | --- |
| Watcher killed | 12 s |
| Connected to the Wi-Fi, but no data comes through | 38 s, it chose another access point |
| Watcher frozen | 77 s, once its last sign of life is ten minutes old |

`tools/work-test.sh` repeats these.

**Power is not measured yet.** On the USB cable the battery is at rest and the gauge shows nothing. `battery-test` waits until the cable is out and then measures for three minutes.

## December 28, 2026: first start
| Test | Result |
| --- | --- |
| Kernel starts from memory | Yes. The USB shell answers about 5 seconds after the start command |
| Small cores | All 4 start. 4 of 4 fresh starts in a row, plus the first one |
| Work done by 1 core | 96 MiB of SHA-256 in 5.0 s, the same on each core |
| Work done by 4 cores | 384 MiB in the same 5.1 s |
| One minute with 4 cores at full load | 284 checked calculations, 0 wrong |
| Heat in that minute | 40 to 43 C, measured on the power chip, not in the cores |
| Free memory | 2657 MB of 2734 MB after the start |
| Screen | Driver starts at 1440 x 2560. Checked by reading the picture back, not yet by eye |
| Normal restart | Android starts again as before |
| Crash on purpose | Back in the fastboot menu after 15 s, crash log kept |

## Known problems
- A core that has been started cannot be switched off again.
- Clocks and power domains that nobody uses stay on, and idle cores do not sleep deeply. This is not as efficient as it can be.
- One I2C bus misses its DMA channel. It works without it.
- The battery gauge never says "charging". Level, voltage and heat are right. The current has only been seen at rest so far.
- An answer of the battery gauge can take more than a second.

## Solved
- The memory supply of the cores had no vote after the start, so the kernel could have lowered it. It now has one, at the level the phone's original kernel uses.
- Two DMA engines did not start, because their version was described wrongly.
