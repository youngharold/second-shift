# SPDX-License-Identifier: GPL-2.0-only
# A whole computer on the cable of the virtual phone, see virtual.sh. It is a simulated one with a real
# BIOS, and its USB device is the one that the phone's kernel makes: drive, keyboard and network card
# in one. An old system on its disk starts when nobody presses a key.
#   python3 virtual-pc.py old|new|secure [alone] [usb1|usb3|slow] [small] [desk] [hub] [walk] [drowsy] [pulled|late] [again]
# "alone": the phone is only a drive until BytesOS runs, for a BIOS that takes nothing else
# "usb3": its socket is the newer kind (xHCI), as in most computers since about 2012
# "slow": the cable runs at the speed of USB 1.1, 12 Mbit/s. Many old BIOSes do that on every socket
# "usb1": the oldest socket as well (UHCI). Here that is much slower than a real one, a
#   quarter of an hour, so it ends when the phone and the computer have met
# "small": it has 512 MB of memory
# "desk": a keyboard, a mouse and a stick that could start as well are in its USB sockets, beside the phone
# "hub": the phone is in an old USB hub, as some keyboards and monitors have one. Only with "slow",
#   because the simulated hub is no faster than that
# "walk": somebody taps the maker on the phone first and switches the computer on 50 seconds later
# "drowsy": its BIOS takes the phone and then does not look at the keyboard for eight seconds. Not with "old"
# "pulled": the cable comes out while it loads, and is back after some seconds. Then somebody starts it anew
# "late": it comes out when BytesOS begins there, and nobody does anything but put it in again
# "again": at the end the phone is plugged in once more, now that the disk has BytesOS as well
import fcntl, glob, hashlib, os, random, re, select, socket, struct, subprocess, sys, threading, time
kind = sys.argv[1]; d = "/pc/work"; os.makedirs(d, exist_ok=True); began = time.time(); fails = 0
def say(*a, sep=" "): print(f"{time.time() - began:6.1f}", *a, sep=sep, flush=True)
def ok(good, *a):
    global fails; fails += not good; say("ok  " if good else "FAIL", *a); return good
read = lambda f: open(f).read().strip() if os.path.exists(f) else ""
phone = lambda *a: subprocess.run(a, capture_output=True, text=True, stdin=subprocess.DEVNULL).stdout.strip()

def tell(line):                                    # to the monitor of the simulator
    u = socket.socket(socket.AF_UNIX); u.settimeout(5); u.connect(f"{d}/monitor"); u.sendall(line.encode() + b"\n"); time.sleep(0.4)
    try: a = u.recv(65536).decode(errors="replace")
    except OSError: a = ""
    u.close(); return re.sub(r"\x1b\[[KD]", "", a).replace("(qemu) ", "")
def shot(n): tell(f"screendump {d}/shots/{n}.png -f png")

on = False
class Cable:                                       # what the phone's kernel offers goes into the computer
    def __init__(self): self.now, self.n = None, 0
    def look(self):
        found = None
        for i in glob.glob("/sys/bus/usb/devices/*/idProduct"):
            p = os.path.dirname(i)
            if read(i) == "0104" and read(p + "/idVendor") == "1d6b": found = (int(read(p + "/busnum")), int(read(p + "/devnum")))
        if found == self.now or found and not (on and found[1]): return   # it has no number while the computer resets it
        if found:
            self.n += 1; a = tell(f"device_add usb-host,guest-resets-all=on,id=cable{self.n},hostdevice=/dev/bus/usb/{found[0]:03d}/{found[1]:03d}" + (",bus=usb.0,port=8.2" if "hub" in sys.argv else ""))
            say(f"the cable: the phone is device {found[1]}", *re.findall("Error.*", a))
        else: say("the cable: nothing there"); tell(f"device_del cable{self.n}")
        self.now = found
    def watch(self):
        while True:
            try: self.look()
            except (OSError, ValueError) as e: say("the cable:", e)
            time.sleep(0.3)

s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
def card(name):
    t = open("/dev/net/tun", "r+b", buffering=0); fcntl.ioctl(t, 0x400454CA, struct.pack("16sH22x", name, 0x1002)); fcntl.ioctl(t, 0x400454CB, 1); t.close()
    fcntl.ioctl(s, 0x8914, struct.pack("16sH22x", name, 0x1043))
    for what, ip in (0x8916, "192.168.77.1"), (0x891C, "255.255.255.0"): fcntl.ioctl(s, what, struct.pack("16sH2x4s8x", name, socket.AF_INET, socket.inet_aton(ip)))

os.makedirs(f"{d}/shots", exist_ok=True); card(b"lan")
with open(f"{d}/sata", "wb") as f:                 # it writes a line and stands still, like any system that is not ours
    f.truncate(3 << 30); text = b"AN OLD SYSTEM STARTS HERE"
    f.write((b"\xfa\x31\xc0\x8e\xd8\xbe\x20\x7c\xac\x08\xc0\x74\x07\xb4\x0e\xcd\x10\xeb\xf5\x90\xf4\xeb\xfd".ljust(32, b"\0") + text).ljust(510, b"\0") + b"\x55\xaa")
a = "/usr/bin/qemu-system-x86_64 -S -accel tcg,thread=multi -smp 2 -m MEMORY -display none -vga std -nic none -boot menu=on,splash-time=4000".replace("MEMORY", "512" if "small" in sys.argv else "1536").split()
a += ["-device", next((d for w, d in (("usb1", "piix3-usb-uhci"), ("usb3", "qemu-xhci,p2=8,p3=8"), ("slow", "qemu-xhci,p2=8,p3=8")) if w in sys.argv), "usb-ehci") + ",id=usb"]
a += ["-machine", "q35" + (",smm=on" if kind == "secure" else ""), "-monitor", f"unix:{d}/monitor,server,nowait", "-serial", f"file:{d}/serial"]
if kind != "old":
    ms = ".ms" if kind == "secure" else ""; subprocess.run(["cp", f"/usr/share/OVMF/OVMF_VARS_4M{ms}.fd", f"{d}/vars"], check=True)
    a += ("-global driver=cfi.pflash01,property=secure,value=on ".split() if ms else []) + ["-drive", f"if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M{ms}.fd", "-drive", f"if=pflash,format=raw,file={d}/vars"]
a += f"-netdev tap,id=l,ifname=lan,script=no,downscript=no -device {'e1000' if kind == 'old' else 'e1000e'},netdev=l".split()
stick = lambda: hashlib.sha256(open(f"{d}/stick", "rb").read()).hexdigest() if "desk" in sys.argv else ""
if "desk" in sys.argv:                             # the monitor's keys come from this keyboard then
    with open(f"{d}/sata", "rb") as f, open(f"{d}/stick", "wb") as g: g.write(f.read(512).replace(b"AN OLD SYSTEM", b"SOMEBODYS KEY")); g.write(os.urandom(8 << 20)); g.truncate(64 << 20)
    a += f"-device usb-kbd,bus=usb.0 -device usb-mouse,bus=usb.0 -drive if=none,id=k,format=raw,file={d}/stick -device usb-storage,bus=usb.0,drive=k,serial=STICK1".split()
was = stick()
if "hub" in sys.argv: a += "-device usb-hub,bus=usb.0,port=8".split()
a += f"-drive if=none,id=s,format=raw,file={d}/sata -device ide-hd,drive=s,serial=TESTERS1,bootindex=1".split()

def screen():                                      # what stands there, while the BIOS writes letters and no picture
    m = re.findall(r"0x([0-9a-f]{4})\b", tell("xp /2000hx 0xb8000").split("\n", 1)[-1]); t = "".join(chr(int(x, 16) & 255) for x in m)
    return "\n".join(re.sub("[^ -~]", " ", t[n:n + 80]).rstrip() for n in range(0, len(t), 80))
def wait(what, most, every=0.5):
    end = time.time() + most
    while time.time() < end:
        r = what()
        if r: return r
        time.sleep(every)
    return None
mark = 0                                           # what the page said before that does not count any more
seen = lambda word: lambda: next((l for l in read("/tmp/seen")[mark:].splitlines() if word in l), None)
eye = None
def follow():
    global eye
    if eye: eye.kill(); eye.wait()
    eye = subprocess.Popen(["start.test", "-test.run", "^TestKeysForReal$"], env={**os.environ, "KEYS": "/"}, stdin=subprocess.PIPE, stdout=open("/tmp/seen", "w"), stderr=subprocess.STDOUT, text=True)
def tap(*what): eye.stdin.write(" ".join(what) + "\n"); eye.stdin.flush()       # as fast as somebody can
page = lambda: (read("/tmp/seen").splitlines() or [""])[-1]

def off():                                         # nobody is there yet, and the port of the phone sleeps, as when a real computer is off
    for i in glob.glob("/sys/bus/usb/devices/*/idProduct"):
        if read(i) != "0104": continue
        p = os.path.dirname(i)
        for x in glob.glob(p + "/*:*/driver/unbind"): open(x, "w").write(x.split("/")[-3])   # our own kernel wants its keys
        for k, v in ("autosuspend_delay_ms", "0"), ("control", "on"), ("control", "auto"): open(f"{p}/power/{k}", "w").write(v)
    return read((glob.glob("/sys/class/udc/*/device/gadget*/suspended") or [""])[0]) == "1"
def switch_on():                                   # now it is on the cable as well
    global on
    on = True; wait(lambda: cable.now, 10); tell("cont"); say("it is switched on")
    if "drowsy" in sys.argv:                       # it takes the phone, which is over in a moment: the kernel says so
        f = open(glob.glob("/sys/class/udc/*/state")[0]); f.read(); p = select.poll(); p.register(f, select.POLLPRI | select.POLLERR); n = 0
        while p.poll(200 if n else 20000): n += 1; f.seek(0); f.read()
        tell("stop"); ok(n, "its BIOS takes the phone"); time.sleep(8); say("     and does not look at the keyboard:", *heard(), page()[:180]); tell("cont")
phone("plug", "on", "3600"); wait(lambda: os.path.exists("/tmp/plug-on"), 40)
q = subprocess.Popen(a, stdout=open(f"{d}/qemu", "w"), stderr=subprocess.STDOUT); wait(lambda: os.path.exists(f"{d}/monitor"), 20)
cable = Cable(); cable.look(); threading.Thread(target=cable.watch, daemon=True).start()
ok(wait(off, 15), "the computer is off, and the phone's port sleeps")

heard = lambda: (read("/tmp/keys-heard").split() + ["", "0", "0", "0"])[:4]    # KEY PRESSED HEARD WAITS, see initramfs/keys
def letters(since):                                # what a newer BIOS writes, from its serial port
    b = open(f"{d}/serial", "rb").read()[since:].decode(errors="replace"); return [x.strip() for x in re.split(r"\x1b\[[0-9;?]*[A-Za-z]|[\r\n]", b) if x.strip(" -|/\\+>v^")]

def by_hand():
    tell("system_reset"); wait(lambda: "Press ESC" in screen(), 20, 0.1); tell("sendkey esc"); wait(lambda: "Select boot device" in screen(), 10); shot("menu")
    m = re.search(r"(\d)\. (USB.*BytesOS.*)", screen()); ok(m, "the phone stands in its menu:", m and m[2]); m and tell("sendkey " + m[1])
def by_phone(since=0):                             # this one hears the phone, and nobody touches the computer
    h = wait(seen("It takes my keys"), 25); ok(h, "it takes the keys of the phone, and the page has its own:", *heard())
    ok(wait(lambda: any("Boot Manager" in x for x in letters(since)), 20), "and it opens its settings"); time.sleep(3); shot("key"); size = os.path.getsize(f"{d}/serial")
    tap("Down", "Down", "Enter"); wait(lambda: any("BytesOS plug" in x for x in letters(size)), 15); time.sleep(1); shot("menu")
    m = [x for x in letters(size) if re.match(r"(UEFI|EFI) |BytesOS$", x)]; m = list(dict.fromkeys(m)); say("     its menu:", *m, sep=" | ")
    n = next((i for i, x in enumerate(m) if "BytesOS plug" in x), None); ok(n is not None, "the phone stands in its menu")
    tap(*["Down"] * (n or 0), "Enter")

# First the phone presses the key, as after a tap on the maker of the computer
alone = "alone" in sys.argv
if alone:
    phone("plug", "alone"); ok(wait(lambda: os.path.exists("/tmp/plug-alone"), 20), "the phone is only a drive"); time.sleep(1); wait(off, 15)
    follow(); switch_on()
else:                                              # on a board of ASUS it is Esc, and so it is here
    follow(); wait(seen("Tap its maker"), 20); tap("ASUS"); ok(wait(seen("I press its key"), 10), "somebody taps the maker on the phone")
    if "walk" in sys.argv: time.sleep(50); say("     the page:", page())
    switch_on()
if kind == "old" and alone:
    if ok(wait(lambda: "Press ESC" in screen(), 20, 0.1), "its BIOS begins"): tell("sendkey esc"); wait(lambda: "Select boot device" in screen(), 10); shot("menu")
    m = re.search(r"(\d)\. (USB.*BytesOS.*)", screen()); ok(m, "the phone stands in its menu:", m and m[2]); m and tell("sendkey " + m[1])
elif alone: say("     nothing else can start there")
elif kind == "old":
    r = wait(lambda: next((x for x in ("Select boot device", "AN OLD SYSTEM") if x in screen()), None), 30); shot("key"); say("     its screen says:", r)
    h = wait(seen("does not hear my keyboard"), 8); ok(h and r == "AN OLD SYSTEM", "it takes only our drive and no key, and the phone says so after", (h or "?").split()[0], "s:", *heard())
    by_hand()                                      # so somebody does it at the keyboard of the computer
else: by_phone()
late = "late" in sys.argv
if late or "pulled" in sys.argv:
    r = wait(seen("BytesOS runs there" if late else "it loads: "), 100); time.sleep(0 if late else 0.5 if "usb3" in sys.argv else 3); size = len(read("/tmp/seen")); port = glob.glob("/sys/bus/usb/devices/*-0:1.0/*-port1/disable")[0]
    state = lambda: " ".join(read(x) for x in glob.glob("/sys/class/udc/*/state") + glob.glob("/sys/class/udc/*/device/gadget.*/suspended"))
    says = lambda: (read("/tmp/seen")[size:].splitlines() or [page()])[-1][:330]
    def out(yes): open(port, "w").write("1" if yes else "0"); say("the cable is", "out" if yes else "back", "| the phone's port:", state())
    say("     the phone says:", page()[:120]); out(True)
    for n in (2, 6) if late else (2, 6, 26): time.sleep(n - (0, 2, 6)[(2, 6, 26).index(n)]); shot(f"out{n}"); say(f"     after {n} s, port {state()}:", says())
    say("     its screen:", " / ".join(x.strip() for x in screen().splitlines() if x.strip())[-300:])
    out(False); time.sleep(8); say("     port", state(), "| the phone says:", says()); shot("back")
    say("     its screen:", " / ".join(x.strip() for x in screen().splitlines() if x.strip())[-300:])
    if not late:
        size = os.path.getsize(f"{d}/serial"); say("somebody starts it anew"); mark = len(read("/tmp/seen"))
        tap("Once_more"); r = wait(seen("I press its key"), 5) or kind == "old"; ok(r, "the phone presses its key again"); r or say("     it said:", read("/tmp/seen")[mark:][-900:], *heard(), read("/tmp/plug.log")[-200:])
        if kind == "old": by_hand()
        else: tell("system_reset"); by_phone(size)
r = late or wait(seen("BytesOS runs there and wakes"), 1100 if "usb1" in sys.argv else 240 if "slow" in sys.argv else 150); ok(r, "the phone says:", r); ok(not os.path.exists("/tmp/keys.pid"), "and presses nothing any more"); shot("runs"); r or say(read("/tmp/seen")[-2500:])
n = int(read("/tmp/port-count") or 0); ok(n >= 3, "the phone heard each time that the BIOS and BytesOS took it anew:", n)
if alone: ok(wait(lambda: not os.path.exists("/tmp/plug-alone"), 60), "the phone is everything again, by itself")
c = read("/tmp/plug-on"); say("     plug:", *read("/tmp/plug.log").splitlines())
eye.kill(); eye.wait()
def talk(): return subprocess.Popen(["start.test", "-test.run", "^TestRealCopy$", "-test.v", "-test.timeout", "20m"], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, env={**os.environ, "CARD": read("/tmp/plug-on"), "DRIVE": "/data/plug/plug.img", "OBEYS": ""})
p = talk()
def until(word):
    while l := p.stdout.readline():
        if l.startswith(word): return l.split()
        if not l.startswith("==="): say("     phone:", l.rstrip())
    shot("ended"); ok(False, "the phone ended before", word); say(read("/tmp/plug.log")); q.kill(); sys.exit(1)
def do(line, word): p.stdin.write(line + "\n"); p.stdin.flush(); return until(word)
def look(want, most, last=None):
    end = time.time() + most
    while True:
        g = do("look", "IT")
        if g[1] == want and last in (None, g[-1]) or time.time() > end: return g
        time.sleep(1)
g = until("DISK"); ok(g[1].startswith("sda"), "the phone knows its disks over the cable:", *g[1:]); shot("met")
if "usb1" in sys.argv: p.kill(); q.kill(); say("PASS" if not fails else "NOT PASSED"); sys.exit(fails > 0)
g = do("copy sda", "COPIED"); ok(g[-2:] == ["plug", "off"], "the phone has put BytesOS there:", *g[1:]); shot("copied")
g = look("here", 40); ok(g[1] == "here", "it answers in the house:", *g[1:])
at = time.time(); phone("plug", "off"); say("     the phone is taken off"); g = look("here", 200, "proof")
ok(g[1] == "here" and g[-1] == "proof", f"it has started from its own disk, {time.time() - at:.0f} s later:", *g[1:]); shot("alone")
if "again" in sys.argv:                            # both drives have the same number now, and the phone's has to win
    p.kill(); p.wait(); phone("plug", "on", "3600"); wait(lambda: os.path.exists("/tmp/plug-on") and cable.n, 40); time.sleep(4); shot("plugged"); say("     the phone is plugged in again")
    p = talk(); threading.Timer(25, p.kill).start(); say("     while it runs from its own disk, it says to the phone:", next((l.strip() for l in p.stdout if l.startswith("DISK")), "nothing")); p.kill(); p.wait()
    follow(); wait(seen("Tap its maker"), 20); say("     its page:", page()); tap("ASUS"); wait(seen("I press its key"), 10); size = os.path.getsize(f"{d}/serial") if kind != "old" else 0
    if kind == "old": by_hand()
    else: tell("system_reset"); by_phone(size)
    r = wait(seen("BytesOS runs there and"), 150); ok(r, "the phone says:", r); r or say(read("/tmp/seen")[-2500:]); shot("again")
    eye.kill(); eye.wait(); p = talk(); g = until("DISK"); ok(g[1].startswith("sda") and "BytesOS" in g, "it has started from the phone, which knows what is on the disk:", *g[1:]); shot("met2")
if was: ok(stick() == was, "nothing on the stick beside it was changed")
say("     plug:", *read("/tmp/plug.log").splitlines()); e = read(f"{d}/qemu"); e and say("     simulator:", e[-600:]); p.kill(); q.kill(); say("PASS" if not fails else "NOT PASSED"); sys.exit(fails > 0)
