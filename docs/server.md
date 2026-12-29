# A screen for your server
An old phone beside the server shows how it is: how busy and how warm, how full each disk is, and how warm. When a disk fails, gets hot or is nearly full, the phone tells you, the same way it tells you that a website is down.

**State, December 29, 2026:** it works with an ordinary Linux, with a Mac, and with a copy of what a real Unraid server writes down. It has not been running on an Unraid server yet.

## How it works
Two parts, and both only read:

- **[health](../health/)** runs on the server. It is one program of about 450 lines without other libraries. It answers one question, `GET /health.json`, and nothing else. It takes no orders, needs no rights and answers only machines at home.
- **[The watcher](watcher.md)** on the phone asks it once a minute, and decides what is worth a word.

It wakes no disk. Unraid writes down how its disks are, in two small files in its memory, and `health` reads those. So the heat of a disk is from the last time Unraid has looked by itself. On another Linux it asks the kernel, which knows how full its file systems are without looking at the disks. That works with ext4, XFS, Btrfs and others on a disk, a RAID of Linux or LVM. ZFS is not in its list yet, and neither are disks without a file system.

The answer has no serial numbers, no names of files or shares, and nothing about people. A disk has the name that the server gives it, or on an ordinary Linux the last part of the place where it hangs (`films`, not `/srv/somebody/films`). Only when two would have the same name, it is a little more of it:

```json
{"name":"tower","system":"Unraid 6.12.10","up":7430400,"busy":7,"mem":41200,"mem_all":64000,"heat":47,
 "array":"started","disks":[{"name":"disk1","state":"ok","size":15257609,"free":481348,"heat":31}]}
```

## Set it up
1. Build it: `tools/build-health.sh`. The programs and two Docker images are then in `out/`.
2. Start it on the server.
   - **With Docker, also on Unraid.** Copy `out/health-amd64.tar.gz` there, then:

     ```sh
     docker load <health-amd64.tar.gz
     docker run -d --name health --restart always -p 0.0.0.0:4246:4246 \
       --read-only --cap-drop ALL --security-opt no-new-privileges --memory 32m --pids-limit 32 \
       -v /var/local/emhttp:/var/local/emhttp:ro health:amd64 -name tower
     ```

     The line with `-v` is for Unraid. Anywhere else leave it out, and give the container each disk it should tell about, for example `-v /srv/films:/films:ro`. It only asks how full they are.

     The four zeros matter. Without them Docker also opens the port for the new kind of internet address, and then everybody who asks that way looks to `health` like a neighbour at home.
   - **Without Docker:** copy the program and run `./health-linux-amd64 -name tower` as a user without rights. `-once` prints the answer and ends.
   - `-for 192.168.1.52` lets only the phone ask. With Docker's own network it sees another address than the phone's, so there use the firewall instead.
3. Tell the watcher, in its list: `{"group": "At home", "name": "Media server", "server": "192.168.1.20:4246"}`.

## On the phone
Touch the server in its group. The page has everything on it, and **Keep this on** makes it stay when the screen rests, at half the light and moving a little every minute, so that nothing burns in. When something else at home has a problem, the last line says so. It is still there after a restart.

## What it tells you
| It says | When |
| --- | --- |
| a disk does not work any more | Unraid has taken it out of the array |
| a disk cannot be opened | Unraid finds no file system on it that it knows |
| the array is not running | it is stopped, or could not start. In a container on Unraid you will hardly see this: Docker stops together with the array, and then the phone says that the server does not answer |
| a disk is not protected | what would save it when it breaks is missing or not valid right now |
| the parity is not valid | the same for all disks |
| a disk had errors | Unraid counts one or more since the start |
| a disk is hot | 50 °C, or 70 °C without moving parts. Only on Unraid |
| the processor is hot | 90 °C |
| a disk is nearly full | less than 27 GB free, and less than a tenth. One of up to 54 GB: less than a twentieth |
| a disk can only be read | Linux has stopped writing to it after a fault |
| a disk is not in the list any more | it was there during the last day. When you have taken it out on purpose, you hear of it once |
| the server cannot say how it is | one of its disks does not answer at all, or Unraid's files are not there |

Three looks in a row have to agree before it speaks up, and three before it says that this is over. Each thing is told by itself: a disk that has been full for months does not hide the one that breaks today. Many new things at once become one message, with the worst first.

When a disk gets worse, only that is told, and not that it counts no errors any more. If a server changes more than a dozen things in an hour, there is one last message. Its page shows the rest, and you hear later what is still so by then.

What cannot be seen just now stays as it was: while the array is stopped, nobody can know how full a disk is. So you hear nothing about it then, and the good news comes when it is really seen.

Something at its limit goes up and down all the time. So a disk that is hot counts as hot until it is 3 °C below the limit, and heat and space are told once a day at most. Anything else that comes and goes gets quiet after a few times, until it has been steady for an hour.
