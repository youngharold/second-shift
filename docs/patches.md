# Patches
They go on top of Linux 7.4 and the 20 patches of [angler-mainline](https://github.com/theshubhamp/angler-mainline). `tools/get-source.sh` applies all of them.

| Patch | By | What it does |
| --- | --- | --- |
| [0001](../patches/0001-arm64-dts-qcom-angler-Match-the-Angler-VN2-board.patch) | this project | arm64: dts: qcom: angler: Match the Angler VN2 board |
| [0002](../patches/0002-firmware-qcom-scm-Set-the-start-address-of-64-bit-co.patch) | this project | firmware: qcom: scm: Set the start address of 64-bit cores |
| [0003](../patches/0003-arm64-Start-the-MSM8994-Cortex-A53-cores-without-PSC.patch) | this project | arm64: Start the MSM8994 Cortex-A53 cores without PSCI |
| [0004](../patches/0004-arm64-dts-qcom-angler-Use-the-four-small-cores.patch) | this project | arm64: dts: qcom: angler: Use the four small cores |
| [0005](../patches/0005-dt-bindings-nvmem-qcom-qfprom-Add-MSM8994-compatible.patch) | davigamer987 | dt-bindings: nvmem: qcom,qfprom: Add MSM8994 compatible |
| [0006](../patches/0006-dt-bindings-clock-Add-Qualcomm-MSM8994-CPU-clock-con.patch) | davigamer987 | dt-bindings: clock: Add Qualcomm MSM8994 CPU clock controller |
| [0007](../patches/0007-clk-qcom-Add-MSM8994-CPU-clock-controller-driver.patch) | davigamer987 | clk: qcom: Add MSM8994 CPU clock controller driver |
| [0008](../patches/0008-arm64-dts-qcom-msm8994-Add-CPU-clock-controller.patch) | davigamer987 | arm64: dts: qcom: msm8994: Add CPU clock controller |
| [0009](../patches/0009-clk-qcom-clk-cpu-8994-Keep-the-cluster-awake-while-s.patch) | davigamer987 | clk: qcom: clk-cpu-8994: Keep the cluster awake while switching rates |
| [0010](../patches/0010-clk-qcom-clk-cpu-8994-Switch-the-Cortex-A57-memory-a.patch) | davigamer987 | clk: qcom: clk-cpu-8994: Switch the Cortex-A57 memory accelerator |
| [0011](../patches/0011-power-supply-Add-pmi8994-fuelgague.patch) | sonic011gamer | power/supply: Add pmi8994 fuelgague |
| [0012](../patches/0012-power-supply-qcom-pmi8994-fg-Report-signed-current_n.patch) | davigamer987 | power: supply: qcom-pmi8994-fg: Report signed current_now |
| [0013](../patches/0013-power-supply-qcom-pmi8994-fg-Bias-the-battery-thermi.patch) | davigamer987 | power: supply: qcom-pmi8994-fg: Bias the battery thermistor like vendor |
| [0014](../patches/0014-dt-bindings-thermal-qcom-tsens-Add-MSM8994-compatibl.patch) | davigamer987 | dt-bindings: thermal: qcom-tsens: Add MSM8994 compatible |
| [0015](../patches/0015-thermal-drivers-qcom-tsens-Add-MSM8994-support.patch) | davigamer987 | thermal/drivers/qcom/tsens: Add MSM8994 support |
| [0016](../patches/0016-arm64-dts-qcom-msm8994-Add-QFPROM-and-TSENS.patch) | davigamer987 | arm64: dts: qcom: msm8994: Add QFPROM and TSENS |
| [0017](../patches/0017-clk-qcom-clk-cpu-8994-Leave-a-cluster-without-CPUs-a.patch) | this project | clk: qcom: clk-cpu-8994: Leave a cluster without CPUs alone |
| [0018](../patches/0018-power-supply-qcom-pmi8994-fg-Add-a-read-only-mode.patch) | this project | power: supply: qcom-pmi8994-fg: Add a read-only mode |
| [0019](../patches/0019-arm64-dts-qcom-msm8994-Fix-the-BLSP1-I2C5-DMA-contro.patch) | davigamer987 | arm64: dts: qcom: msm8994: Fix the BLSP1 I2C5 DMA controller |
| [0020](../patches/0020-arm64-dts-qcom-pmi8994-Add-the-fuel-gauge.patch) | this project | arm64: dts: qcom: pmi8994: Add the fuel gauge |
| [0021](../patches/0021-arm64-dts-qcom-angler-Add-speed-steps-heat-zones-and.patch) | this project | arm64: dts: qcom: angler: Add speed steps, heat zones and the battery |
| [0022](../patches/0022-arm64-dts-qcom-msm8994-Fix-the-version-of-the-BLSP-B.patch) | davigamer987 | arm64: dts: qcom: msm8994: Fix the version of the BLSP BAMs |
| [0023](../patches/0023-power-supply-qcom-pmi8994-fg-Do-not-register-a-therm.patch) | this project | power: supply: qcom-pmi8994-fg: Do not register a thermal zone |
| [0024](../patches/0024-power-supply-qcom-pmi8994-fg-Do-not-report-old-readi.patch) | this project | power: supply: qcom-pmi8994-fg: Do not report old readings for ever |
| [0025](../patches/0025-soc-qcom-Bring-the-Nexus-6P-back-from-a-start-that-f.patch) | this project | soc: qcom: Bring the Nexus 6P back from a start that failed |
| [0026](../patches/0026-power-supply-Add-a-driver-to-hold-back-the-PMI8994-c.patch) | this project | power: supply: Add a driver to hold back the PMI8994 charger |
| [0027](../patches/0027-soc-qcom-Add-a-module-to-change-RPM-clock-requests-b.patch) | this project | soc: qcom: Add a module to change RPM clock requests by hand |
| [0028](../patches/0028-interconnect-qcom-msm8994-Add-the-cores-USB-PCIe-and.patch) | this project | interconnect: qcom: msm8994: Add the cores, USB, PCIe and three more buses |
| [0029](../patches/0029-arm64-dts-qcom-angler-Match-memory-and-bus-speed-to-.patch) | this project | arm64: dts: qcom: angler: Match memory and bus speed to the work |
| [0030](../patches/0030-clk-qcom-clk-smd-rpm-Drop-the-handoff-votes-of-unuse.patch) | davigamer987 | clk: qcom: clk-smd-rpm: Drop the handoff votes of unused clocks |
| [0031](../patches/0031-clk-qcom-clk-smd-rpm-Switch-off-crypto-engines-and-I.patch) | this project | clk: qcom: clk-smd-rpm: Switch off crypto engines and IPA if unused |
| [0032](../patches/0032-arm64-dts-qcom-angler-Name-the-reference-clock-of-th.patch) | this project | arm64: dts: qcom: angler: Name the reference clock of the USB PHY |
| [0033](../patches/0033-firmware-qcom-scm-Set-the-wake-up-address-of-a-core-.patch) | this project | firmware: qcom: scm: Set the wake-up address of a core without PSCI |
| [0034](../patches/0034-cpuidle-Add-idle-states-for-the-Cortex-A53-cores-of-.patch) | this project | cpuidle: Add idle states for the Cortex-A53 cores of the MSM8994 |
| [0035](../patches/0035-arm64-dts-qcom-angler-Switch-off-the-supply-of-the-b.patch) | this project | arm64: dts: qcom: angler: Switch off the supply of the big cores |
| [0036](../patches/0036-drm-msm-mdp5-Ask-for-fast-memory-only-while-the-disp.patch) | this project | drm/msm/mdp5: Ask for fast memory only while the display is on |
| [0037](../patches/0037-cpufreq-Bring-the-speed-down-after-a-burst-of-work.patch) | this project | cpufreq: Bring the speed down after a burst of work |
| [0038](../patches/0038-power-supply-pmi8994-fg-Ask-for-access-once-per-read.patch) | this project | power: supply: pmi8994-fg: Ask for access once per reading |
| [0039](../patches/0039-wifi-brcmfmac-Make-the-power-save-timeout-adjustable.patch) | this project | wifi: brcmfmac: Make the power save timeout adjustable |
| [0040](../patches/0040-cpuidle-msm8994-Let-the-last-core-send-the-L2-cache-.patch) | this project | cpuidle: msm8994: Let the last core send the L2 cache to sleep |
| [0041](../patches/0041-rpmsg-qcom_smd-Keep-the-interrupt-on-during-suspend.patch) | this project | rpmsg: qcom_smd: Keep the interrupt on during suspend |
| [0042](../patches/0042-clk-qcom-gcc-msm8994-Add-the-reset-of-the-USB-2-PHY.patch) | this project | clk: qcom: gcc-msm8994: Add the reset of the USB 2 PHY |
| [0043](../patches/0043-usb-dwc3-qcom-legacy-Bring-the-PHY-of-MSM8994-back-a.patch) | this project | usb: dwc3: qcom-legacy: Bring the PHY of MSM8994 back after suspend |
| [0044](../patches/0044-arm64-dts-qcom-angler-Give-USB-the-reset-of-its-PHY.patch) | this project | arm64: dts: qcom: angler: Give USB the reset of its PHY |
| [0045](../patches/0045-soc-qcom-Add-power-log-to-measure-during-suspend.patch) | this project | soc: qcom: Add power-log, to measure during suspend |
| [0046](../patches/0046-arm64-dts-qcom-angler-Suspend-at-the-lowest-speed.patch) | this project | arm64: dts: qcom: angler: Suspend at the lowest speed |
| [0047](../patches/0047-drm-msm-mdp5-Assign-the-pipes-anew-after-suspend.patch) | this project | drm/msm/mdp5: Assign the pipes anew after suspend |
| [0048](../patches/0048-drm-msm-mdp5-Switch-off-the-clocks-during-system-sle.patch) | this project | drm/msm/mdp5: Switch off the clocks during system sleep |
| [0049](../patches/0049-drm-msm-mdss-Give-up-the-performance-level-during-sy.patch) | this project | drm/msm: mdss: Give up the performance level during system sleep |
| [0050](../patches/0050-arm64-dts-qcom-angler-Let-VDD_CX-follow-what-is-need.patch) | this project | arm64: dts: qcom: angler: Let VDD_CX follow what is needed |
| [0051](../patches/0051-watchdog-qcom-Let-it-run-on-during-suspend-if-asked-.patch) | this project | watchdog: qcom: Let it run on during suspend if asked to |
| [0052](../patches/0052-soc-qcom-Add-a-module-that-hangs-on-purpose-while-fa.patch) | this project | soc: qcom: Add a module that hangs on purpose while falling asleep |
| [0053](../patches/0053-watchdog-pm8916-Let-it-run-on-during-suspend-and-res.patch) | this project | watchdog: pm8916: Let it run on during suspend, and reset warm |
| [0054](../patches/0054-arm64-dts-qcom-angler-Add-the-watchdog-of-the-power-.patch) | this project | arm64: dts: qcom: angler: Add the watchdog of the power chip |
| [0055](../patches/0055-drm-msm-dsi-Stop-the-error-work-before-the-link-lose.patch) | this project | drm/msm/dsi: Stop the error work before the link loses power |
| [0056](../patches/0056-drm-panel-samsung-s6e3ha3-angler-Switching-off-alway.patch) | this project | drm/panel: samsung-s6e3ha3-angler: Switching off always succeeds |
| [0057](../patches/0057-drm-msm-mdp5-Switch-everything-up-to-the-panel-off-b.patch) | this project | drm/msm/mdp5: Switch everything up to the panel off between two pictures |
| [0058](../patches/0058-arm64-dts-qcom-msm8994-Add-the-SPI-side-of-BLSP1-QUP.patch) | this project | arm64: dts: qcom: msm8994: Add the SPI side of BLSP1 QUP5 |
| [0059](../patches/0059-arm64-dts-qcom-angler-Add-the-sensor-hub.patch) | this project | arm64: dts: qcom: angler: Add the sensor hub |
| [0060](../patches/0060-arm64-dts-qcom-angler-Add-the-audio-processor-and-it.patch) | this project | arm64: dts: qcom: angler: Add the audio processor and its bus |
| [0061](../patches/0061-arm64-dts-qcom-angler-Name-the-sound-chip-on-its-bus.patch) | this project | arm64: dts: qcom: angler: Name the sound chip on its bus |
| [0062](../patches/0062-qdsp6-remoteproc-Add-msm8994-compatible-and-required.patch) | sonic011gamer | qdsp6/remoteproc: Add msm8994 compatible and required code for ADSP |
| [0063](../patches/0063-codecs-Add-WCD9330-codec.patch) | sonic011gamer | codecs: Add WCD9330 codec. |
| [0064](../patches/0064-sound-soc-Add-SoC-Machine-driver-for-MSM8994-boards.patch) | sonic011gamer | sound/soc: Add SoC Machine driver for MSM8994 boards |
| [0065](../patches/0065-ASoC-codecs-wcd9330-Set-CHIP_CTL-and-sense-the-trim-.patch) | davigamer987 | ASoC: codecs: wcd9330: Set CHIP_CTL and sense the trim fuses at probe |
| [0066](../patches/0066-ASoC-codecs-wcd9330-Add-class-AB-headphone-amplifier.patch) | davigamer987 | ASoC: codecs: wcd9330: Add class AB headphone amplifiers |
| [0067](../patches/0067-ASoC-codecs-wcd9330-Connect-the-RX-ports-once-the-in.patch) | davigamer987 | ASoC: codecs: wcd9330: Connect the RX ports once the interpolators run |
| [0068](../patches/0068-ASoC-codecs-wcd9330-Add-the-earpiece.patch) | davigamer987 | ASoC: codecs: wcd9330: Add the earpiece |
| [0069](../patches/0069-ASoC-qcom-msm8994-Power-the-back-ends-down-without-d.patch) | davigamer987 | ASoC: qcom: msm8994: Power the back ends down without delay |
| [0070](../patches/0070-ASoC-codecs-wcd9330-Add-the-microphones.patch) | davigamer987 | ASoC: codecs: wcd9330: Add the microphones |
| [0071](../patches/0071-ASoC-codecs-wcd9330-Fix-the-range-of-the-RX-digital-.patch) | davigamer987 | ASoC: codecs: wcd9330: Fix the range of the RX digital volumes |
| [0072](../patches/0072-ASoC-qcom-msm8994-Use-one-channel-on-the-SLIMbus-cap.patch) | davigamer987 | ASoC: qcom: msm8994: Use one channel on the SLIMbus capture back end |
| [0073](../patches/0073-ASoC-qdsp6-q6asm-dai-Grant-the-shared-heap-once-per-.patch) | davigamer987 | ASoC: qdsp6: q6asm-dai: Grant the shared heap once per boot |
| [0074](../patches/0074-ASoC-codecs-wcd9330-Stop-reporting-to-the-jack-when-.patch) | davigamer987 | ASoC: codecs: wcd9330: Stop reporting to the jack when the card goes |
| [0075](../patches/0075-ASoC-codecs-wcd9330-Follow-the-SLIMbus-going-down-an.patch) | davigamer987 | ASoC: codecs: wcd9330: Follow the SLIMbus going down and up |
| [0076](../patches/0076-ASoC-codecs-wcd9330-Add-the-SLIM-TX8-capture-path.patch) | davigamer987 | ASoC: codecs: wcd9330: Add the SLIM TX8 capture path |
| [0077](../patches/0077-ASoC-codecs-wcd9330-Program-the-digital-volumes-as-s.patch) | davigamer987 | ASoC: codecs: wcd9330: Program the digital volumes as signed gains |
| [0078](../patches/0078-ASoC-codecs-wcd9330-Add-the-IIR-filters.patch) | davigamer987 | ASoC: codecs: wcd9330: Add the IIR filters |
| [0079](../patches/0079-firmware-qcom-scm-Let-the-audio-processor-use-a-piec.patch) | sonic011gamer | firmware: qcom: scm: Let the audio processor use a piece of memory |
| [0080](../patches/0080-ASoC-codecs-wcd9330-Add-the-first-microphone-input.patch) | this project | ASoC: codecs: wcd9330: Add the first microphone input |
| [0081](../patches/0081-arm64-dts-qcom-angler-Describe-the-sound-chip-and-it.patch) | this project | arm64: dts: qcom: angler: Describe the sound chip and its microphones |
| [0082](../patches/0082-ASoC-qcom-msm8994-Make-a-new-jack-each-time-the-card.patch) | davigamer987 | ASoC: qcom: msm8994: Make a new jack each time the card binds |
| [0083](../patches/0083-ASoC-qcom-msm8994-Let-userspace-pick-1-or-2-SLIMBUS_.patch) | davigamer987 | ASoC: qcom: msm8994: Let userspace pick 1 or 2 SLIMBUS_0_TX channels |
