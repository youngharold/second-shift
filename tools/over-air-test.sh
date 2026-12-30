#!/bin/sh
# over-air-test.sh   Does job-start use a start screen from home when it is good, and go back to the
# built-in one whenever it is not, without a person? About 40 s. The scripts are the real ones, with
# the busybox of the phone. The start screens are pretended. /data is a real small file system from
# which nothing can be run, as on the phone.
#   rules    job-start alone, with a pretended clock: all that can be wrong
#   others   at-home and job-start together, with a pretended caretaker, fifty times as fast. Each
#            ends with a start screen that runs, and never in the fastboot menu
cd "$(dirname "$0")/.." || exit 1
all="rules hangs holds takes-down later-hangs power-cuts bad-before careful plug-early blocked long-guard"
if [ "${1:-}" != inside ]; then
    out=$(mktemp -d); trap 'rm -rf "$out"' EXIT; bad=0
    for one in ${*:-$all}; do
        docker run --rm --pull never --network none --cpus 1 --cap-add SYS_ADMIN --security-opt apparmor=unconfined -v "$PWD":/s:ro \
            "${BUILDER:-second-shift-builder:1}" busybox sh /s/tools/over-air-test.sh inside "$one" >"$out/$one" 2>&1 && echo ok >"$out/$one.ok" &
    done
    wait
    for one in ${*:-$all}; do cat "$out/$one"; [ -e "$out/$one.ok" ] || { echo "WRONG: $one"; bad=1; }; done
    [ $bad = 0 ] && echo "all right" || { echo "NOT right"; exit 1; }
    exit
fi
[ $$ = 1 ] || { echo "only in a container of its own"; exit 1; } # power_off ends everything

mkdir -p /t /data; box=$(readlink -f /proc/$$/exe)
for c in $(busybox --list) busybox; do ln -sf "$box" "/t/$c"; done
rm -f /t/sleep /t/sync /t/killall /t/reboot /t/poweroff /t/devmem
printf '#!/t/sh\nexit 0\n' | tee /t/screen /t/storage /t/devmem >/t/go-to-work
echo 'touch /tmp/at-work /tmp/went' >>/t/go-to-work; sed -i 2d /t/go-to-work
printf '#!/t/sh\necho "watcher draws" >>/tmp/ran\n' >/t/killall
for c in to-menu reboot poweroff; do printf '#!/t/sh\necho %s >>/ends; exec /t/busybox sleep 1000\n' $c >/t/$c; done
# This busybox takes its own programs first, wherever PATH leads. So these get their names in full
for f in job-start at-home keep-log; do
    sed 's#^export PATH=/bin#export PATH=/t#; s#^\#!/bin/sh#\#!/t/sh#; s#/bin/start#/t/start#g; s#/dev/kmsg#/tmp/kmsg#
        s#/proc/uptime#/tmp/uptime#; s#/sys/module/panel[a-z0-9_]*#/t#; s#/sys/class/graphics/fb0#/t#
        s#\(^ *\|[;&|{(] *\|while \|then \|do \|exec \)\(sleep\|sync\|killall\|reboot\|poweroff\|devmem\) *\([^ ;&|=]\)#\1/t/\2 \3#g
        s#\(^ *\|[;&|{(] *\)sync\( *[;&|]\| *$\)#\1/t/sync\2#g' "/s/initramfs/$f" >"/t/$f"
done
chmod +x /t/screen /t/storage /t/devmem /t/go-to-work /t/killall /t/to-menu /t/reboot /t/poweroff /t/job-start /t/at-home /t/keep-log
export PATH=/t
failed=0
wrong() { echo "WRONG: $*"; failed=1; }
sum() { sha256sum "$1" | cut -c1-64; }
builtin() { program built-in "$1" "$2" >/t/start; chmod +x /t/start; }
from_home() { # NAME BUILT HOW   as the start screen puts it there
    mkdir -p /data/new; program "$1" "$2" "$3" >/data/new/start; s=$(sum /data/new/start); echo "$s $2" >/data/new/start.sum
    rm -rf /data/new/start.tries /data/new/start.aside
}
has() { [ "$(cat "$2" 2>/dev/null)" = "$3" ] || wrong "$1: $2 is '$(cat "$2" 2>/dev/null)' and not '$3'"; }
none() { for f; do [ ! -e "$f" ] || wrong "there is $f"; done; }

if [ "$2" = rules ]; then
printf '#!/t/sh\ncase "$1" in 86400) echo "nothing" >>/tmp/ran ;; 900|60|5) exec /t/busybox sleep 30 ;; 0.2) exec /t/busybox sleep 0.02 ;; esac\n' >/t/sleep
counts='#!/t/sh\n[ $# = 0 ] || echo x >>/tmp/writes; exec /t/busybox sync "$@"\n'; printf "$counts" >/t/sync
chmod +x /t/sleep /t/sync

# program NAME BUILT HOW   a start screen that says who it is and does what HOW says
program() {
    cat <<E2
#!/t/sh
[ "\$1" != -built ] || { [ "$2" = none ] && exit 2; echo $2; exit 0; }
[ "\$1 \$2" = "-config /tmp/start.json" ] || exit 1
echo "$1" >>/tmp/ran
now=\$(cut -d. -f1 /tmp/uptime); pass() { echo "\$((now + \$1)).00 1.00" >/tmp/uptime; }
how=\$(cat /tmp/how-$1 2>/dev/null || echo $3)
case \$how in
good|long) pass 400; [ \$how = good ] || pass 30000; [ -z "\$FROM_HOME" ] || { echo "\$FROM_HOME" >/data/new/start.good; echo "\$FROM_HOME 0" >/data/new/start.tries; } ;;
crash) pass 2; exit 2 ;;
while) pass 200 ;;
hang) pass 100000; kill -9 \$(cat /tmp/job) ;; # a person starts the phone again
over) pass 130; touch /tmp/start-over ;;
esac
E2
}
restart() { rm -rf /tmp/*; echo "10.00 1.00" >/tmp/uptime; touch /tmp/at-work; echo '{}' >/tmp/start.json; } # of the phone
fresh() { # another phone
    umount /data 2>/dev/null; mount -t tmpfs -o size=128k,noexec,nosuid,nodev tmpfs /data || exit 1
    restart; builtin 1766000000 good
}
begins() { # HOW OFTEN   caretaker starts it again whenever it ends
    : >/tmp/ran
    for i in $(seq "$1"); do
        { setsid sh -c 'echo $$ >/tmp/job; exec /t/job-start'; kill -9 "-$(cat /tmp/job)"; } 2>&1 | grep -v -e '^Killed$' -e 'No such process' >/tmp/said
        [ ! -s /tmp/said ] || wrong "it says $(cat /tmp/said)"
    done
}
is() { # WHAT RAN...
    what=$1; shift; got=$(tr '\n' ',' </tmp/ran)
    [ "$got" = "$*" ] && echo "right: $what" || wrong "$what: $got and not $*"
}

fresh; begins 2; is "nothing from home" built-in,built-in,; none /data/new /tmp/air /tmp/writes
from_home new 1767000000 good
echo crash >/tmp/how-new; begins 1; is "a new one is tried" new,; has "it counts" /data/new/start.tries "$s 1"
rm /tmp/how-new; begins 1; is "a good one is used" new,; has "it is proved" /data/new/start.tries "$s 0"
: >/tmp/writes; echo long >/tmp/how-new; begins 4; is "and stays" new,new,new,new,
[ "$(wc -l </tmp/writes)" = 4 ] || wrong "job-start writes $(wc -l </tmp/writes) times for four beginnings"
restart; begins 1; is "also after a restart of the phone" new,
restart; begins 5; is "proves itself and ends some minutes later, each time" new,new,new,new,built-in,; has "it is put aside" /data/new/start.aside "$s"; none /data/new/start.bad /tmp/no-start
rm /data/new/start.aside; begins 1; is "home gives it again" new,
builtin 1767000001 good; begins 2; is "a newer image has come, and the one from home is not used" built-in,built-in,; none /tmp/air
builtin 1767000000 good; begins 1; is "the same one in the image" built-in,
builtin none good; begins 1; is "a built-in one that does not say how old it is" built-in,

fresh; from_home new 1767000000 crash
begins 4; is "crashes at once, twice" new,new,built-in,built-in,; none /tmp/no-start /tmp/air /data/new/start.aside
has "it is marked" /data/new/start.bad "$s"
restart; begins 1; is "also after a restart" built-in,
for n in $(seq 21); do from_home "newer$n" 1767000005 crash; begins 3 >/dev/null; [ $n != 2 ] || second=$s; done
[ "$(wc -l </data/new/start.bad)" = 20 ] && [ "$(head -1 /data/new/start.bad)" = "$second" ] && [ "$(tail -1 /data/new/start.bad)" = "$s" ] || wrong "not the last twenty: $(wc -l </data/new/start.bad)"
from_home newer10 1767000005 crash; begins 1; is "one of the twenty bad ones comes again" built-in,
from_home newer 1767000005 good; begins 2; is "the next one gets its chance" newer,newer,

fresh; from_home new 1767000000 while; begins 3; is "ends after three minutes, twice" new,new,built-in,; none /tmp/no-start

fresh; from_home new 1767000000 hang
for n in 1 2; do restart; begins 1; is "hangs, start $n of the phone" new,; has "it counts" /data/new/start.tries "$s $n"; done
restart; begins 2; is "after two restarts the old one is back" built-in,built-in,; has "it is marked" /data/new/start.bad "$s"

fresh; from_home new 1767000000 hang; restart; begins 1
restart; echo good >/tmp/how-new; begins 1; is "hangs once and then runs well" new,
restart; begins 1; restart; echo good >/tmp/how-new; begins 1; is "a restart now and then says nothing about it" new,
restart; begins 1; restart; begins 1; is "but it has to prove itself each time" new,
restart; begins 2; is "after the second one without that it is put aside" built-in,built-in,; none /data/new/start.bad; has "it was good once" /data/new/start.aside "$s"
restart; begins 1; is "and stays there" built-in,
from_home new 1767000000 hang; restart; echo good >/tmp/how-new; begins 1; is "home gives it again" new,
echo crash >/tmp/how-new; begins 3; is "two crashes later" new,new,built-in,; none /tmp/no-start /data/new/start.bad

fresh; from_home new 1767000000 good; l0=$(cat /data/new/start.sum); cp /data/new/start /tmp/whole
echo "# x" >>/data/new/start; begins 1; is "damaged" built-in,; none /data/new/start.bad /data/new/start.tries /tmp/air
head -c 300 /tmp/whole >/data/new/start; begins 1; is "only half of it" built-in,
: >/data/new/start; begins 1; is "empty" built-in,
rm /data/new/start; begins 1; is "only its sum" built-in,
cp /tmp/whole /data/new/start; rm /data/new/start.sum; begins 1; is "without its sum" built-in,
for l in "" "$s" "$s soon" "$s 99999999999999999999999" "short 1767000000" '$(reboot) 1767000000' "* 1767000000"; do
    echo "$l" >/data/new/start.sum; begins 1; is "a sum that is none: $(echo "$l" | cut -c1-12)" built-in,
done
printf '%s' "$l0" >/data/new/start.sum; begins 1; is "half a line" built-in,
echo "$l0" >/data/new/start.sum; begins 1; is "whole again" new,
rm /data/new/start.tries; mkdir /data/new/start.tries; begins 1; is "a folder in the place of the count" built-in,

for how in "not proved" proved; do
    fresh; from_home new 1767000000 while; [ "$how" = "not proved" ] || echo "$s" >/data/new/start.good
    mount -o remount,ro /data; begins 2; is "a storage that takes no writing, $how" built-in,built-in,
    mount -o remount,rw /data; begins 1; is "and when it does again" new,
    fresh; from_home new 1767000000 while; [ "$how" = "not proved" ] || echo "$s" >/data/new/start.good
    head -c 1000000 /dev/zero >/data/fill 2>/dev/null; begins 2; is "a full one, $how" built-in,built-in,; none /data/new/start.tries.new
    rm /data/fill; begins 1; is "and with room again" new,
done
fresh; from_home new 1767000000 crash; begins 2
printf '#!/t/sh\n[ "$1" != /data/new/start.bad.new ] || exit 1\n' >/t/sync # it fills up at the worst moment
begins 2; is "bad, and that cannot be written down" built-in,built-in,; none /data/new/start.bad /data/new/start.bad.new
printf "$counts" >/t/sync; restart; begins 1; is "nor does a restart help it" built-in,; has "it is marked now" /data/new/start.bad "$s"

fresh; builtin 1766000000 over; from_home new 1767000000 over; echo "$s 0" >/data/new/start.tries
begins 1; is "an end on purpose" new,; none /tmp/start-over
rm -r /data/new; begins 5; is "is no failure of the built-in one" built-in,built-in,built-in,built-in,built-in,; none /tmp/no-start

fresh; builtin 1766000000 crash; begins 4; is "the built-in one crashes: the watcher draws, as before" built-in,built-in,built-in,"watcher draws",nothing,
fresh; builtin 1766000000 crash; from_home new 1767000000 crash; begins 6
is "both crash: each has its own chances" new,new,built-in,built-in,built-in,"watcher draws",nothing,
fresh; builtin 1766000000 crash; from_home new 1767000000 crash; touch /tmp/plug-off; begins 7
is "after a restart as a plug it goes on, because it is the only way back" new,new,built-in,built-in,built-in,built-in,built-in,; none /tmp/no-start
exit $failed
fi

# ---- the whole phone. A minute takes a bit more than a second
printf '#!/t/sh\n[ "$1" != 0.2 ] || exec /t/busybox sleep 0.004\nn=$(($1 %% 50 * 2)); [ $n -gt 9 ] || n=0$n; exec /t/busybox sleep "$(($1 / 50)).$n"\n' >/t/sleep
printf '#!/t/sh\n[ ! -e /slow ] || /t/busybox sleep 0.11\n[ $# = 0 ] || [ ! -e /blocked ] || exec /t/busybox sleep 1000\nexec /t/busybox sync "$@"\n' >/t/sync
chmod +x /t/sleep /t/sync
export GUARD=${GUARD:-500} home=1 # seconds. On the phone it is 900

# A start screen that runs says so in /tmp/on-screen. Written down as start/overair.go of BytesOS does it
program() {
    cat <<E2
#!/t/sh
[ "\$1" != -built ] || { echo $2; exit 0; }
echo "$1" >>/ran; how=\$(cat /how-$1 2>/dev/null || echo $3)
case \$how in
hangs) echo "touch screen found"; exec /t/sleep 1000000 ;;
holds) echo "I listen"; /t/sleep 1000000 & exit 2 ;; # what it has started still has its output
esac
echo "$1 \$\$" >/tmp/on-screen
[ -z "\$FROM_HOME" ] || {
    /t/sleep 300; echo "\$FROM_HOME" >/tmp/start-lives
    echo "\$FROM_HOME" >/data/new/start.good; echo "\$FROM_HOME 0" >/data/new/start.tries; echo "$1" >/tmp/proved
}
exec /t/sleep 1000000
E2
}
caretaker() { # as in caretaker.c: a session for each job, and what it had started goes with it
    while :; do
        setsid /t/job-start >>/tmp/console 2>&1 & p=$!
        wait $p; kill -9 -$p 2>/dev/null; /t/busybox sleep 0.2
    done
}
power_on() { rm -rf /tmp/*; mkdir -p /tmp/watch; touch /tmp/setup-done; echo "1.0 1.0" >/tmp/uptime; setsid /t/at-home 2>/dev/null & caretaker 2>/dev/null & }
power_off() { kill -9 -1; wait 2>/dev/null; } # everybody but this one
shows() { # NAME SECONDS...   which one is on the screen, at the latest then
    i=0
    while [ $i -lt $(($2 / 10)) ]; do
        read -r who p 2>/dev/null </tmp/on-screen && [ "$who" = "$1" ] && kill -0 "$p" 2>/dev/null && return 0
        /t/busybox sleep 0.2; i=$((i + 1))
    done
    wrong "$1 does not run after $2 s: $(cat /tmp/on-screen 2>/dev/null), begun: $(tr '\n' ' ' </ran). $(cat /tmp/start.log 2>/dev/null)"
}
proves() { i=0; until [ -e /tmp/proved ] || [ $i -ge 100 ]; do /t/busybox sleep 0.2; i=$((i + 1)); done; [ -e /tmp/proved ] || wrong "it does not prove itself"; }
ran() { got=$(tr '\n' ' ' </ran); [ "$got" = "$* " ] || wrong "begun: $got and not $*"; }

mount -t tmpfs -o size=512k,noexec,nosuid,nodev tmpfs /data; mkdir -p /data/settings; echo '{}' >/data/settings/start.json
: >/ran; : >/ends; builtin 1766000000 good
from_home new 1767000000 good # given, and nobody has said "use"
case $2 in
hangs) # at its very first beginning, and nobody is there
    echo hangs >/how-new; power_on; shows built-in 1500; ran new new built-in; has "it is bad" /data/new/start.bad "$s"
    grep -q "hangs, so I end it" /tmp/start.log || wrong "it does not say why"
    /t/sleep 700; ran new new built-in; has "a good start of the phone" /data/starts 0 ;;
holds) # it crashes, and a program that it has started still holds its output. That is seen at once
    echo holds >/how-new; power_on; shows built-in 300; ran new new built-in; has "it is bad" /data/new/start.bad "$s"
    grep -q "I listen" /tmp/start.log && grep -q "the start screen ended" /tmp/start.log || wrong "its last words are lost" ;;
takes-down) # each time the whole phone starts again
    for i in 1 2; do power_on; shows new 200; power_off; done
    power_on; shows built-in 200; ran new new built-in; has "it is bad" /data/new/start.bad "$s"
    /t/sleep 700; has "a good start of the phone" /data/starts 0 ;;
later-hangs) # it has proved itself, and at a later beginning it hangs
    power_on; shows new 200; proves; power_off
    echo hangs >/how-new; power_on; shows built-in 1500; ran new new new built-in
    has "it was good once" /data/new/start.aside "$s"; none /data/new/start.bad
    power_off; power_on; shows built-in 200; ran new new new built-in built-in; power_off
    rm /how-new; from_home new 1767000000 good; power_on; shows new 200 ;; # home gives it again
power-cuts) # two within five minutes, with a good one
    power_on; shows new 200; proves; /t/sleep 400; power_off
    for i in 1 2; do power_on; shows new 200; power_off; done
    power_on; shows built-in 200; none /data/new/start.bad; has "it is put aside" /data/new/start.aside "$s"
    /t/sleep 700; has "a good start of the phone" /data/starts 0; ran new new new built-in ;;
bad-before) # the phone started badly before, and the new one takes the whole phone down
    echo 1 >/data/starts
    power_on; shows new 200; power_off
    power_on; shows built-in 200; /t/sleep 700; has "a good start of the phone" /data/starts 0; power_off
    power_on; shows new 200; power_off; power_on; shows built-in 200; ran new built-in new built-in; has "it is bad" /data/new/start.bad "$s" ;;
careful) # three bad starts: the fourth has only the most important things, and the menu comes after that
    echo 3 >/data/starts; power_on; shows built-in 200; [ -e /tmp/careful ] || wrong "it is not careful"; none /tmp/went
    power_off; power_on; /t/sleep 60; has "to the menu" /ends to-menu; power_off; : >/ends
    echo 3 >/data/starts; power_on; shows built-in 200; /t/sleep 700; has "a good start of the phone" /data/starts 0
    : >/ran; read -r _ p </tmp/on-screen; kill "$p"; /t/sleep 100; shows built-in 100; ran built-in
    for i in 1 2; do read -r _ p </tmp/on-screen; kill "$p"; /t/sleep 100; done; none /tmp/at-work /tmp/no-start # now status-screen draws
    power_off; power_on; shows new 200; none /tmp/careful; [ -e /tmp/went ] || wrong "it does not go to work" ;;
plug-early) # as bad-before, but it was a plug: then it begins before at-home has counted, on a slow storage
    echo 1 >/data/starts; touch /slow
    plugged() { power_on; until [ -e /tmp/storage-seen ]; do /t/busybox sleep 0.01; done; touch /tmp/plug-off; }
    plugged; shows new 300; power_off
    plugged; shows built-in 300; /t/sleep 700; has "a good start of the phone" /data/starts 0; ran new built-in ;;
blocked) # the storage never answers when something is to be written for good
    touch /blocked; power_on; shows built-in 300; ran built-in
    grep -q "storage does not answer" /tmp/start.log || wrong "it does not say why" ;;
long-guard) # the guard of one that has ended is no danger for the next, nor for one that has proved itself
    echo holds >/how-new; power_on; until [ -s /ran ]; do /t/busybox sleep 0.05; done; rm /how-new
    shows new 200; read -r _ p </tmp/on-screen; proves; /t/sleep 700
    shows new 10; [ "$(cat /tmp/on-screen)" = "new $p" ] || wrong "it was ended"; ran new new ;;
esac
[ ! -s /ends ] || wrong "the phone went elsewhere: $(cat /ends)"
[ $failed = 1 ] || echo "right: $2"
exit $failed
