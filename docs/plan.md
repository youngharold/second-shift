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
