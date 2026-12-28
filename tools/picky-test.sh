#!/bin/sh
# What plug does with a computer that sees the phone and does not take it.
#   docker run --rm -v "$PWD":/s:ro busybox sh /s/tools/picky-test.sh
# The files of USB are pretended, the program is the real one. Nobody waits for
# real minutes: its clock and its sleep run six times as fast.
set -u
mkdir -p /t/bin /t/sys/class/udc/usb /t/data/plug /t/net/ipv4/conf/plug0 /t/net/ipv6/conf/plug0; cd /t
c=/t/sys/kernel/config/usb_gadget
mkdir -p $c/ss $c/plug/functions/mass_storage.0/lun.0 $c/plug-alone/functions/mass_storage.0/lun.0 $c/plug/functions/ncm.0
echo usb >$c/ss/UDC; echo "not attached" >sys/class/udc/usb/state; : >$c/plug/UDC; : >$c/plug-alone/UDC
echo drive >data/plug/plug.img; (cd data/plug; sha256sum plug.img >plug.sha256); echo 7 >data/total
ln -s busybox /bin/truncate 2>/dev/null; stub() { printf '#!/bin/sh\n%s\n' "$2" >/t/bin/$1; chmod +x /t/bin/$1; }
stub keys '[ "$1" != function ] || mkdir -p $2'; stub ip :; stub pidof 'echo 1'
stub sleep 'exec /bin/busybox usleep $(($1 * 1000000 / 6))'
# The kernel names the card when USB is switched on, and "all" of a file is one write
sed -e 's#/proc/sys/net#/t/net#g; s#/sys/class#/t/sys/class#g; s#/sys/kernel/config#/t/sys/kernel/config#g; s#/data/#/t/data/#g; s#export PATH=/bin#export PATH=/t/bin:/bin#' \
    -e 's#^now() .*#now() { t=$(cut -d" " -f1 /proc/uptime); echo $((${t%.*} * 6 + 6 * 1${t\#*.} / 100 - 6)); }#' \
    -e 's#^put() .*#. /t/put#; s#put "plug%d"#put plug0#; s#setsid "$0"#setsid sh "$0"#' /s/initramfs/plug >/t/plug
# The kernel refuses to change a drive with something in it, and sometimes USB fails
cat >/t/put <<'E'
put() {
    case $2 in
    */lun.0/ro|*/lun.0/removable) [ -z "$(cat ${2%/*}/file 2>/dev/null)" ] || { bad=1; return; } ;;
    */plug/UDC) [ ! -e /t/usb-fails ] || { rm /t/usb-fails; bad=1; return; } ;;
    esac
    echo "$1" >"$2" || bad=1
}
E
state() { echo "$1" >/t/sys/class/udc/usb/state; }
wait() { /bin/busybox usleep $(($1 * 1000000 / 6)); }
is() { # WANT WHAT
    if [ -e /tmp/plug-alone ]; then now=alone; elif [ -e /tmp/plug-on ]; then now=all; else now=off; fi
    u="$(cat $c/plug/UDC)/$(cat $c/plug-alone/UDC)"
    case $1 in all) w=usb/ ;; alone) w=/usb ;; off) w=/ ;; esac
    [ "$now $u" = "$1 $w" ] && echo "right: $2" || { echo "WRONG: $2: $now, USB $u"; bad=1; }
}
bad=0
sh /t/plug on >/dev/null; wait 9;                    is all "it begins as everything"
state configured; wait 20;                           is all "a computer that takes it all is left alone"
state "not attached"; wait 20;                       is all "switched off and on again, nothing changes"
state addressed; wait 5; state default; wait 1;      is all "five seconds of hesitation are normal"
state configured; wait 3; state addressed; wait 16;  is alone "a picky one gets only the drive"
state configured; wait 12;                           is alone "which stays while the BIOS reads it"
: >$c/plug-alone/functions/mass_storage.0/lun.0/file; wait 4
is all "ejected: BytesOS runs, everything comes back"
state configured; wait 20;                           is all "and stays"
state "not attached"; wait 16;                       is alone "it remembers the picky one when that restarts"
sh /t/plug all >/dev/null; wait 5;                   is all "asked for everything"
state "not attached"; wait 16;                       is all "and it has forgotten the picky one"
sh /t/plug alone >/dev/null; wait 5;                 is alone "asked to be only a drive"
sh /t/plug all >/dev/null; wait 5;                   is all "everything"
sh /t/plug alone >/dev/null; wait 5;                 is alone "and only a drive a second time"
sh /t/plug alone >/dev/null; wait 5;                 is alone "asked twice"
touch /t/usb-fails; sh /t/plug all >/dev/null; wait 10; is all "USB fails once and comes back"
state configured; : >$c/plug/functions/mass_storage.0/lun.0/file; wait 6
[ -z "$(cat $c/plug/functions/mass_storage.0/lun.0/file)" ] && echo "right: what the computer ejected stays out while it runs" || { echo "WRONG: the drive is back at once"; bad=1; }
state "not attached"; wait 8
[ -n "$(cat $c/plug/functions/mass_storage.0/lun.0/file)" ] && echo "right: and is back for its next start" || { echo "WRONG: the drive stays empty"; bad=1; }
state addressed; wait 16; : >$c/plug-alone/functions/mass_storage.0/lun.0/file; wait 4; state configured; wait 4
mkdir -p /t/sys/class/udc/usb/device/gadget.0; echo 1 >/t/sys/class/udc/usb/device/gadget.0/suspended; wait 16
is alone "switched off, but its port still gives power"
[ "$(wc -c </t/data/plug/drive.img)" = 1073741824 ] && [ "$(head -c 6 /t/data/plug/drive.img)" = drive ] || { echo "WRONG: the drive is not 1 GB"; bad=1; }
[ "$(cat $c/plug-alone/functions/mass_storage.0/lun.0/ro)" = 1 ] || { echo "WRONG: the drive can be written"; bad=1; }
sh /t/plug off >/dev/null; wait 8;                   is off "stopped, and nothing is left on USB"
[ -z "$(cat $c/ss/UDC)" ] && [ -e /tmp/plug-off ] || { echo "WRONG: its own shell is back while it may still be on that computer"; bad=1; }
sh /t/plug home >/dev/null; wait 6
[ "$(cat $c/ss/UDC)" = usb ] && [ ! -e /t/data/plug/strange ] && echo "right: home again" || { echo "WRONG: not home"; bad=1; }
[ $bad = 0 ] || cat /tmp/plug.log
exit $bad
