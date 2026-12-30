# Installing it
So far it has been installed on one phone (H1511, "Angler VN2"). Start it from memory first ([first start](first-boot.md)) and let it work for a while.

## What changes on the phone
| Area | What happens |
| --- | --- |
| `boot` | Replaced. Android does not start any more |
| `userdata` | Erased once. A small file system for settings, notes and crash logs takes its place |
| Everything else | Not touched. The running system locks all other areas against writing before it opens its own |

The start code stays as it is, so the fastboot menu is always there: hold power and volume down.

**The Wi-Fi key and the list of what it watches then stay on the phone.** Whoever has the phone can read them. The key opens the network, though it is not the password.

## Steps
1. Get Google's original software for the phone (`angler-opm7.181205.001`) and keep its `boot.img`. That is the way back.
2. With the phone in its fastboot menu: `tools/install.sh SERIAL out/second-shift.img erase-android-data`. It starts the image from memory first. Then it writes, restarts the phone, reads the area back and compares it.
3. Give it its settings: `your-password-command | tools/wifi-key.py "Network name" | tools/settings.sh private/watch.json`
4. `tools/phone-shell.py "reboot -f"`. From now on it goes to work by itself.

A newer version later: `tools/install.sh SERIAL IMAGE`. The phone may be at work meanwhile. Settings and notes stay.

## Without a cable
A newer start screen can also come over the Wi-Fi. It is off until the phone allows it: `start.json` needs `door`, the name of your home's key, and `"updates": true` ([how](https://github.com/youngharold/bytesos/blob/main/start/README.md#new-versions-without-a-cable)). Give it to the phone with `tools/settings.sh`. **Whoever has the key of your home can then run any program on the phone, with all rights.** The image has to be newer than this feature: install that once with the cable.

```sh
tools/over-air.sh ../bytesos/out/start ADDRESS KEY    # KEY, from /data/settings/door.name on the phone, only the first time
```

It sends the program, waits until nobody needs the screen, and says after some minutes whether the new one stays.

- **The image is not touched.** The new one lies in `/data/new` and runs from memory. The one in the image stays, and it runs whenever something is wrong with the new one: its sum, its age, the storage.
- **It has to prove itself at each beginning:** run well for five minutes, and the first time home has to look at it, which `tools/over-air.sh` does. After two beginnings without that the built-in one runs. A restart of the phone is a beginning, too.
- **A bad one goes by itself.** One that hangs is ended after 15 minutes at its beginning, and after ten later, so nobody has to come. It can take up to three quarters of an hour. Restarting the phone two or three times is faster.
- **It comes back only from home.** One that has never proved itself is not taken again. One that has is put aside, for example after two power cuts within five minutes, or when it has ended four times in a row within six hours each: start `tools/over-air.sh` again.
- **It does not lead to the fastboot menu.** That comes only after four bad starts of the phone in a row, and the third and the fourth one always have the built-in start screen.
- **A newer image wins.** After `tools/install.sh` an older one from the air is not used any more.
- **To get rid of it:** `rm -r /data/new; sync` in the phone's shell, then `reboot -f`.
- Kernel, watcher and everything else in the image still need the cable.

`tools/over-air-test.sh` tries all that with the real script. On a phone it has not run yet.

## When something goes wrong
- A crash or a hang starts the system again. The end of its log is kept, for the last eight starts, in `/data/logs`.
- Three starts in a row that crash within ten minutes: the fourth is a careful one. Only the screen, the battery and USB work, on one core, without Wi-Fi and watcher. The screen says so and has a button to start everything again, and after one to six hours the phone tries that by itself, unless it may still hang on a strange computer. When the careful one crashes, too, the next ends in the fastboot menu, where a computer can take over. If the phone was a [plug](https://github.com/youngharold/bytesos/blob/main/docs/plug.md) and nobody has said yet that it is off that computer, it switches itself off instead.
- It was a plug, was restarted, and its screen does not come: hold power and volume down for the fastboot menu, start an image from memory (`tools/phone-boot.sh SERIAL out/second-shift.img`), and in its shell: `storage; rm /data/plug/strange; sync`.
- It runs, but cannot reach the internet for an hour: it starts again, then after two, four and six hours. `touch /tmp/hands-off` stops that while you work on it.
- Battery at 48 °C: work, radio, screen and charging stop until it is down to 42 °C, then the phone starts again. At 55 °C it switches off.
- The storage takes no more writing: it works all the same, but keeps no notes, and a crash ends in the fastboot menu.
- Battery empty, because the power was gone for long: it switches off. Whether it switches itself on when the power returns has not been tried.

## Back to Android
```sh
fastboot flash boot boot.img
fastboot format:ext4 userdata
fastboot reboot
```
