# First start on a phone
Nobody has done this yet with this kernel. The steps below are the plan.

## Before
1. Save everything you want from the phone. Unlocking the bootloader **erases it**.
2. Look at the battery. If the back bulges or the screen lifts, stop. Do not use the phone.
3. In Android, open Developer options and turn on "OEM unlocking".
4. Have Google's original software for the phone ready, so there is a way back.

## Start one core
1. Start the phone in fastboot mode (hold power and volume down) and plug in the USB cable.
2. `fastboot flashing unlock`, and confirm on the phone. This is the step that erases it.
3. `fastboot boot out/second-shift.img`. This starts the kernel from memory. Nothing is written to the phone.
4. Open the USB serial shell that appears on the computer.
5. Run `report`, then save the output of `dmesg`.
6. Run `reboot -f` once. It must bring back Android before anything else is tried.

## Start more cores
1. Start the image again and run `wake-core 1`. Save `dmesg`, also when it works.
2. If the core does not come up, restart the phone before the next try. The kernel refuses to start another core until then.
3. Then `wake-core 2` and `wake-core 3`.

## Good to know
- After 30 minutes the test system restarts the phone. `touch /tmp/stay` prevents that.
- `screen` starts the phone's screen. Without a USB cable it starts by itself after about a minute.
- Linux does not watch the battery yet. Stay with the phone while it runs and is on the cable.
- After a crash, hold volume down so the phone goes to fastboot and not to Android. Start the image again, and look in `/tmp/last-crash`.
