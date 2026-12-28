# Plan
One step at a time. Each step ends with a measurement, see [results](results.md).

1. **Start.** Done.
2. **Four cores, heat sensors, speed control.** Done.
3. **Battery.** Done: it is read, and at work it is kept between 45 and 62 %. All limits stay as the phone's start code sets them, charging can only be made less.
4. **Wi-Fi and the job.** Done: the phone watches machines and websites.
5. **Power.** A third less so far, idle and at work. The whole phone can sleep on 0.27 W, and its clock wakes it (`nap`).
   Before the main supply may go any lower in sleep, the storage controller must give up its clock there too (`sdhci-msm` only does so at run time).
   Next: let it nap between two rounds, with the picture left on the panel, which can hold it by itself. Later: the main supplies and the main clock of the chip never go off, because nobody tells the power manager (RPM) that the processors are asleep.
6. **Staying.** Done: it starts from the phone's own storage, goes to work without being told, and comes back after a crash.
7. **Nightlight.** The own small system runs. Next: touch, and brightness that follows the light in the room.
8. **Later.** A board for community messages that need an answer, and tests of real web pages on slow hardware.

## Rules for the hardware
- Voltages come from the phone's own original files, never from a similar phone.
- A new kernel starts from memory first. It is written to the phone only after it has run for a while.
- No change to charging without a hard limit on voltage, current and heat.

## A desktop to touch

Planned, nothing of it is built yet. The phone lies on its side and is a small Linux computer that anyone can use.

It becomes a Linux system of its own, not an existing one put on a phone. The kernel, the first program, the battery care and the watcher are there already. New are a start screen with widgets, made for a finger and for a battery, and a system area that is only read, so that switching it off at any moment does no harm. What others have done well for years is taken from them: the graphics driver, the base of the window manager, the browser.

- **By finger:** a tap is a click, a long touch is the right button, two fingers scroll, and a keyboard comes up on the screen. The first candidate underneath is labwc, a small window manager that can treat touch as a mouse.
- **The watcher is a window in it, but does not depend on it.** It keeps running underneath, so a desktop that crashes or uses up the memory cannot stop it. Whoever uses the desktop cannot read the Wi-Fi key or the watch list.
- **A screen for a server or a rack:** a status page or the desktop of another machine, full screen, over Wi-Fi. The first one is a home server with Unraid: disks, temperatures, containers. It only shows, so the phone needs no password for the server.
- **A second or third display:** the other computer must make an extra screen and send it. How smooth that is on four small cores has to be measured.
- **Works with Windows, macOS and Linux.** It speaks what these already understand: web pages, remote desktop (RDP and VNC) and SSH. So it can show and control a computer without anything new on that computer, where the computer allows it. Only the extra display needs a small helper there, one for each of the three.
- **A helper to ask.** "Is the server all right?", "show me the other computer", "lights off". The model runs on a computer at home, not in this phone, which is too small for a good one. It can only do what its owner has allowed, and asks before anything that cannot be undone. Without that computer everything else still works. Typing comes first, because the microphone has not been tried on this kernel. A very small model on the phone itself, for simple commands, is an experiment for later.
- **Not only on phones.** The idea is one place for AI agents that work across all of a person's machines. On a phone it is the whole system. On Windows, macOS and Linux it is a program next to everything else, with the same start screen and the same helper. An agent does what it was given: look, report, or act after a yes. Every step is written down where its owner can read it. The phone comes first, because there it can be tried without risk to anybody's computer.
- **For other old phones too:** the desktop, the watcher and the server screen know nothing about this phone. What belongs to one model (kernel, battery limits, screen size, start area) stays in its own place, so that somebody with another phone only has to replace that part. Each model still needs its own working kernel first.
- **Low power is a main goal, not a last step.** Nothing runs in the background that nobody asked for. Widgets are not small programs that each keep themselves awake: one program asks for all of them together, in the same moment as the watcher, and draws only what has changed. The phone sleeps whenever nobody touches it. Each version is measured on the phone, and a part that costs more than it is worth goes out again.
- **Off the cable:** pick it up and walk around the house with it. That needs a battery sign, the power button to wake it, a screen that goes dark soon after nobody touches it, and a fuller battery than the care rules allow today. They hold it at about half, which is right for a phone that never leaves its cable. The limits in the phone itself stay as they are.
- **Widgets:** small tiles for one thing each, such as the watcher, a server, the clock or the weather. A tile is a small file that says what to ask and how to show it, so others can write their own.
- **Smart home, later:** tiles that switch something. That needs a login on the phone, so first a lock with a PIN, and a login that may only do what the tiles show.
- **A website of its own:** downloads, a guide for each phone that works, and the measured progress.
- **To find out first:** touch and the graphics chip on this kernel, the memory a browser leaves free, the power it takes, and a screen that switches off when nobody uses it, because this kind of panel wears out.
