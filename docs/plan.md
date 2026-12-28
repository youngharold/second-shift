# Plan
One step at a time. Each step ends with a measurement, see [results](results.md).

1. **Start.** Done.
2. **Four cores, heat sensors, speed control.** Done.
3. **Battery.** Reading works. Charging is still left to what the phone's start code has set up. A charge limit comes later, because the battery is old and always plugged in.
4. **Wi-Fi and the job.** Done: the phone watches machines and websites.
5. **Power.** Measure it on battery. Then switch off clocks and power domains that nobody uses, let idle cores sleep deeper, and measure again.
6. **Staying.** Start by itself from the phone's storage, so that it survives a restart without a computer.
7. **Later.** A board for community messages that need an answer, and tests of real web pages on slow hardware.

## Rules for the hardware
- Voltages come from the phone's own original files, never from a similar phone.
- A new kernel starts from memory first. It is written to the phone only after it has run for a while.
- No change to charging without a hard limit on voltage, current and heat.
