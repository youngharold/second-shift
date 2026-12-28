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

## A system to touch
This part has a home of its own now: [BytesOS](https://github.com/youngharold/bytesos), an operating system for AI agents on local models. Its [roadmap](https://github.com/youngharold/bytesos/blob/main/docs/roadmap.md) has the order. This phone is its first device, and this repository stays the place for what belongs to the phone alone: kernel, battery care, Wi-Fi, start and recovery.

For the phone that means:
- **Touch and graphics:** the kernel here finds the touch screen and starts the graphics chip. Fingers on it are not tested yet.
- **The watcher does not depend on the start screen.** It keeps running underneath, so a start screen that crashes cannot stop it.
- **Off the cable:** the care rules hold the battery at about half. To carry the phone around it needs a fuller one, a battery sign, the power button and a screen that goes dark. Charging stays gentler than what the maker set.
- **Low power comes first.** The start screen draws only what has changed, asks for everything at the same moment as the watcher, and sleeps in between.

