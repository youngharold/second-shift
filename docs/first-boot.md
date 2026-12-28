# First start on a phone
These steps worked on one phone (H1511, "Angler VN2") on December 28, 2026.

## Before
1. Save everything you want from the phone. Unlocking the bootloader **erases it**.
2. Look at the battery. If the back bulges or the screen lifts, stop. Do not use the phone.
3. In Android, open Developer options and turn on "OEM unlocking".
4. Have Google's original software for the phone ready, so there is a way back.

## Start
1. Start the phone in fastboot mode (hold power and volume down) and plug in the USB cable.
2. `fastboot flashing unlock`, and confirm on the phone. This is the step that erases it.
3. `tools/phone-boot.sh SERIAL out/second-shift.img`. This starts the kernel from memory. Nothing is written to the phone. `fastboot devices` shows the serial number.
4. `tools/phone-shell.py report` shows the state. Any other command works the same way.
5. `tools/phone-shell.py dmesg` prints the kernel log. **It contains your phone's serial number and network addresses.** Remove them before you share it.

## Stop
- `reboot -f` starts Android again, or this system, if it has been [installed](install.md).
- `to-menu` goes to the fastboot menu, without touching the buttons.

## Good to know
- 30 minutes after the last command the phone goes back to its fastboot menu. `touch /tmp/stay` prevents that, and `menu_after=SECONDS` on the kernel command line sets another time. So a kernel that runs but has lost its USB port does not strand the phone.
- `screen` starts the phone's screen. Without a USB cable it starts by itself after about a minute.
- `caretaker` watches the battery: at 48 °C or without readings it goes back to Android, and when the battery is empty it switches off. All charging limits stay as the phone's start code set them up, so stay near the phone the first few times.
- `power` shows speed, supply, heat and battery. `speed-test 384000 1555200` checks calculations at these speeds. `nap 20` sends the whole phone to sleep for 20 seconds; USB goes away meanwhile. `draw` measures what the phone uses, with the cable in: the charger ignores it meanwhile. `draw 10 "some command"` measures before and after a command. `sleep-test` checks that cores wake up in good order.
- After a crash the phone goes to its fastboot menu by itself within about 15 seconds, after a hang within 35 seconds to two minutes, depending on which of the three watchdogs notices it. It stays there. A start gets 60 seconds. Start the image again, and look in `/tmp/last-crash`.
- If a core does not start, the kernel refuses to start another one until the phone restarts.
- `tools/start-test.sh SERIAL out/second-shift.img 4` starts the image four times and checks all cores each time.
