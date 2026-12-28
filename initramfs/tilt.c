// SPDX-License-Identifier: GPL-2.0-only
/*
 * tilt   which way is the phone held?
 *
 * The motion sensor of the Nexus 6P is behind a small processor of its own, the
 * sensor hub. It runs the system "nanohub" that Google left in its memory, and
 * works out by itself which side is up. We ask it once. After that it raises a
 * line only when the answer changes, and all other processors can sleep.
 *
 *   tilt            one line for each change: up, left, down or right, that is
 *                   where the top of the phone points
 *   tilt -i         says what runs on the hub, and ends
 *
 * Nothing is ever written to the memory of the hub.
 */
#include <errno.h>
#include <fcntl.h>
#include <glob.h>
#include <linux/gpio.h>
#include <linux/spi/spidev.h>
#include <poll.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <time.h>
#include <unistd.h>

enum { CS, WAKE, NRST, BOOT0, OUTS };		/* lines we drive */
static const uint32_t pins[OUTS] = { 23, 39, 93, 94 };
#define PIN_IRQ 41				/* low: the hub is awake, or has news */

#define SYNC 0x31
#define ACK 0
#define GET_VERSIONS 0x1000
#define APP_INFO 0x1002
#define READ_EVENT 0x1090
#define WRITE_EVENT 0x1091
#define EVT_SENSOR_CONFIG 0x300
#define EVT_RESET_REASON 0x403
#define EVT_SENSOR(type) (0x200 + (type))
#define WIN_ORIENTATION 28
#define RAW 32				/* from here on we do not know the size */
#define ON_CHANGE 0xFFFFFF01u

#define HOUR 3600000000ll

static int spi, out = -1, irq, verbose;
static uint32_t seq = 0x01000000;		/* not 5a in every question: the hub's loader listens for that */

static int64_t now_us(void)
{
	struct timespec t;

	clock_gettime(CLOCK_BOOTTIME, &t);
	return t.tv_sec * 1000000ll + t.tv_nsec / 1000;
}

static void set(int line, int on)
{
	struct gpio_v2_line_values v = { .bits = (uint64_t)!!on << line, .mask = 1ull << line };

	ioctl(out, GPIO_V2_LINE_SET_VALUES_IOCTL, &v);
}

static int irq_low(void)
{
	struct gpio_v2_line_values v = { .mask = 1 };

	return ioctl(irq, GPIO_V2_LINE_GET_VALUES_IOCTL, &v) == 0 && !(v.bits & 1);
}

static int wait_low(int ms)
{
	int64_t end = now_us() + ms * 1000ll;

	while (!irq_low()) {
		if (now_us() > end)
			return 0;
		usleep(200);
	}
	return 1;
}

static uint32_t crc32(const uint8_t *b, int n)
{
	static const uint32_t t[16] = {
		0x00000000, 0x04C11DB7, 0x09823B6E, 0x0D4326D9, 0x130476DC, 0x17C56B6B, 0x1A864DB2, 0x1E475005,
		0x2608EDB8, 0x22C9F00F, 0x2F8AD6D6, 0x2B4BCB61, 0x350C9B64, 0x31CD86D3, 0x3C8EA00A, 0x384FBDBD };
	uint32_t crc = ~0u;

	for (int i = 0; i < n; i += 4) {
		uint32_t w = 0;

		memcpy(&w, b + i, n - i < 4 ? n - i : 4);
		crc ^= w;
		for (int k = 0; k < 8; k++)
			crc = crc << 4 ^ t[crc >> 28];
	}
	return crc;
}

/* What comes back while we clock, byte after byte */
static struct { uint8_t b[1024]; int at, n; } in;

static int move(const uint8_t *tx, int n)
{
	struct spi_ioc_transfer x = { .tx_buf = (uintptr_t)tx, .rx_buf = (uintptr_t)in.b, .len = n };

	in.at = in.n = 0;
	if (ioctl(spi, SPI_IOC_MESSAGE(1), &x) < 0)
		return -1;
	in.n = n;
	return 0;
}

static int next(int64_t end)
{
	static uint8_t ones[64];

	if (in.at == in.n) {
		memset(ones, 0xff, sizeof(ones));
		if (now_us() > end || move(ones, sizeof(ones)))
			return -1;
	}
	return in.b[in.at++];
}

/* Packet: sync, sequence, reason, length, data, checksum */
static int get(uint32_t *reason, uint8_t *data, int ms)
{
	int64_t end = now_us() + ms * 1000ll;
	uint8_t p[10 + 255 + 4];
	uint32_t crc, s;
	int c, n;

	do {
		c = next(end);
	} while (c == 0xff || (c >= 0 && c != SYNC));
	if (c < 0)
		return -1;
	p[0] = c;
	for (n = 1; n < 10 || n < 14 + p[9]; n++) {
		if ((c = next(end + 20000)) < 0)
			return -1;
		p[n] = c;
	}
	n = p[9];
	memcpy(&crc, p + 10 + n, 4); memcpy(&s, p + 1, 4); memcpy(reason, p + 5, 4);
	if (crc != crc32(p, 10 + n) || s != seq)
		return -1;
	memcpy(data, p + 10, n);
	return n;
}

static int wake(void)
{
	set(WAKE, 0);
	usleep(200);	/* the line may be low already, because it has news */
	return wait_low(1000) ? 0 : -1;
}

/*
 * One question, one answer. The hub listens to one question each time it is
 * woken, and sleeps again after the answer. What it knows by heart it answers
 * at once; for all else it says ACK first.
 */
static int ask(uint32_t reason, const void *data, int len, uint8_t *answer)
{
	uint8_t tx[10 + 255 + 4 + 64];
	uint32_t crc, why;
	int n = -1;

	seq++;
	for (int try = 0; try < 10 && n < 0; try++) {
		if (try)
			usleep(10000);
		if (wake()) {
			set(WAKE, 1);
			if (verbose)
				fprintf(stderr, "tilt: it does not wake up\n");
			continue;
		}
		memset(tx, 0xff, sizeof(tx));
		tx[0] = SYNC; memcpy(tx + 1, &seq, 4); memcpy(tx + 5, &reason, 4); tx[9] = len;
		if (len)
			memcpy(tx + 10, data, len);
		crc = crc32(tx, 10 + len); memcpy(tx + 10 + len, &crc, 4);
		usleep(40); set(CS, 0); usleep(30);
		n = move(tx, sizeof(tx));
		in.at = 14 + len;	/* what came before is no answer yet */
		if (n == 0 && (n = get(&why, answer, 10)) >= 0) {
			if (why == ACK)
				n = get(&why, answer, 70);
			if (n >= 0 && why != reason) {
				if (verbose)
					fprintf(stderr, "tilt: question %x refused, reason %u\n", reason, why);
				n = -1;
			}
		} else if (verbose) {
			fprintf(stderr, "tilt: no answer to question %x\n", reason);
		}
		set(WAKE, 1); usleep(20); set(CS, 1); usleep(60);
	}
	return n;
}

static int lines(int chip, const uint32_t *offsets, int n, uint64_t flags, uint64_t high)
{
	struct gpio_v2_line_request r = { .num_lines = n, .config.flags = flags };

	memcpy(r.offsets, offsets, n * sizeof(*offsets));
	strcpy(r.consumer, "tilt");
	if (flags & GPIO_V2_LINE_FLAG_OUTPUT) {
		r.config.num_attrs = 1;
		r.config.attrs[0].attr.id = GPIO_V2_LINE_ATTR_ID_OUTPUT_VALUES;
		r.config.attrs[0].attr.values = high;
		r.config.attrs[0].mask = (1ull << n) - 1;
	}
	return ioctl(chip, GPIO_V2_GET_LINE_IOCTL, &r) < 0 ? -1 : r.fd;
}

/* The end. The hub is held in reset, or it would go on measuring for nobody. */
static int fail(const char *what)
{
	fprintf(stderr, "tilt: %s: %s\n", what, strerror(errno));
	if (out >= 0)
		set(NRST, 0);
	return 1;
}

static int find_chip(void)
{
	char name[32];

	for (int i = 0; i < 16; i++) {
		struct gpiochip_info info;
		int fd;

		snprintf(name, sizeof(name), "/dev/gpiochip%d", i);
		fd = open(name, O_RDWR | O_CLOEXEC);
		if (fd < 0)
			continue;
		if (ioctl(fd, GPIO_GET_CHIPINFO_IOCTL, &info) == 0 && info.lines >= 140)
			return fd;
		close(fd);
	}
	errno = ENOENT;
	return -1;
}

/* Tell us which side is up, now and whenever that changes */
static int order(void)
{
	struct __attribute__((packed)) {
		uint32_t event; uint64_t latency; uint32_t rate; uint8_t type, cmd; uint16_t flags;
	} on = { EVT_SENSOR_CONFIG, 0, ON_CHANGE, WIN_ORIENTATION, 1, 0 };
	uint8_t a[255];

	return ask(WRITE_EVENT, &on, sizeof(on), a) >= 1 && a[0] ? 0 : -1;
}

/*
 * One answer can hold several sensor events, one after the other: 4 bytes of
 * kind, 8 of time, then the samples, whose number is in the first one. The last
 * word on the direction counts. Returns 1 when the hub has started again.
 */
static int listen_to(const uint8_t *a, int n, int *way)
{
	uint32_t event, v;

	for (int at = 0, len; n - at >= 4; at += len) {
		memcpy(&event, a + at, 4); event &= 0x7fffffff;
		if (verbose)
			fprintf(stderr, "tilt: event %x, %d bytes left\n", event, n - at);
		if (event == EVT_RESET_REASON)
			return 1;
		if (event <= EVT_SENSOR(0) || event >= EVT_SENSOR(RAW) || n - at < 20)
			return 0;
		switch (event - EVT_SENSOR(0)) {
		case 1: case 6: case 7: case 8: case 9:	/* three values each */
			len = 12 + a[at + 12] * 16;
			break;
		default:
			len = 12 + a[at + 12] * 8;
		}
		if (!a[at + 12] || len > n - at)
			return 0;
		if (event != EVT_SENSOR(WIN_ORIENTATION))
			continue;
		memcpy(&v, a + at + len - 4, 4);
		if (v < 4)
			*way = v;
	}
	return 0;
}

static int put(const char *file, const char *text)
{
	int fd = open(file, O_WRONLY | O_CLOEXEC), n;

	if (fd < 0)
		return -1;
	n = write(fd, text, strlen(text));
	close(fd);
	return n < 0 ? -1 : 0;
}

/* The kernel has no driver for the hub. This gives us the bare SPI device. */
static int open_spi(void)
{
	char file[300], name[32];
	const char *dev;
	glob_t g;
	int fd = -1;

	if (glob("/sys/bus/spi/devices/*/modalias", 0, NULL, &g)) {
		errno = ENODEV;
		return -1;
	}
	for (size_t i = 0; i < g.gl_pathc && fd < 0; i++) {
		FILE *f = fopen(g.gl_pathv[i], "r");
		int ours = f && fscanf(f, "spi:%31s", name) == 1 && !strcmp(name, "nanohub");

		if (f)
			fclose(f);
		if (!ours)
			continue;
		dev = g.gl_pathv[i] + strlen("/sys/bus/spi/devices/");
		snprintf(name, sizeof(name), "%.*s", (int)strcspn(dev, "/"), dev);
		snprintf(file, sizeof(file), "/sys/bus/spi/devices/%s/driver_override", name);
		put(file, "spidev");
		put("/sys/bus/spi/drivers/spidev/bind", name);	/* refused if it is already */
		snprintf(file, sizeof(file), "/dev/spidev%s", name + 3);
		for (int t = 0; t < 20 && (fd = open(file, O_RDWR | O_CLOEXEC)) < 0; t++)
			usleep(50000);
	}
	globfree(&g);
	return fd;
}

int main(int argc, char **argv)
{
	static const char *way[4] = { "up", "left", "down", "right" };
	uint32_t hz = 4800000, pin = PIN_IRQ;
	uint8_t mode = SPI_MODE_0, a[255], bits = 8;
	int chip, c, info = 0, off = 0, last = -1, side = -1, quiet = 0, bad = 0, many = 0, n;
	int64_t ordered, minute = 0;

	while ((c = getopt(argc, argv, "iov")) != -1) {
		if (c == 'i') info = 1;
		else if (c == 'o') off = 1;
		else if (c == 'v') verbose = 1;
		else return 2;
	}
	setvbuf(stdout, NULL, _IOLBF, 0);
	if (off) {	/* somebody else may have it: then the lines are taken */
		if ((chip = find_chip()) < 0 ||
		    (out = lines(chip, pins, OUTS, GPIO_V2_LINE_FLAG_OUTPUT, 1 << CS | 1 << WAKE)) < 0)
			return fail("GPIO");
		return 0;
	}
	if ((spi = open_spi()) < 0)
		return fail("no SPI device");
	if (ioctl(spi, SPI_IOC_WR_MODE, &mode) < 0 || ioctl(spi, SPI_IOC_WR_BITS_PER_WORD, &bits) < 0 ||
	    ioctl(spi, SPI_IOC_WR_MAX_SPEED_HZ, &hz) < 0)
		return fail("SPI settings");
	if ((chip = find_chip()) < 0)
		return fail("GPIO");
	out = lines(chip, pins, OUTS, GPIO_V2_LINE_FLAG_OUTPUT, 1 << CS | 1 << WAKE | 1 << NRST);
	irq = lines(chip, &pin, 1, GPIO_V2_LINE_FLAG_INPUT | GPIO_V2_LINE_FLAG_EDGE_FALLING, 0);
	if (out < 0 || irq < 0)
		return fail("GPIO lines");
	/* A fresh start. BOOT0 stays low: the hub's own system, not its loader */
	set(NRST, 0); usleep(50); set(NRST, 1); usleep(800000);

	n = ask(GET_VERSIONS, NULL, 0, a);
	if (n < 12) {
		errno = EPROTO;
		return fail("the hub does not answer");
	}
	if (info) {
		printf("hardware %u.%u, loader %u, system %u, variant %u\n", a[0] | a[1] << 8, a[2] | a[3] << 8,
		       a[4] | a[5] << 8, a[6] | a[7] << 8, a[8] | a[9] << 8 | a[10] << 16 | (uint32_t)a[11] << 24);
		for (uint32_t i = 0; i < 40; i++) {
			uint64_t id;
			uint32_t v, size;

			if (ask(APP_INFO, &i, 4, a) < 16)
				break;
			memcpy(&id, a, 8); memcpy(&v, a + 8, 4); memcpy(&size, a + 12, 4);
			printf("program %u: %016llx version %u, %u bytes\n", i, (unsigned long long)id, v, size);
		}
		return 0;
	}

	if (order()) {
		errno = EPROTO;
		return fail("the hub does not take the order");
	}
	ordered = now_us();
	for (;;) {
		struct pollfd p = { .fd = irq, .events = POLLIN };
		struct gpio_v2_line_event e[16];
		int news = 0, again = 0;

		/* Everything it has to say, then let it sleep */
		while (irq_low()) {
			uint64_t t = now_us() * 1000;

			n = ask(READ_EVENT, &t, sizeof(t), a);
			if (n < 0) {
				if (++bad < 3)
					continue;
				errno = EIO;
				return fail("the hub calls, but does not answer");
			}
			bad = 0;
			if (n < 4)
				break;
			news++;
			/* A hub that talks without end must not keep the phone busy */
			if (now_us() - minute > 60000000) {
				minute = now_us();
				many = 0;
			}
			if (++many > 300) {
				errno = EIO;
				return fail("the hub does not stop talking");
			}
			again |= listen_to(a, n, &side);
			if (side != last)
				printf("%s\n", way[last = side]);
		}
		/* A hub that has started again has forgotten our order: the first
		 * such notice is from our own reset, and an order too many does no
		 * harm. Once an hour it also shows whether the hub is still there. */
		if (again || now_us() - ordered > HOUR) {
			if (order()) {
				errno = EPROTO;
				return fail("the hub does not take the order");
			}
			ordered = now_us();
		}
		usleep(news ? 2000 : 100000);
		if (!irq_low()) {
			quiet = 0;
			/* An edge can get lost while the whole phone sleeps, so
			 * have a look from time to time */
			if (poll(&p, 1, 60000) <= 0)
				continue;
		} else if (news) {
			quiet = 0;
			continue;
		} else if (++quiet < 50) {
			continue;
		} else {
			errno = EIO;
			return fail("the hub calls, but has nothing to say");
		}
		if (read(irq, e, sizeof(e)) < 0 && errno != EINTR)
			return fail("interrupt");
	}
}
