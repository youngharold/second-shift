#define main tilt_main
#include "../initramfs/tilt.c"
#undef main
#include <assert.h>
static uint8_t *ev(uint8_t *p, uint32_t type, int count, int each, uint32_t last)
{
	uint32_t e = 0x200 + type; memset(p, 0x77, 12 + count * each);
	memcpy(p, &e, 4); p[12] = count; memcpy(p + 12 + count * each - 4, &last, 4);
	return p + 12 + count * each;
}
int main(void)
{
	int way, n; uint8_t *b = malloc(255), *p, *x;
	way = -1; p = ev(b, 28, 1, 8, 3); assert(!listen_to(b, p - b, &way) && way == 3);
	way = -1; p = ev(ev(b, 28, 1, 8, 3), 28, 1, 8, 0); listen_to(b, p - b, &way); assert(way == 0);
	way = -1; p = ev(ev(b, 1, 1, 16, 9), 28, 1, 8, 2); listen_to(b, p - b, &way); assert(way == 2);
	way = -1; p = ev(ev(b, 12, 3, 8, 9), 28, 2, 8, 1); listen_to(b, p - b, &way); assert(way == 1);
	way = -1; p = ev(b, 28, 1, 8, 7); listen_to(b, p - b, &way); assert(way == -1);
	way = -1; p = ev(b, 28, 1, 8, 1); b[12] = 255; listen_to(b, p - b, &way); assert(way == -1);
	way = -1; p = ev(b, 28, 1, 8, 1); b[12] = 0; listen_to(b, p - b, &way); assert(way == -1);
	uint32_t r = 0x80000403; memcpy(b, &r, 4); assert(listen_to(b, 8, &way) == 1);
	/* anything at all, in memory of exactly that size: must not read past it */
	srand(1);
	for (int i = 0; i < 400000; i++) {
		n = rand() % 256; x = malloc(n ? n : 1);
		for (int k = 0; k < n; k++) x[k] = rand();
		if (n >= 4 && i % 4) { uint32_t e = 0x200 + rand() % 34; memcpy(x, &e, 4); if (n > 12) x[12] = rand() % 12; }
		way = -1; listen_to(x, n, &way); assert(way >= -1 && way < 4); free(x);
	}
	free(b); puts("tilt: 8 made-up answers and 400000 random ones are fine"); return 0;
}
