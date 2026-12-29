// SPDX-License-Identifier: GPL-2.0-only
/*
 * caretaker   the first program on the phone (PID 1)
 *
 * It starts everything else and starts it again when it ends. It looks after
 * the battery, and it feeds three watchdogs: when the kernel or this program
 * hangs, the phone restarts by itself. The one in the processor chip catches a
 * kernel that spins, after 30 seconds. Its counter stands still while all cores
 * sleep, so the kernel's own one is there for everything quiet. That one also
 * counts while the whole phone sleeps (see nap), so it waits 90 seconds. The
 * third is in the power chip and has a clock of its own. It notices after two
 * minutes when the whole processor chip has stopped.
 *
 * Rules, all of them checked here and nowhere else:
 *  - battery at 48 degrees or more, twice in a row: back to Android, which
 *    looks after the battery with the maker's own software. At home, that is
 *    when this system was started from the phone's own storage (see at-home),
 *    there is no Android to go back to: the work stops, radio, screen and
 *    charger go off, and at 42 degrees the phone starts again. At 55 degrees
 *    it switches off
 *  - battery at 4 percent or less and not charging, or at 1 percent or less,
 *    twice in a row: switch off. At home the battery may be this empty when the
 *    power has just come back, so with the cable in only the voltage counts
 *  - 30 minutes after somebody last said something over USB: back to the
 *    fastboot menu, where it was started from, unless /tmp/stay exists.
 *    tools/phone-shell.py touches /tmp/contact each time. "menu_after=SECONDS" on the kernel command line
 *    sets another time. A kernel that runs but has lost its USB port can be
 *    told nothing any more, and this gets the phone back without a hand on it.
 *    At home it starts again instead, and at-home counts how often
 *  - after 30 minutes without a battery reading for 5 minutes: back to Android,
 *    or at home start again
 *
 * The battery is read by a child process, because a hanging driver would hang
 * the reader with it. No answer counts as no reading.
 *
 * At work the phone never leaves its cable, and a battery that is always full
 * ages fastest. So the same child keeps it about half full: it runs the phone
 * from a full battery until that is down, lets the battery rest while the cable
 * feeds the phone, and has it charged when it gets low. To carry the phone
 * around, "70 full" in /tmp/battery-care keeps it charged up to 70 percent
 * instead. This only ever makes charging less. /tmp/no-care leaves the charger
 * alone.
 */
#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <poll.h>
#include <signal.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/reboot.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>
#include <linux/reboot.h>
#include <linux/watchdog.h>

#define HOT		480	/* tenths of a degree */
#define COOL		420
#define FAR_TOO_HOT	550
#define EMPTY		4	/* percent */
#define CRITICAL	3100	/* millivolts */
#define TIME_LIMIT	1800
#define BLIND_LIMIT	300
#define READ_EVERY	20
#define CARE_FULL	62	/* percent: use the battery until it is at ENOUGH */
#define CARE_ENOUGH	55
#define CARE_LOW	45	/* charge until it is at ENOUGH */
#define TO_MENU		(-1)

struct reading { int temp, capacity, current_ma, mv, plugged; };

static int testing;
static int home;			/* started from the phone's own storage */
static const char *room = "/tmp";	/* where the notes are */

static int note(const char *name)
{
	char p[200];

	snprintf(p, sizeof(p), "%s/%s", room, name);
	return !access(p, F_OK);
}

static long now(void)
{
	struct timespec t;

	clock_gettime(CLOCK_BOOTTIME, &t);
	return t.tv_sec;
}

static void say(const char *fmt, ...)
{
	char s[200];
	int f, n = snprintf(s, sizeof(s), "second-shift: ");
	va_list ap;

	va_start(ap, fmt);
	n += vsnprintf(s + n, sizeof(s) - n, fmt, ap);
	va_end(ap);
	f = testing ? dup(1) : open("/dev/kmsg", O_WRONLY | O_CLOEXEC);
	if (f >= 0) {
		if (write(f, s, n) == n && testing)
			n = write(f, "\n", 1);
		close(f);
	}
}

static struct {
	const char *who;	/* how it introduces itself */
	int seconds, f;
} dogs[] = {
	{ "Software", 90, -1 },
	{ "QCOM PM8916", 120, -1 },
	{ "", 30, -1 },		/* any other one is in the processor chip */
};
#define N_DOGS (int)(sizeof(dogs) / sizeof(dogs[0]))

static void wake_dogs(void)
{
	for (int i = 0; i < N_DOGS; i++) {
		struct watchdog_info w = { 0 };
		char name[] = "/dev/watchdog0";
		int k = 0, f;

		name[13] += i;
		f = open(name, O_WRONLY | O_CLOEXEC);
		if (f < 0) {
			say("no watchdog %d", i);
			continue;
		}
		ioctl(f, WDIOC_GETSUPPORT, &w);
		while (k < N_DOGS - 1 && strncmp((char *)w.identity, dogs[k].who, strlen(dogs[k].who)))
			k++;
		dogs[k].f = f;
		if (ioctl(f, WDIOC_SETTIMEOUT, &dogs[k].seconds))
			say("watchdog %d keeps its own time", i);
		say("watchdog on, %d s: %.31s", dogs[k].seconds, (char *)w.identity);
	}
}

static void feed(void)
{
	/* To test the watchdogs: touch /tmp/no-food0 (the kernel's), 1 (power chip) or 2 (processor) */
	for (int i = 0; i < N_DOGS; i++) {
		char stop[] = "/tmp/no-food0";

		stop[12] += i;
		if (dogs[i].f >= 0 && access(stop, F_OK) && write(dogs[i].f, "k", 1) != 1)
			say("watchdog %d does not eat: %s", i, strerror(errno));
	}
}

/* The watcher gets some seconds to send a last message */
static void goodbye(const char *why, const char *what)
{
	char s[120];
	int f, n;

	f = open("/tmp/watch/leaving", O_WRONLY | O_CREAT | O_TRUNC | O_CLOEXEC, 0644);
	if (f >= 0) {
		n = snprintf(s, sizeof(s), "%s, %s", why, what);
		n = write(f, s, n);
		close(f);
		for (int i = 0; i < 14 && access("/tmp/watch/said-goodbye", F_OK); i++) {
			feed();
			sleep(1);
		}
	}
}

static void jobs_end(void);

/*
 * Writes down what is still in the memory. Slow storage may need longer for that than the
 * watchdogs wait, and broken storage never ends, so another process does it.
 */
static void saved(void)
{
	pid_t p = fork();

	if (p < 0) {
		sync();
		return;
	}
	if (!p) {
		sync();
		_exit(0);
	}
	for (int i = 0; i < 600 && waitpid(p, NULL, WNOHANG) != p; i++) {
		if (i % 10 == 0)
			feed();
		usleep(100000);
	}
}

static void leave(int how, const char *why)
{
	const char *what = how == RB_POWER_OFF ? "switching off" :
			   how == TO_MENU ? "to the menu" :
			   home ? "starting again" : "back to Android";

	say("%s, %s", why, what);
	if (testing)
		exit(how == RB_POWER_OFF ? 11 : how == TO_MENU ? 12 : 10);
	goodbye(why, what);
	jobs_end();
	saved();
	usleep(200000);
	if (how == TO_MENU)
		syscall(SYS_reboot, LINUX_REBOOT_MAGIC1, LINUX_REBOOT_MAGIC2,
			LINUX_REBOOT_CMD_RESTART2, "bootloader");
	else
		reboot(how);
}

static int read_int(const char *dir, const char *name, int *v)
{
	char p[200], s[32], *end;
	int f, n;

	snprintf(p, sizeof(p), "%s/%s", dir, name);
	f = open(p, O_RDONLY | O_CLOEXEC);
	if (f < 0)
		return -1;
	n = read(f, s, sizeof(s) - 1);
	close(f);
	if (n <= 0)
		return -1;
	s[n] = 0;
	*v = strtol(s, &end, 10);
	return end == s ? -1 : 0;
}

/*
 * The gauge can hold on to a level that is no longer true, "100 %" above all.
 * The voltage of the battery cannot, so it has the last word, downwards only.
 */
static int believable(int capacity, int mv)
{
	int most = 100;

	if (mv > 0 && mv < 3400)
		most = EMPTY;
	else if (mv > 0 && mv < 3700)
		most = CARE_LOW - 1;
	else if (mv > 0 && mv < 3800)
		most = CARE_ENOUGH;
	return capacity < most ? capacity : most;
}

static int is_empty(const struct reading *r)
{
	if (home && r->plugged)
		return r->mv > 0 && r->mv < CRITICAL;
	return (r->capacity <= EMPTY && r->current_ma <= 0) || r->capacity <= 1;
}

struct plan { int low, enough, full; };

/* What the owner wants. Anything that makes no sense there means half. */
static struct plan care_plan(void)
{
	struct plan p = { CARE_LOW, CARE_ENOUGH, CARE_FULL };
	char file[200], word[8] = "";
	int limit = 0;
	FILE *f;

	snprintf(file, sizeof(file), "%s/battery-care", room);
	f = fopen(file, "re");
	if (!f)
		return p;
	if (fscanf(f, "%d %7s", &limit, word) == 2 && limit >= 60 && limit <= 100 && !strcmp(word, "full"))
		p = (struct plan){ limit - 5, limit, limit + 2 };
	fclose(f);
	return p;
}

static const char *care_choice(struct plan p, int capacity, const char *before)
{
	static const char charge[] = "auto", rest[] = "inhibit-charge", use[] = "force-discharge";

	if (capacity > p.full || (!strcmp(before, use) && capacity > p.enough))
		return use;
	if (capacity < p.low || (!strcmp(before, charge) && capacity < p.enough))
		return charge;
	return rest;
}

/* The driver ends "force-discharge" by itself after 10 minutes, so repeat it */
static void care(const char *dir, int capacity)
{
	static const char *before = "";
	static long when;
	static int enough = 100;
	const char *want;
	char charger[200];
	int f, ours = note("at-work") && !note("no-care");
	/* "battery" is a link into the device tree there, so ".." is not next door */
	if (testing)
		snprintf(charger, sizeof(charger), "%s/../charger/charge_behaviour", dir);
	else
		strcpy(charger, "/sys/class/power_supply/charger/charge_behaviour");
	if (note("too-hot")) {
		want = "inhibit-charge";
		ours = 1;
	} else if (!ours) {
		if (!*before)
			return;
		want = "auto";	/* once, then it is no longer ours */
	} else {
		struct plan p = care_plan();

		/* Asked for more than before: fill it now, not when it gets low */
		want = care_choice(p, capacity, p.enough > enough ? "auto" : before);
		enough = p.enough;
	}
	if (want == before && now() - when < 240)
		return;
	f = open(charger, O_WRONLY | O_CLOEXEC | (testing ? O_TRUNC : 0));
	if (f < 0) {
		static int told;

		if (!told++)
			say("no battery care, %s: %s", charger, strerror(errno));
		return;
	}
	if (write(f, want, strlen(want)) != (ssize_t)strlen(want))
		say("the charger does not take %s: %s", want, strerror(errno));
	else if (want != before)
		say("battery at %d percent, charger: %s", capacity, want);
	close(f);
	before = ours ? want : "";
	when = now();
}

/* When did somebody last say something? The clock on the wall may jump, so only a change counts. */
static long contact(void)
{
	static struct timespec seen;
	static long when;
	struct stat s;

	if (!stat(testing ? "/tmp/test-contact" : "/tmp/contact", &s) &&
	    (s.st_mtim.tv_sec != seen.tv_sec || s.st_mtim.tv_nsec != seen.tv_nsec)) {
		seen = s.st_mtim;
		when = now();
	}
	return when;
}

static void reader(int out, const char *dir, int every)
{
	for (;; sleep(every)) {
		struct reading r;
		int ua = 0, uv = 0;
		char charger[200];

		if (read_int(dir, "temp", &r.temp) || read_int(dir, "capacity", &r.capacity))
			continue;
		if (r.temp < -400 || r.temp > 1200 || r.capacity < 0 || r.capacity > 100)
			continue;
		read_int(dir, "current_now", &ua);
		read_int(dir, "voltage_now", &uv);
		r.capacity = believable(r.capacity, uv / 1000);
		r.current_ma = ua / 1000;
		r.mv = uv / 1000;
		r.plugged = 0;
		snprintf(charger, sizeof(charger), "%s/../charger", dir);
		read_int(testing ? charger : "/sys/class/power_supply/charger", "online", &r.plugged);
		if (write(out, &r, sizeof(r)) != sizeof(r))
			_exit(1);
		care(dir, r.capacity);
	}
}

static struct service {
	const char *path;
	int forever, job;
	pid_t pid;
	long again;
} services[] = {
	{ "/bin/setup", 0, 0, 0, 0 },
	{ "/bin/usb-shell", 1, 0, 0, 0 },
	{ "/bin/status-screen", 1, 0, 0, 0 },
	{ "/bin/job-wifi", 1, 1, 0, 0 },	/* these three wait for go-to-work */
	{ "/bin/job-watch", 1, 1, 0, 0 },
	{ "/bin/job-start", 1, 1, 0, 0 },
};
#define N_SERVICES (int)(sizeof(services) / sizeof(services[0]))

/* Whoever has something in memory gets the time to write it down */
static void jobs_end(void)
{
	for (int i = 0; i < N_SERVICES; i++)
		if (services[i].job && services[i].pid > 0)
			kill(-services[i].pid, SIGTERM);
	feed();
	usleep(700000);
}

static pid_t launch(const char *path)
{
	pid_t p = fork();

	if (!p) {
		setsid();
		execl(path, path, (char *)NULL);
		_exit(127);
	}
	return p;
}

/* A good reason to leave. at-home must not count this start as a bad one */
static void forgive(void)
{
	char p[200];
	int f;

	snprintf(p, sizeof(p), "%s/starts", testing ? room : "/data");
	f = open(p, O_WRONLY | O_TRUNC | O_CLOEXEC);
	if (f < 0)
		return;
	if (write(f, "0\n", 2) != 2)
		say("cannot write %s", p);
	close(f);
}

/* What somebody has chosen on the screen */
static int wished(void)
{
	char p[200], s[8] = "";
	int f, n;

	snprintf(p, sizeof(p), "%s/please", room);
	f = open(p, O_RDONLY | O_CLOEXEC | O_NONBLOCK);
	if (f < 0)
		return 0;
	n = read(f, s, sizeof(s) - 1);
	close(f);
	unlink(p);
	return n <= 0 ? 0 : !strcmp(s, "off\n") ? (int)RB_POWER_OFF : !strcmp(s, "again\n") ? RB_AUTOBOOT : 0;
}

/* Too hot, and there is nobody else to hand over to */
static void rest(void)
{
	char p[200];
	int f;

	say("the battery is hot, resting until it has cooled down");
	snprintf(p, sizeof(p), "%s/too-hot", room);
	f = open(p, O_WRONLY | O_CREAT | O_CLOEXEC, 0644);
	if (f >= 0)
		close(f);
	if (testing)
		return;
	goodbye("the battery is hot", "resting until it has cooled down");
	/* The jobs end, start again and wait for this note, which does not come back */
	unlink("/tmp/at-work");
	jobs_end();
	for (int i = 0; i < N_SERVICES; i++)
		if (services[i].job && services[i].pid > 0)
			kill(-services[i].pid, SIGKILL);
	launch("/bin/rest");
}

int main(int argc, char **argv)
{
	const char *battery = "/sys/class/power_supply/battery", *stay = "/tmp/stay";
	int pipefd[2], hot = 0, far_too_hot = 0, cool = 0, resting = 0, empty = 0;
	int every = READ_EVERY, speed = 1, how;
	long start, last, heard, limit = getenv("menu_after") ? atol(getenv("menu_after")) : 0;
	pid_t reader_pid = 0;

	if (argc == 4 && !strcmp(argv[1], "test")) {	/* test DIR STAYFILE: a minute per second */
		testing = 1;
		battery = room = argv[2];
		stay = argv[3];
		every = 1;
		speed = 60;
	} else if (getpid() != 1) {
		fprintf(stderr, "caretaker is the first program of the phone\n");
		return 1;
	}
	home = getenv("home") && !strcmp(getenv("home"), "1");
	signal(SIGPIPE, SIG_IGN);
	while (pipe2(pipefd, O_CLOEXEC | O_NONBLOCK)) {
		say("no pipe: %s", strerror(errno));
		sleep(1);
	}
	if (limit <= 0)
		limit = TIME_LIMIT;
	start = last = now();
	if (!testing) {
		int f = open("/sys/module/angler_safe_start/parameters/started", O_WRONLY | O_CLOEXEC);

		wake_dogs();
		/* The kernel gave us a minute to get here */
		if (f >= 0 && write(f, "1", 1) == 1)
			say("started");
	}
	for (;;) {
		struct pollfd p = { pipefd[0], POLLIN, 0 };
		struct reading r;
		long t;
		pid_t gone;

		feed();
		if (reader_pid <= 0) {
			reader_pid = fork();
			if (!reader_pid) {
				fcntl(pipefd[1], F_SETFL, 0);
				reader(pipefd[1], battery, every);
			}
		}
		for (int i = 0; !testing && i < N_SERVICES; i++)
			if (!services[i].pid && now() >= services[i].again) {
				services[i].pid = launch(services[i].path);
				if (services[i].pid < 0) {
					services[i].pid = 0;
					services[i].again = now() + 2;
				}
			}
		poll(&p, 1, 1000);
		while (read(pipefd[0], &r, sizeof(r)) == sizeof(r)) {
			last = now();
			hot = r.temp >= HOT ? hot + 1 : 0;
			empty = is_empty(&r) ? empty + 1 : 0;
			far_too_hot = r.temp >= FAR_TOO_HOT ? far_too_hot + 1 : 0;
			cool = r.temp <= COOL ? cool + 1 : 0;
			if (hot == 2 && !home)
				leave(RB_AUTOBOOT, "the battery is hot");
			if (far_too_hot == 2) {
				forgive();
				leave(RB_POWER_OFF, "the battery is far too hot");
			}
			if (hot == 2 && !resting) {
				rest();
				resting = 1;
			}
			if (resting && cool >= 2) {
				forgive();
				leave(RB_AUTOBOOT, "the battery has cooled down");
			}
			if (empty == 2) {
				forgive();
				leave(RB_POWER_OFF, "the battery is empty");
			}
		}
		how = wished();
		if (how) {
			forgive();
			leave(how, "you wanted it");
		}
		t = (now() - start) * speed;
		heard = contact();
		if ((now() - (heard > start ? heard : start)) * speed >= limit && access(stay, F_OK))
			leave(note("at-home") ? RB_AUTOBOOT : TO_MENU, "time is up");
		if (t >= TIME_LIMIT && (now() - last) * speed >= BLIND_LIMIT)
			leave(RB_AUTOBOOT, "no battery reading");
		while ((gone = waitpid(-1, NULL, WNOHANG)) > 0) {
			if (gone == reader_pid)
				reader_pid = 0;
			for (int i = 0; i < N_SERVICES; i++)
				if (services[i].pid == gone) {
					/* What it had started goes with it */
					if (services[i].forever)
						kill(-gone, SIGKILL);
					services[i].pid = services[i].forever ? 0 : -1;
					services[i].again = now() + 1;
				}
		}
	}
}
