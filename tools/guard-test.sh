#!/bin/sh
# Test caretaker's battery rules with made-up readings. A second counts as a
# minute. Runs in the builder: guard-test.sh PATH_TO_CARETAKER
c=$1; w=$(mktemp -d); bad=0
try() { # try NAME WANTED TEMP CAPACITY CURRENT STAY(y/n) SECONDS
    d=$w/$1; mkdir -p "$d/b"
    [ "$3" = - ] || echo "$3" >"$d/b/temp"; [ "$4" = - ] || echo "$4" >"$d/b/capacity"; echo "$5" >"$d/b/current_now"
    [ "$6" = n ] || touch "$d/stay"
    [ -z "${home:-}" ] || [ -n "${nodata:-}" ] || touch "$d/b/at-home"
    [ -z "${mv:-}" ] || { mkdir -p "$d/charger"; echo 1 >"$d/charger/online"; echo "${mv}000" >"$d/b/voltage_now"; }
    timeout "$7" "$c" test "$d/b" "$d/stay" >"$d/out"; r=$?
    if [ $r = "$2" ]; then echo "right: $1 ($(tail -1 "$d/out" | cut -d: -f2-))"; else echo "WRONG: $1 gave $r, wanted $2"; echo x >>"$w/bad"; fi
}
# 10 back to Android, 11 switched off, 12 to the menu, 124 still running when the time was over
try normal          124 330 100 0       y 40 &
try no-stay          12 330 100 0       n 40 &
menu_after=120 try short-time   12 330 100 0  n 8 &
menu_after=120 try short-stay  124 330 100 0  y 8 &
menu_after=junk try bad-time   124 330 100 0  n 8 &
try warm            124 479 80  0       y 8 &
try hot              10 495 80  500000  y 8 &
try empty            11 300 3   -200000 y 8 &
try empty-charging  124 300 3   900000  y 8 &
try nearly-dead      11 300 1   900000  y 8 &
try cold            124 -50 80  0       y 40 &
try cold-and-empty   11 -50 2   -100000 y 8 &
try no-temperature   10 -   80  0       y 40 &
try no-capacity      10 330 -   0       y 40 &
try nonsense         10 9999 80 0       y 40 &
home=1 try home-normal     124 330 80  0      y 8 &
home=1 try home-quiet       10 330 80  0      n 40 &
home=1 try home-hot        124 495 80  500000 y 8 &
home=1 try home-far-too-hot 11 560 80  500000 y 8 &
home=1 try home-empty       11 300 3   -200000 y 8 &
home=1 mv=3300 try home-empty-plugged  124 300 1 -100000 y 8 &
home=1 mv=3000 try home-critical        11 300 1  100000 y 8 &
home=1 nodata=1 try home-no-storage-hot     124 495 80 500000 y 8 &
home=1 nodata=1 try home-no-storage-burning  11 560 80 500000 y 8 &
home=1 nodata=1 try home-no-storage-quiet    12 330 80 0      n 40 &
mv=3300 try plugged-empty 11 300 1 -100000 y 8 &
try far-too-hot  10 560 80  500000  y 8 &
# At home: hot, then the charger is told to stop, then cool, then a new start
hot_home() {
    d=$w/hothome; mkdir -p "$d/b" "$d/charger"; echo 495 >"$d/b/temp"; echo 50 >"$d/b/capacity"; echo 0 >"$d/b/current_now"
    touch "$d/stay" "$d/b/at-home" "$d/b/at-work" "$d/charger/charge_behaviour"
    echo 3 >"$d/b/starts"
    home=1 timeout 30 "$c" test "$d/b" "$d/stay" >"$d/out" & p=$!
    sleep 4; rm "$d/b/at-work"; sleep 2; got=$(cat "$d/charger/charge_behaviour")
    [ "$got" = inhibit-charge ] || { echo "WRONG: hot at home, the charger was told '$got'"; echo x >>"$w/bad"; }
    echo 440 >"$d/b/temp"; sleep 4
    kill -0 $p 2>/dev/null || { echo "WRONG: did not wait until it was cool"; echo x >>"$w/bad"; }
    echo 410 >"$d/b/temp"
    wait $p; [ $? = 10 ] && echo "right: hot at home, rests, and starts again when it is cool" || { echo "WRONG: did not start again"; echo x >>"$w/bad"; }
    [ "$(cat "$d/b/starts")" = 0 ] || { echo "WRONG: a rest counts as a bad start"; echo x >>"$w/bad"; }
}
hot_home &
# What somebody has chosen on the screen
chosen() { # chosen WORD WANTED
    d=$w/chosen-$1; mkdir -p "$d/b"; echo 300 >"$d/b/temp"; echo 80 >"$d/b/capacity"; echo 0 >"$d/b/current_now"; echo 3 >"$d/b/starts"; touch "$d/stay"
    timeout 8 "$c" test "$d/b" "$d/stay" >"$d/out" & p=$!
    sleep 2; echo "$1" >"$d/b/please"
    wait $p; r=$?; [ $r = "$2" ] && echo "right: somebody wants $1 ($(tail -1 "$d/out" | cut -d: -f2-))" || { echo "WRONG: somebody wants $1, it gave $r"; echo x >>"$w/bad"; }
    [ ! -e "$d/b/please" ] || { echo "WRONG: the wish $1 is still there"; echo x >>"$w/bad"; }
    [ "$2" = 124 ] || [ "$(cat "$d/b/starts")" = 0 ] || { echo "WRONG: a wish counts as a bad start"; echo x >>"$w/bad"; }
}
chosen off 11 &
chosen again 10 &
chosen offline 124 &
# care: the battery's way through a day, and what the charger must be told
care() {
    d=$w/care; mkdir -p "$d/b" "$d/charger"; echo 300 >"$d/b/temp"; echo 0 >"$d/b/current_now"; touch "$d/stay" "$d/b/at-work" "$d/charger/charge_behaviour"
    c1=""; echo 100 >"$d/b/capacity"; timeout 50 "$c" test "$d/b" "$d/stay" >"$d/out" & sleep 1
    for step in 100:force-discharge 62:force-discharge 56:force-discharge 55:inhibit-charge 60:inhibit-charge \
                45:inhibit-charge 44:auto 54:auto 55:inhibit-charge 63:force-discharge 30:auto; do
        echo "${step%:*}" >"$d/b/capacity.new"; mv "$d/b/capacity.new" "$d/b/capacity"; sleep 2.2
        got=$(cat "$d/charger/charge_behaviour" 2>/dev/null)
        [ "$got" = "${step#*:}" ] || { echo "WRONG: at ${step%:*} percent the charger was told '$got'"; echo x >>"$w/bad"; }
    done
    # A gauge that is stuck at 100, while the voltage tells the truth
    for step in 4200000:force-discharge 3790000:inhibit-charge 3690000:auto 3750000:inhibit-charge; do
        echo 100 >"$d/b/capacity"; echo "${step%:*}" >"$d/b/voltage_now"; sleep 2.2
        got=$(cat "$d/charger/charge_behaviour")
        [ "$got" = "${step#*:}" ] || { echo "WRONG: at ${step%:*} uV and a stuck gauge the charger was told '$got'"; echo x >>"$w/bad"; }
    done
    echo 4000000 >"$d/b/voltage_now"
    rm "$d/b/at-work"; sleep 2.2; [ "$(cat "$d/charger/charge_behaviour")" = auto ] || { echo "WRONG: the charger was not given back"; echo x >>"$w/bad"; }
    echo untouched >"$d/charger/charge_behaviour"; echo 90 >"$d/b/capacity"; sleep 2.2
    [ "$(cat "$d/charger/charge_behaviour")" = untouched ] || { echo "WRONG: care without work"; echo x >>"$w/bad"; }
    echo "right: battery care went through its steps"
}
# The owner's own limit. Whatever makes no sense there means half
limit() {
    d=$w/limit; mkdir -p "$d/b" "$d/charger"; echo 300 >"$d/b/temp"; echo 0 >"$d/b/current_now"; echo 4000000 >"$d/b/voltage_now"
    echo 55 >"$d/b/capacity"; touch "$d/stay" "$d/b/at-work" "$d/charger/charge_behaviour"
    timeout 70 "$c" test "$d/b" "$d/stay" >"$d/out" & sleep 1
    for step in 60:inhibit-charge "70 full" 66:auto 69:auto 70:inhibit-charge 66:inhibit-charge 64:auto 73:force-discharge 70:inhibit-charge \
                "100 full" 96:auto 100:inhibit-charge "70 half" 71:force-discharge 55:inhibit-charge \
                "500 full" 60:inhibit-charge 63:force-discharge "full" 55:inhibit-charge "59 full" 44:auto 55:inhibit-charge; do
        case $step in *:*) ;; *) echo "$step" >"$d/b/battery-care"; continue ;; esac
        echo "${step%:*}" >"$d/b/capacity.new"; mv "$d/b/capacity.new" "$d/b/capacity"; sleep 2.2
        got=$(cat "$d/charger/charge_behaviour")
        [ "$got" = "${step#*:}" ] || { echo "WRONG: limit '$(cat "$d/b/battery-care" 2>/dev/null)', at ${step%:*} percent the charger was told '$got'"; echo x >>"$w/bad"; }
    done
    echo "right: the owner's own limit went through its steps"
}
# Two minutes count from the last word, not from the start
heard() {
    d=$w/heard; mkdir -p "$d/b"; echo 300 >"$d/b/temp"; echo 80 >"$d/b/capacity"; echo 0 >"$d/b/current_now"
    menu_after=360 timeout 25 "$c" test "$d/b" "$d/stay" >"$d/out" & p=$!
    for i in 1 2 3 4 5; do sleep 2; echo $i >/tmp/test-contact; done
    kill -0 $p 2>/dev/null || { echo "WRONG: left although somebody was talking"; echo x >>"$w/bad"; }
    wait $p; [ $? = 12 ] && echo "right: goes to the menu when it gets quiet" || { echo "WRONG: did not leave"; echo x >>"$w/bad"; }
}
stuck() {   # really empty, whatever the gauge says
    d=$w/stuck; mkdir -p "$d/b"; echo 300 >"$d/b/temp"; echo 100 >"$d/b/capacity"; echo -200000 >"$d/b/current_now"; echo 3350000 >"$d/b/voltage_now"
    timeout 30 "$c" test "$d/b" "$d/stay" >"$d/out"; r=$?
    [ $r = 11 ] && echo "right: empty by voltage, gauge stuck at 100" || { echo "WRONG: empty by voltage gave $r"; echo x >>"$w/bad"; }
}
care &
limit &
stuck &
wait; heard
[ ! -e "$w/bad" ] && echo "all rules work"
r=$?; rm -rf "$w"; exit $r
