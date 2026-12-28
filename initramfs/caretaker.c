// SPDX-License-Identifier: GPL-2.0-only
/*
 * caretaker   the first program on the phone (PID 1)
 *
 * It starts everything else and starts it again when it ends. It looks after
 * the battery, and it feeds the hardware watchdog: when the kernel or this
 * program hangs, the phone restarts by itself within half a minute.
 *
 * Rules, all of them checked here and nowhere else:
 *  - battery at 48 degrees or more, twice in a row: back to Android, which
 *    looks after the battery with the maker's own software
 *  - battery at 4 percent or less and not charging, or at 1 percent or less,
 *    twice in a row: switch off
 *  - after 30 minutes: back to Android, unless /tmp/stay exists
 *  - after 30 minutes without a battery reading for 5 minutes: back to Android
 *
 * The battery is read by a child process, because a hanging driver would hang
 * the reader with it. No answer counts as no reading.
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
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>
#include <linux/watchdog.h>

#define HOT		480	/* tenths of a degree */
#define EMPTY		4	/* percent */
#define TIME_LIMIT	1800
#define BLIND_LIMIT	300
#define READ_EVERY	20

struct reading { int temp, capacity, current_ma; };

static int testing;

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

static void leave(int how, const char *why)
{
	say("%s, %s", why, how == RB_POWER_OFF ? "switching off" : "back to Android");
	if (testing)
		exit(how == RB_POWER_OFF ? 11 : 10);
	usleep(200000);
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

static void reader(int out, const char *dir, int every)
{
	for (;; sleep(every)) {
		struct reading r;
		int ua = 0;

		if (read_int(dir, "temp", &r.temp) || read_int(dir, "capacity", &r.capacity))
			continue;
		if (r.temp < -400 || r.temp > 1200 || r.capacity < 0 || r.capacity > 100)
			continue;
		read_int(dir, "current_now", &ua);
		r.current_ma = ua / 1000;
		if (write(out, &r, sizeof(r)) != sizeof(r))
			_exit(1);
	}
}

static struct service {
	const char *path;
	int forever;
	pid_t pid;
	long again;
} services[] = {
	{ "/bin/setup", 0, 0, 0 },
	{ "/bin/usb-shell", 1, 0, 0 },
	{ "/bin/status-screen", 1, 0, 0 },
};
#define N_SERVICES (int)(sizeof(services) / sizeof(services[0]))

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

int main(int argc, char **argv)
{
	const char *battery = "/sys/class/power_supply/battery", *stay = "/tmp/stay";
	int pipefd[2], dog = -1, hot = 0, empty = 0, every = READ_EVERY, speed = 1;
	long start, last;
	pid_t reader_pid = 0;

	if (argc == 4 && !strcmp(argv[1], "test")) {	/* test DIR STAYFILE: a minute per second */
		testing = 1;
		battery = argv[2];
		stay = argv[3];
		every = 1;
		speed = 60;
	} else if (getpid() != 1) {
		fprintf(stderr, "caretaker is the first program of the phone\n");
		return 1;
	}
	signal(SIGPIPE, SIG_IGN);
	while (pipe2(pipefd, O_CLOEXEC | O_NONBLOCK)) {
		say("no pipe: %s", strerror(errno));
		sleep(1);
	}
	start = last = now();
	if (!testing) {
		int t = 30;

		dog = open("/dev/watchdog", O_WRONLY | O_CLOEXEC);
		if (dog >= 0)
			ioctl(dog, WDIOC_SETTIMEOUT, &t);
		say(dog >= 0 ? "watchdog on, %d s" : "no watchdog", t);
	}
	for (;;) {
		struct pollfd p = { pipefd[0], POLLIN, 0 };
		struct reading r;
		long t;
		pid_t gone;

		/* To test the watchdog: touch /tmp/no-food */
		if (dog >= 0 && access("/tmp/no-food", F_OK) && write(dog, "k", 1) != 1)
			say("the watchdog does not eat: %s", strerror(errno));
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
			empty = (r.capacity <= EMPTY && r.current_ma <= 0) || r.capacity <= 1 ? empty + 1 : 0;
			if (hot == 2)
				leave(RB_AUTOBOOT, "the battery is hot");
			if (empty == 2)
				leave(RB_POWER_OFF, "the battery is empty");
		}
		t = (now() - start) * speed;
		if (t >= TIME_LIMIT) {
			if (access(stay, F_OK))
				leave(RB_AUTOBOOT, "time is up");
			if ((now() - last) * speed >= BLIND_LIMIT)
				leave(RB_AUTOBOOT, "no battery reading");
		}
		while ((gone = waitpid(-1, NULL, WNOHANG)) > 0) {
			if (gone == reader_pid)
				reader_pid = 0;
			for (int i = 0; i < N_SERVICES; i++)
				if (services[i].pid == gone) {
					services[i].pid = services[i].forever ? 0 : -1;
					services[i].again = now() + 1;
				}
		}
	}
}
