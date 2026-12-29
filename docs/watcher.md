# The watcher
It looks at machines and websites, shows the state on the phone's screen and on a web page in your home network, and can send a message when something changes. It takes no orders and holds no logins.

## Set up
1. Copy [watcher/example.json](../watcher/example.json) to a folder that is not in Git, such as `private/watch.json`, and list what it should look at.
2. Build: `tools/build-watcher.sh`, then `tools/build.sh`.
3. Try the list on your computer first: `cd watcher && go run . -config ../private/watch.json -once`
4. Start the phone: `tools/phone-boot.sh SERIAL out/second-shift.img`
5. Send it to work. The password comes from where you keep it and is never printed:

```sh
your-password-command | tools/wifi-key.py "Network name" | tools/start-shift.sh private/watch.json
```

The key and the list live in the phone's memory only. After a restart, repeat steps 4 and 5. Or [install it](install.md): then they stay on the phone, it starts work by itself, and it still knows after a restart what has happened before.

## The list
| Entry | Meaning |
| --- | --- |
| `url` | A web page. It must answer, and with a valid certificate |
| `tcp` | `host:port` that must accept a connection |
| `host` | `host:port` of a machine that is only asked whether it is there. "Refused" counts as yes |
| `server` | `host:port` of a server that runs [health](server.md). It tells about its disks, too |
| `contains` | Text that must be on the page |
| `lands_on` | For an address that forwards: where it must end |
| `every` | Seconds between two looks. 300 for pages and 60 for machines if left out |
| `slow_ms` | Slower than this is worth a word |
| `cert_days` | Days before the end of a certificate to speak up. 10 if left out |

## How it decides
- One failure means nothing. It looks again sooner, and three in a row are an outage. Two good looks end it.
- A site that fails 6 of its last 10 looks is reported too, even if it never fails three times in a row.
- After a failure it first asks three well-known addresses. If they do not answer either, the internet connection is the problem: it says so once and leaves the websites alone until it is back. Machines at home are still looked at.
- If only names cannot be looked up, that is one message about the name server, not one for each website.
- What keeps failing and coming back is told once. Then it is quiet about it until it has been steady for an hour.
- "Slow" goes by the middle one of the last five looks.
- It sets its clock from two time servers that must agree, because certificates cannot be checked with a wrong clock. A large correction later needs two answers, five minutes apart.

## Who watches the watcher
- Everything due is looked at together, once a minute, and what is looked at every 30 seconds twice a minute. Each packet keeps the radio awake for two more seconds, so looks that are spread over the minute never let it sleep. A new fault is looked at again after 20 seconds, without waiting for the others.
- It writes a small file every minute, but only while every entry of the list is really being looked at. When that file is ten minutes old, the phone starts the watcher again.
- If neither the internet nor a machine at home answers for three minutes, the phone joins the Wi-Fi network again.
- If messages do not get through, the screen and the page say so, and since when.
- Before the phone leaves its post, because the battery is hot or empty, it sends a last message.
- If the phone is gone, nobody at home tells you. Let another machine look at its page now and then.

## Battery
A battery that is always full ages fastest. At work the phone runs from its battery until that is at 55 %, then lets it rest while the cable feeds the phone, and charges again below 45 %. To carry the phone around, half is too little. The start screen has a page for that: "Stop charging at" 60 to 100 %, and "Rest at half" or "Stay charged". What is chosen there is one line in `/data/settings/battery-care`, for example `70 full`, and holds after a restart. The screen calls the limit 100 % and shows 0 % at the level where the phone switches itself off, so nobody has to do sums; the page with all details has the true number too. `touch /tmp/no-care` ends all this and gives the charger back.

## Messages
Put one web address into a file, a Discord webhook or an [ntfy](https://ntfy.sh) topic, and give it to `start-shift.sh` as the second file. The address is a secret: anybody who has it can write there. The watcher never shows it. It sends at most 12 messages an hour, or 40 when there are new problems. Messages that do not get through are kept, the newest 100 of them.

## The page
It answers only in the home network, only when it is asked for by its address or a home name, and shows nothing secret. A website cannot send the watcher to machines in the home network by forwarding it there.
