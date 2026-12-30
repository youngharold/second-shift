// SPDX-License-Identifier: GPL-2.0-only
// Start a kernel in a virtual machine of this Mac, and show its console.
//   virtual KERNEL INITRAMFS DISK[,DISK...] SECONDS [WORD...]     the words go to the kernel
import Foundation
import Virtualization

let a = CommandLine.arguments
guard a.count > 4, let most = Double(a[4]) else { print("virtual KERNEL INITRAMFS DISK SECONDS [WORD...]"); exit(2) }
let boot = VZLinuxBootLoader(kernelURL: URL(fileURLWithPath: a[1]))
boot.initialRamdiskURL = URL(fileURLWithPath: a[2])
boot.commandLine = (["console=hvc0", "panic=1"] + a.dropFirst(5)).joined(separator: " ")
let c = VZVirtualMachineConfiguration()
c.bootLoader = boot
let more = { (name: String, usual: Int) in Int(ProcessInfo.processInfo.environment[name] ?? "") ?? usual }
c.cpuCount = more("CORES", 4)
c.memorySize = UInt64(more("MEMORY_GB", 3)) << 30 // like the phone
let console = VZVirtioConsoleDeviceSerialPortConfiguration()
console.attachment = VZFileHandleSerialPortAttachment(fileHandleForReading: nil, fileHandleForWriting: FileHandle.standardOutput)
c.serialPorts = [console]
c.entropyDevices = [VZVirtioEntropyDeviceConfiguration()]

final class Ends: NSObject, VZVirtualMachineDelegate {
    func guestDidStop(_ m: VZVirtualMachine) { exit(0) }
    func virtualMachine(_ m: VZVirtualMachine, didStopWithError e: Error) { print("it stopped: \(e)"); exit(1) }
}
let ends = Ends()
do {
    c.storageDevices = try a[3].split(separator: ",").map {
        VZVirtioBlockDeviceConfiguration(attachment: try VZDiskImageStorageDeviceAttachment(url: URL(fileURLWithPath: String($0)), readOnly: false))
    }
    try c.validate()
} catch { print("this cannot be started: \(error)"); exit(1) }
let machine = VZVirtualMachine(configuration: c)
machine.delegate = ends
machine.start { if case .failure(let e) = $0 { print("it does not start: \(e)"); exit(1) } }
DispatchQueue.main.asyncAfter(deadline: .now() + most) { print("\nTIME IS UP"); exit(3) }
RunLoop.main.run()
