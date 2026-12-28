// SPDX-License-Identifier: GPL-2.0-only
/*
 * mhz [CPU]...   measure the real clock of each processor core
 *
 * Every add needs the result of the one before, so a core does exactly one
 * per clock tick. Counting them against the fixed system timer gives the clock.
 */
#define _GNU_SOURCE
#include <sched.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>

static uint64_t ticks(void) { uint64_t v; asm volatile("isb; mrs %0, cntvct_el0" : "=r"(v)); return v; }
static uint64_t rate(void) { uint64_t v; asm volatile("mrs %0, cntfrq_el0" : "=r"(v)); return v; }

static double measure(void)
{
	double best = 0;

	for (int t = 0; t < 5; t++) {
		uint64_t n = 200000, x = 0, a = ticks(), b;

		asm volatile("1:\n.rept 100\nadd %0, %0, #1\n.endr\n"
			     "subs %1, %1, #1\nb.ne 1b\n" : "+r"(x), "+r"(n) :: "cc");
		b = ticks();
		double mhz = (double)x * rate() / (b - a) / 1e6;
		if (mhz > best)
			best = mhz;
	}
	return best;
}

int main(int argc, char **argv)
{
	for (int i = 1; i < argc || i == 1; i++) {
		int cpu = argc > 1 ? atoi(argv[i]) : 0;
		cpu_set_t s;

		CPU_ZERO(&s);
		CPU_SET(cpu, &s);
		if (sched_setaffinity(0, sizeof(s), &s)) {
			printf("core %d: not running\n", cpu);
			continue;
		}
		printf("core %d: %.0f MHz\n", cpu, measure());
	}
	return 0;
}
