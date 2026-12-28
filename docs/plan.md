# Plan
One step at a time. Each step ends with a measurement, see [results](results.md).

1. **Start.** Done.
2. **Four cores, heat sensors, speed control.** Done.
3. **Battery.** Done: it is read, and at work it is kept between 45 and 62 %. All limits stay as the phone's start code sets them, charging can only be made less.
4. **Wi-Fi and the job.** Done: the phone watches machines and websites.
5. **Power.** A third less so far, idle and at work. The four cores can also switch off the cache they share. That saves another 20 mW, and stays off by default until it has run for longer.
   Next: let the whole phone sleep between two rounds. The clock in the power chip wakes it, and the panel keeps its picture by itself. First in the kernel's test mode, where every part goes to sleep and comes back while a core stays awake to end the test.
6. **Staying.** Start by itself from the phone's storage, so that it survives a restart without a computer.
7. **Nightlight.** The own small system runs. Next: touch, and brightness that follows the light in the room.
8. **Later.** A board for community messages that need an answer, and tests of real web pages on slow hardware.

## Rules for the hardware
- Voltages come from the phone's own original files, never from a similar phone.
- A new kernel starts from memory first. It is written to the phone only after it has run for a while.
- No change to charging without a hard limit on voltage, current and heat.
