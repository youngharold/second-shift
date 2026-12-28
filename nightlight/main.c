// SPDX-License-Identifier: GPL-2.0-only
/*
 * Nightlight, an operating system for one phone and one job.
 *
 * It has what a system needs and nothing else: memory protection, interrupts,
 * tasks that take turns and sleep, a log that survives a restart, a watchdog
 * and a screen. When no task has work, the processor sleeps until the next one
 * wants to wake up. There is no regular tick.
 */
#include <stddef.h>
#include "draw.h"
#include "face.h"

/* The Nexus 6P */
#define SCREEN_ROOM	0x03400000UL	/* 6 MB, the bootloader keeps its picture in there */
#define GIC_DIST	0xf9000000UL
#define GIC_CPU		0xf9002000UL
#define WATCHDOG	0xf9017000UL
#define DISPLAY		0xfd901000UL
#define CTL0_START	(DISPLAY + 0x1000 + 0x1c)
#define CTL0_FLUSH	(DISPLAY + 0x1000 + 0x18)
#define CTL0_TOP	(DISPLAY + 0x1000 + 0x14)
#define LAYER		(DISPLAY + 0x4000)
#define FRAME_DONE	(1 << 8)	/* the picture has gone to the panel */
#define POWER_HOLD	0xfc4ab000UL
#define LOG_ZONE	0x1fe70000UL	/* Linux finds it as "console-ramoops" */
#define LOG_ROOM	(0x100000 - 12)
#define TIMER_IRQ	20		/* the virtual timer, firmware may keep the others */

typedef unsigned long u64;
typedef unsigned int u32;

#define reg(a) (*(volatile u32 *)(a))
#define get(r) ({ u64 v_; __asm__ volatile("mrs %0, " #r : "=r"(v_)); v_; })
#define set(r, v) __asm__ volatile("msr " #r ", %0" :: "r"((u64)(v)))
#define barrier() __asm__ volatile("dsb sy; isb" ::: "memory")

extern char _head[], _bss[], _end[];
extern void resume(void);

void *memcpy(void *d, const void *s, size_t n) { char *a = d; const char *b = s; while (n--) *a++ = *b++; return d; }
void *memset(void *d, int c, size_t n) { char *a = d; while (n--) *a++ = c; return d; }

/* ---- the log ---- */

static void say(const char *s)
{
	struct { u32 sign, start, size; char text[]; } volatile *z = (void *)LOG_ZONE;

	while (*s && z->size < LOG_ROOM)
		z->text[z->size++] = *s++;
	z->start = z->size;
}

static void say_hex(const char *name, u64 v)
{
	char s[20];
	int n = 0;

	for (int i = 60; i >= 0; i -= 4)
		if (v >> i || !i)
			s[n++] = "0123456789abcdef"[v >> i & 15];
	s[n] = 0;
	say(name);
	say(s);
}

static void log_start(void)
{
	reg(LOG_ZONE) = 0x43474244;
	reg(LOG_ZONE + 4) = 0;
	reg(LOG_ZONE + 8) = 0;
}

/* ---- memory ---- */

static u64 level1[512] __attribute__((aligned(4096))), level2[4][512] __attribute__((aligned(4096)));

/* Only what is used here gets mapped. Touching the secure firmware's memory would be fatal. */
u64 *map_memory(void)
{
	static const struct { u32 from, to; int kind; } map[] = {
		{ 0x03400000, 0x04000000, 1 },	/* the picture */
		{ 0x1fe00000, 0x20000000, 2 },	/* the log */
		{ 0x40000000, 0x40400000, 1 },	/* this system */
		{ 0xf9000000, 0xf9200000, 0 },	/* interrupts, watchdog */
		{ 0xfc400000, 0xfc600000, 0 },	/* the switch that holds the power */
		{ 0xfd800000, 0xfda00000, 0 },	/* the display */
		{ 0xfe800000, 0xfea00000, 0 },	/* the note for the bootloader */
	};

	for (int i = 0; i < 4; i++)
		level1[i] = (u64)level2[i] | 3;
	for (unsigned int i = 0; i < sizeof(map) / sizeof(map[0]); i++)
		for (u64 a = map[i].from; a < map[i].to; a += 0x200000)
			level2[a >> 30][a >> 21 & 511] = a | 1 | map[i].kind << 2 | 3 << 8 | 1 << 10 |
				(map[i].from == 0x40000000 ? 0 : 3UL << 53);
	return level1;
}

/* ---- the end ---- */

static void to_menu(const char *why)
{
	__asm__ volatile("msr daifset, #15");
	say(why);
	say("\n");
	reg(0xfe87f65c) = 0x77665500;
	barrier();
	reg(POWER_HOLD) = 0;	/* and should that fail, the watchdog is still there */
	barrier();
	for (;;)
		;
}

/* ---- tasks ---- */

struct saved { u64 x[31], pc, state, fpcr; unsigned __int128 v[32]; };
struct task { struct saved *sp; u64 wake; };
#define TASKS 4
#define TURN (rate / 100)	/* 10 ms, if somebody else wants to work too */

static struct task tasks[TASKS];
static int current, used = 1;	/* task 0 sleeps when nobody has work */
static char stacks[TASKS][16384] __attribute__((aligned(16)));
char boot_stack[8192] __attribute__((aligned(16)));
__asm__(".global boot_stack_top\n.set boot_stack_top, boot_stack + 8192");

static u64 rate, born, slept, since;

static u64 now(void)
{
	__asm__ volatile("isb");
	return get(cntvct_el0);
}

static void sleep_until(u64 when)
{
	register u64 x0 __asm__("x0") = when;

	__asm__ volatile("svc 0" :: "r"(x0) : "memory");
}

static void start_task(void (*f)(void))
{
	struct saved *s = (struct saved *)(stacks[used] + sizeof(stacks[0])) - 1;

	s->pc = (u64)f;
	s->state = 0x5;		/* EL1, own stack, interrupts on */
	tasks[used++].sp = s;
}

/* Called for every event with what the task left behind. Returns the next task. */
struct saved *event(int kind, struct saved *s)
{
	u64 t, next = ~0UL, why = get(esr_el1);
	int ready = 0, chosen = 0;

	if (kind == 1) {
		u32 irq = reg(GIC_CPU + 0x0c);

		if ((irq & 1023) < 1020)
			reg(GIC_CPU + 0x10) = irq;
	} else if (kind == 0 && why >> 26 == 0x15) {
		tasks[current].wake = s->x[0];
	} else {
		say_hex("fault, reason ", why);
		say_hex(" address ", get(far_el1));
		say_hex(" at ", s->pc);
		say_hex(" task ", current);
		to_menu("");
	}
	tasks[current].sp = s;
	t = now();
	if (!current)
		slept += t - since;
	for (int i = 1; i < used; i++) {
		int k = 1 + (current + i - 1 + (current == 0)) % (used - 1);

		if (tasks[k].wake <= t) {
			if (!ready++)
				chosen = k;
		} else if (tasks[k].wake < next) {
			next = tasks[k].wake;
		}
	}
	if (ready > 1 && next > t + TURN)
		next = t + TURN;
	set(cntv_cval_el0, next);
	set(cntv_ctl_el0, 1);
	current = chosen;
	since = t;
	return tasks[chosen].sp;
}

/* ---- the screen ---- */

static u32 shown;

static void show(void)
{
	if (dirty.x0 >= dirty.x1 || dirty.y0 >= dirty.y1)
		return;
	for (int y = dirty.y0; y < dirty.y1; y++) {
		u64 a = ((u64)fb + (y * W + dirty.x0) * 3) & ~63UL, e = (u64)fb + (y * W + dirty.x1) * 3;

		for (; a < e; a += 64)
			__asm__ volatile("dc cvac, %0" :: "r"(a));
	}
	barrier();
	if (reg(DISPLAY + 0x14) & FRAME_DONE)	/* the one before */
		shown++;
	reg(DISPLAY + 0x18) = FRAME_DONE;
	reg(CTL0_START) = 1;
	dirty = (struct box){ W, H, 0, 0 };
}

/* ---- what it does ---- */

char tree[0x40000] __attribute__((aligned(16)));
static long started_at, run_for;
static volatile u32 pictures;

/* An option on the command line, which the bootloader put into the device tree */
static long option(const char *name)
{
	for (unsigned int i = 0; i + 16 < sizeof(tree); i++) {
		long v = 0;
		unsigned int k = 0;

		while (name[k] && tree[i + k] == name[k])
			k++;
		if (name[k])
			continue;
		for (i += k; tree[i] >= '0' && tree[i] <= '9'; i++)
			v = v * 10 + tree[i] - '0';
		return v;
	}
	return 0;
}

static void clock(void)
{
	for (u64 n = 0;; n++) {
		u64 t = now() - born;
		struct facts f = {
			.time = started_at + t / rate,
			.up = t / rate,
			.size = _bss - _head,
			.awake = t ? 10000 - slept * 10000 / t : 0,
		};

		face(&f);
		show();
		pictures++;
		sleep_until(born + (t / rate + 1) * rate);
	}
}

/* Feeds the watchdog as long as the clock goes on */
static void dog(void)
{
	u32 seen = 0, missed = 0;

	for (;;) {
		missed = pictures == seen ? missed + 1 : 0;
		seen = pictures;
		if (missed < 3)
			reg(WATCHDOG + 0x04) = 1;
		if (run_for && (now() - born) / rate >= (u64)run_for) {
			u64 t = now() - born;

			say_hex("pictures ", pictures);
			say_hex(", reached the panel ", shown);
			say_hex(", awake in 1/65536 ", 65536 - slept * 65536 / t);
			to_menu(", time is up");
		}
		sleep_until(now() + rate * 2);
	}
}

void main(void)
{
	rate = get(cntfrq_el0);
	log_start();
	say("nightlight\n");
	say_hex("level ", get(CurrentEL) >> 2);
	say_hex(", timer ", rate);
	say_hex(", size ", _bss - _head);
	for (u32 a = 0; a < 0x40; a += 4)
		say_hex(a % 32 ? " " : "\nctl0 ", reg(DISPLAY + 0x1000 + a));
	say_hex("\nversion ", reg(DISPLAY));
	say_hex(", refresh by itself ", reg(DISPLAY + 0x70030));
	say_hex(", interrupts ", reg(DISPLAY + 0x14));
	/* The color layers: size, address and stride of what they show */
	for (u32 p = 0x4000; p <= 0x6000; p += 0x2000)
		if (reg(DISPLAY + p + 0x14)) {
			say_hex("\nlayer ", p);
			say_hex(" size ", reg(DISPLAY + p));
			say_hex(" address ", reg(DISPLAY + p + 0x14));
			say_hex(" stride ", reg(DISPLAY + p + 0x24));
			say_hex(" format ", reg(DISPLAY + p + 0x30));
			say_hex(" order ", reg(DISPLAY + p + 0x34));
			say_hex(" from ", reg(DISPLAY + p + 0x08));
		}
	say("\n");
	started_at = option("now=");
	run_for = option("run=");

	/* The bootloader may have left interrupts on that nobody here answers */
	for (u32 i = 0; i <= (reg(GIC_DIST + 4) & 31); i++)
		reg(GIC_DIST + 0x180 + i * 4) = ~0U;
	reg(GIC_DIST) = 1;
	reg(GIC_DIST + 0x100) = 1 << TIMER_IRQ;
	reg(GIC_CPU + 4) = 0xff;
	reg(GIC_CPU) = 1;
	barrier();

	/* Draw into the picture that is on the screen, wherever the bootloader put it */
	if (reg(LAYER + 0x14) < SCREEN_ROOM || reg(LAYER + 0x14) + W * H * 3 > 0x04000000 || reg(LAYER + 0x24) != W * 3)
		to_menu("not the picture this system knows");
	fb = (uint8_t *)(u64)reg(LAYER + 0x14);
	born = since = now();
	start_task(clock);
	start_task(dog);
	/* From here on this is task 0 */
	set(cntv_cval_el0, now());
	set(cntv_ctl_el0, 1);
	__asm__ volatile("msr daifclr, #2");
	/*
	 * The watchdog stands still while the processor sleeps. So sleep only
	 * once the timer has proven that it wakes it up.
	 */
	for (;;)
		if (pictures > 2)
			__asm__ volatile("dsb sy; wfi");
}
