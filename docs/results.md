# Results
Measured on one phone: Nexus 6P, model H1511, 64 GB ("Angler VN2"), bootloader angler-03.84.

## December 28, 2026, later: power
Measured at the battery while the charger is told to ignore the cable, so nobody has to pull it. `draw` does this. Each value is the mean of 12 to 20 fresh samples, on one phone.

| Idle, screen off, no Wi-Fi | Power |
| --- | --- |
| Before | 1171 mW (1156 to 1210) |
| Memory and buses follow the work, speed comes down after a burst, unused clocks and the big cores' supply off | 848 mW (833 to 928) |
| Idle cores at a voltage that just keeps their contents | 843 mW (815 to 924), no real difference |
| Idle cores switched off | 781 mW (759 to 891) |

**Corrected the same day.** The first version of this table said 1204, 898, 847 and 815 mW. To save power the gauge's driver returned the same sample for up to ten seconds, so those values stood on one or two samples each. `draw` now asks for a fresh one every time and says how many it got. The total was right. The step in the middle was not: it saves nothing that can be measured. From one start to the next the same kernel differs by up to 40 mW.

| Parts switched down by hand, in one run | Power |
| --- | --- |
| Nothing | 742 mW |
| Memory supply (VDD_MX) from its top level to nominal | 765 mW |
| Supply of the graphics core off as well | 758 mW |
| Memory clock at 100 MHz as well | 751 mW |
| USB off as well | 674 mW |

So USB costs about 75 mW, and the first three nothing that can be measured.

At work, with Wi-Fi, the screen on and 37 machines and websites to look at, it uses about 1.3 W, measured with the old meter over a minute. That was not measured before the changes.

| Four cores busy, before these changes | Power | SHA-256 per joule |
| --- | --- | --- |
| 384 MHz | 1613 mW | 22.0 MB |
| 768 MHz | 2000 mW | 36.9 MB |
| 1555 MHz | 3737 mW | 40.3 MB |

So working fast and then sleeping is cheaper than working slowly.

| Can the sleep be trusted? | Result |
| --- | --- |
| Eight workers that sleep for random short times and check a sum after each, 40 s | 2687 sums, 0 wrong |
| Light deep sleep in that time | 70280 times |
| Cores switched off in that time | 788 times |
| The same again with the final kernel, 30 s | 2072 sums, 0 wrong |
| Four fresh starts with it in a row | all four cores each time |

`sleep-test` repeats this.

### What kept it awake
- The display driver asked for 6400 MB/s of memory speed when it was loaded, and never gave that back. With the screen off, the memory still ran at 800 MHz.
- After a burst of work the speed governor is not asked again when all cores go idle. Speed, voltage and memory stayed up. Waking each core once, a tenth of a second later, is enough.
- The battery gauge lets others in once per measuring cycle, up to 1.5 s apart. The driver asked three times per reading and looked every millisecond or two.
- The bootloader leaves the supply of the four big cores on.

### Nightlight, the first starts of an own system
| Test | Result |
| --- | --- |
| First start | ran for its 20 s, 20 pictures, then back to the start menu |
| Second start | 12 pictures drawn, 12 reached the panel |
| Awake | 2.7 % and 3.5 % of the time |
| Its log | found by the next Linux in the memory that survives a restart |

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
- A core switches itself off when idle, but cannot be taken out of service.
- The cores sleep one by one. The part of the chip they share, its main supplies and the main clock stay on, and that is most of the 0.8 W that is left.
- One I2C bus misses its DMA channel. It works without it.
- An answer of the battery gauge can take more than a second.

## Solved
- The memory supply of the cores had no vote after the start, so the kernel could have lowered it. It now has one, at the level the phone's original kernel uses.
- Two DMA engines did not start, because their version was described wrongly.
