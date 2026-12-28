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
