# Results
Measured on one phone: Nexus 6P, model H1511, 64 GB ("Angler VN2"), bootloader angler-03.84.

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
- Two DMA engines do not start (`f9904000`, `f9944000`, error -22), and one I2C bus misses its DMA channel because of that.
- A core that has been started cannot be switched off again.
- Clocks and power domains that nobody uses stay on, so this is not efficient yet. Power use has not been measured.
- The processor speed is what the phone's start code left. It has not been measured.
