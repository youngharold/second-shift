# Results
Measured on one phone: Nexus 6P, model H1511, 64 GB ("Angler VN2"), bootloader angler-03.84.

## December 28, 2026, afternoon: it knows which side is up
The motion sensor of this phone is not connected to the main processor. It is behind a sensor hub, an STM32 with software of its own that Google called nanohub. The Linux in this repository had never spoken to it.

| Test | Result |
| --- | --- |
| The hub's own software after eleven years | still there. It names its hardware, version 0x310, and 13 programs |
| First answer | `right`, and a camera in front of the phone agrees |
| The start screen in all four directions, with a pretended sensor | each picture the right way up, seen by the camera |
| Turned while running, compared with a fresh picture | the same to the last point, on four pages and in all directions |
| Power at work with the sensor on | 786 mW, 788 mW without it, so no difference that could be measured |

- The hub works out the direction itself, from 15 readings a second, and calls only when the answer changes. The main processor asks once and then sleeps.
- [tilt](../initramfs/tilt.c) is about 470 lines and runs outside the kernel. What it says goes to the start screen, one word a line.
- The hub listens to one question each time it is woken. What it knows by heart it answers at once, everything else it confirms first. The driver Google published expects a confirmation every time, but the hub's own source shows both ways.
- Nothing is ever written to the hub's memory.
- A second pair of eyes read the code before it was installed and found nine weak spots, among them two ways in which the picture could have stopped turning after months without anybody noticing. One answer of the hub can hold several events, and the first version read only the first of them.

### The phone as a keyboard
| Test | Result |
| --- | --- |
| Keyboard added while the system runs | the computer sees it a moment later, and the serial connection comes back by itself |
| Reports sent and fetched | 9 of 9 |
| Keyboard taken away again | the phone is as before |

- The first version could have cut the phone off: the shell that starts the change ends when USB goes away, and took the script with it before it could switch USB on again. It now runs on its own.
- A report counts as sent when it is in line, not when the computer has fetched it. So a key could have stayed pressed. Now the release is repeated until the computer has taken it.

### How full is full
The owner can now say on the start screen where charging stops. The rules went through 17 more steps with made-up readings. On the phone itself only the way down has been seen so far, because its battery was fuller than any limit that was tried.

## December 28, 2026, night: it stays, and sleeps on half the power
| Installed on the phone's own storage | Result |
| --- | --- |
| Restart, nobody helps | shell after 6 s, page up after 31 s, all 37 machines and websites looked at after 49 s |
| Kernel crashes at work | page up again after 37 s, crash log kept |
| Phone hangs while it falls asleep | page up again after 60 s |
| Three starts in a row that do not get to work | in the fastboot menu, 18 s after the fourth |
| Plug pulled five times, in a virtual machine | each start counted, notes whole |
| An area that this project did not make, or a start from memory | not opened, not one byte changed |

Before the installation, the start area was compared with Google's original file. They were the same, so the way back is exact.

| Asleep, picture on before | Power | Main supply |
| --- | --- | --- |
| Before | 610 mW | 1035 mV |
| The display's clocks really go off | 303 mW | 1035 mV |
| The supply goes down as well | 269 mW (256 to 276) | 920 mV |

- The driver for the display controller in this chip, mdp5, had nothing to do when the system goes to sleep, so its clocks and its claim on fast memory stayed. Its younger sister, dpu, does this right.
- The driver above it, mdss, switched its clocks off in a way that skips its claim on the main supply.
- Nobody had told the kernel which voltage the clocks need, so it stayed at the most the bootloader had set. Now each part asks for what the phone's original files say.
- Awake with a dark screen the main supply is at 920 mV too. That made no difference that could be measured.
- A sleep that begins with a dark screen still takes about 125 mW more than one that begins with a picture. Not understood yet.

| Hung on purpose while falling asleep (`tools/hang-test.sh`) | Back by itself after |
| --- | --- |
| A core spins with its interrupts off | 34 s, by the watchdog in the chip |
| A driver reads from a part that is switched off | 14 s. The read fails, and a fault like this now restarts the phone at once. Before that it took 93 s, until the kernel's own watchdog noticed |
| A driver waits for ever | 92 s, by the kernel's own watchdog |

These tests exist because of an experiment that hung the phone in its sleep and did not come back. The watchdog in the chip was switched off during sleep. Now it stays on.

The same experiment again, with this version: the phone is back in its start menu after 17 s, and the log names the cause. The experiment left the display out when the phone went to sleep, and then something drew on the screen while that part of the chip was off. A fault like that now restarts the phone instead of leaving it half dead.

There is a third watchdog now, in the power chip. It has a clock of its own and goes on counting when the processor and everything around it stand still. Test: only this one gets no more food, the other two do. The phone was back in its start menu after 123 s, and after 126 s when it slept without an alarm and the kernel's own watchdog was not allowed to act. After a crash the phone stays in the menu, nothing pulls it out again (watched for 160 s).

## December 28, 2026, evening: the whole phone sleeps
`nap 20` freezes all programs, sends every device to sleep, switches off the cores and their cache, and lets the clock in the power chip wake the phone after 20 seconds.

| | Power |
| --- | --- |
| Awake, idle, start screen on | 735 to 757 mW |
| Asleep, from the same start | 596 to 614 mW |
| At work between two rounds, awake | about 830 mW |
| At work, asleep | 561 to 578 mW |

The battery meter was read by a small kernel module meanwhile ([power-log](patches.md)), because programs are frozen.

| Can the sleep be trusted? | Result |
| --- | --- |
| 12 naps of 3 s and 14 of 2 s in a row, the last 14 with the screen on | all 26 ended by the clock, all four cores back, no warnings |
| `sleep-test` and `cache-test` right after a nap | 1326 sums and 43 times new data in the cache, 0 wrong |
| USB, the screen and Wi-Fi afterwards | come back by themselves. The Wi-Fi chip starts anew and joins the network again |
| Sleep without an alarm, on purpose | the kernel's watchdog restarted the phone, start menu after 93 s |

What was in the way:
- USB was dead after sleep. Its PHY loses the reference clock and its settings, and nothing gave them back. Now it gets a reset and its old settings.
- Interconnects and regulators ask the power manager (RPM) for something very late, when its answer could no longer come through. Each of them waited five seconds.
- The second sleep failed. After the first one the display driver used hardware channels that it had already given back. By the look of the code, that concerns other phones with this display unit (MDP5) as well.
- The processor kept the speed it happened to have, and with it supply and memory speed: 125 mW more from full speed. Now it goes to 384 MHz first.
- Without its driver, the display stays as the start code left it and takes 300 mW more, asleep too. Going to work now always starts the driver.

The phone does not nap at work yet. The screen goes dark meanwhile, and joining the Wi-Fi network again costs much of what the sleep saves. And 0.57 W is still a lot for a phone that does nothing: the chip's main supplies and its main clock never go off.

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

The four cores can also switch off the cache they share. This has been on by default since it ran for 20 minutes at work without a fault, 16128 times (`l2_off=0` leaves the cache on):

| Cache | Power, in turns within one run |
| --- | --- |
| On | 787 and 783 mW |
| Off whenever all cores are | 764 and 767 mW |

| Does the cache keep its promise? | Result |
| --- | --- |
| `cache-test`: write 200 KB of new data, let everything sleep for a quarter of a second, check it, 30 s | 108 times, 0 wrong, the cache sent to sleep 624 times |
| At rest | sent to sleep 9 times a second |

### At work
With Wi-Fi, and 37 machines and websites to look at. **Corrected on December 28, 2026:** this page used to say "the screen on". The first three lines were measured before our own screen driver was started for work. The screen still showed the picture of the bootloader then, and nothing drew on it.

| At work | Power |
| --- | --- |
| Before the four changes below | about 1.3 W (77 samples, 940 to 1857 mW) |
| After them | 850 mW (125 samples in three and a half minutes, 749 to 2136 mW) |
| The same, but the cores never switch off and keep their speed after a burst | 926 mW (124 samples, 817 to 2464 mW) |
| With our screen driver and the start screen | 1049 mW (165 new readings in 240 s, 982 to 2416 mW) |
| **The same, and the display engine rests between two pictures** | **788 mW** (165 new readings in 240 s, 708 to 2164 mW) |

The processor was not the reason. It was idle for more than 99 % of the time. The peaks were the radio: awake it needs about 800 mW more than dozing, and it was hardly ever allowed to doze.

- The watcher spread its looks evenly over the minute. That seemed polite, but each packet keeps the radio awake for two more seconds, so it never slept. Now everything due is looked at together, once a minute.
- The Wi-Fi driver kept the radio awake for 2 s after each packet. Now it is 0.4 s.
- The PCIe link to the Wi-Fi chip was set to stay awake all the time. Letting it sleep took the quiet seconds between two rounds from 951 mW (937 to 971) to 837 mW (825 to 877).
- Five seconds after each round Linux asked the router for its address again, and woke the radio for two packets. Now it asks after one second, while the radio is still awake.

Where the difference comes from, one part switched on after the other on a fresh start:

| | Power |
| --- | --- |
| Started, nothing to do | 737 mW (707 to 773) |
| and our screen driver | 967 mW (934 to 1031) |
| and the Wi-Fi chip, not joined | 1025 mW (993 to 1048) |
| and joined to the network | 1112 mW (998 to 1744) |

Our screen driver kept the display engine of the chip at 400 MHz, although a picture that does not change needs no engine: the panel shows it from its own memory. Now the engine, both links to the panel and their clocks go off about a second after the last picture, and the next one switches them on again (patches 0055 to 0057).

| A picture that does not change, no Wi-Fi | Power, in turns within one run |
| --- | --- |
| Display engine resting | 694 and 706 mW |
| Always on | 916 mW |

| Is the picture really still there? | Result |
| --- | --- |
| Resting on a white picture | 788 mW |
| Resting on a black one, before and after | 713 and 709 mW |
| 90 lines of text at growing distance, 0 to 0.5 s | no error, and at rest again afterwards |
| Asleep and awake again from rest | works |
| A camera looks at the screen, engine off right before and right after | the whole picture is there, clean text and colors |
| A finger opens another page while the engine rests | works |

White needs more than black on this kind of screen, so the panel goes on shining with everything behind it switched off. What one new picture costs is not measured yet.

A blinking text cursor is a new picture twice a second and kept everything awake. It stands still now.

One of our own scripts made this harder to find. It started to count right after the cable was cut off, and the battery gauge still answered with the charging current for up to ten seconds. That pulled the average down to 751 mW. `draw` waits and counts new readings only.

The 926 mW were not planned. The build had quietly lost two of its settings after an older source had been built in between. `build.sh` now stops when a setting does not arrive, and the start test looks for the sleep states. The 951 and 837 mW were measured without those two settings as well, both of them, so the difference stands.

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

## December 29, 2026: the microphones
The processor for sound, the chip behind it and the three microphones work. Power is of the whole phone, from its battery, without Wi-Fi and with a dark screen, 5 to 7 readings each.

| Test | Result |
| --- | --- |
| Sound processor never started | 717 to 788 mW |
| Started, nobody listens | 836 to 848 mW |
| Started and stopped again | **1389 to 1715 mW**, in seven tries and four ways to stop it |
| The sound chip and its bus taken away while the processor runs | no difference |
| From nothing to the first sound | 0.4 s |
| Quiet room, microphones 1, 3 and 4 | -47.5, -54.6 and -53 dB at the middle gain, and 1.5 dB for each step of it |
| Start screen killed while the microphone is on | the microphone is off 0.2 s later, when looked at first |
| Two naps, then the microphone | works |
| 18 sentences from recordings, as text | 17 word for word, 0.35 s of work for one second of speech, 184 MB |

So the processor starts when somebody speaks for the first time, and is not stopped any more. What takes the power after a stop is not known. A likely reason: nobody takes back what that processor had last asked the power controller for.

A mistake on the way: the memory mover of the sound bus was described with the register plan of a younger chip. The first access went to a place that does not exist, and the phone hung until its watchdog started it again.

## December 29, 2026: small programs
Somebody types what they need, and an AI at home writes a small program for it, see [the start screen](https://github.com/youngharold/bytesos/blob/main/docs/programs.md). Each step of a program runs in a locked room. These are measured on the phone.

| Test | Result |
| --- | --- |
| From the last letter to the program on the screen, with a model of 35 billion parameters on a computer at home | 15 to 60 s |
| One step of a program | about 1 ms |
| A program that never ends | stopped after 0.4 s |
| A program that takes all memory | stopped after 0.6 s |
| A program that has broken out of its language: files, network, other programs, rights | nothing works |
| Pressed, and half a second later the phone's work ends as before a restart | the press is kept |
| Pressed, and the start screen is killed | at most the last few seconds are lost |
| Drawing a page on which one digit has changed | 5 ms instead of 57, because only the changed squares are drawn and compared |
| Power with the first page on the screen | 0.85 to 0.91 W |
| Power with a program that stands still | 0.86 W |
| Power with a program that changes each second | 0.87 to 1.08 W |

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
