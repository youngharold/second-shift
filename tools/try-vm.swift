// Start a kernel and the test system in a small virtual machine on an Apple
// silicon Mac. It proves the kernel, the test system and its commands. It says
// nothing about the phone's own hardware.
// try-vm IMAGE RAMDISK SECONDS "kernel options" [command ...]
import Foundation
import Virtualization

let a = CommandLine.arguments
guard a.count >= 5, let limit = Double(a[3]) else { print("try-vm IMAGE RAMDISK SECONDS OPTIONS [command ...]"); exit(2) }
let boot = VZLinuxBootLoader(kernelURL: URL(fileURLWithPath: a[1]))
boot.initialRamdiskURL = URL(fileURLWithPath: a[2])
boot.commandLine = "console=hvc0 panic=5 maxcpus=1 " + a[4]
let input = Pipe()
let console = VZVirtioConsoleDeviceSerialPortConfiguration()
console.attachment = VZFileHandleSerialPortAttachment(fileHandleForReading: input.fileHandleForReading,
                                                      fileHandleForWriting: .standardOutput)
let c = VZVirtualMachineConfiguration()
c.bootLoader = boot
c.cpuCount = 4
c.memorySize = 1 << 30
c.serialPorts = [console]
// DISK=file adds a disk
if let d = ProcessInfo.processInfo.environment["DISK"], let f = try? VZDiskImageStorageDeviceAttachment(url: URL(fileURLWithPath: d), readOnly: false) {
    c.storageDevices = [VZVirtioBlockDeviceConfiguration(attachment: f)]
}
do { try c.validate() } catch { print("not valid: \(error)"); exit(1) }
let vm = VZVirtualMachine(configuration: c)
vm.start { r in if case .failure(let e) = r { print("did not start: \(e)"); exit(1) } }
var when = 5.0
for cmd in a.dropFirst(5) {
    DispatchQueue.main.asyncAfter(deadline: .now() + when) { input.fileHandleForWriting.write((cmd + "\n").data(using: .utf8)!) }
    when += 2
}
DispatchQueue.main.asyncAfter(deadline: .now() + limit) { print("\n[end of test]"); exit(0) }
Timer.scheduledTimer(withTimeInterval: 0.5, repeats: true) { _ in if vm.state == .stopped || vm.state == .error { print("\n[machine stopped]"); exit(0) } }
RunLoop.main.run()
