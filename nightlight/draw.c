// SPDX-License-Identifier: GPL-2.0-only
/*
 * Drawing without a library: every shape is a distance to its middle line, and
 * a pixel at the edge is as bright as the part of it that is covered.
 */
#include "draw.h"

uint8_t *fb;
struct box dirty = { W, H, 0, 0 };

extern const unsigned char font[128 * 64];	/* 16 x 32 pixels, one bit each */

static float fmin2(float a, float b) { return a < b ? a : b; }
static float fmax2(float a, float b) { return a > b ? a : b; }
static float root(float v) { __asm__("fsqrt %s0, %s0" : "+w"(v)); return v; }

static void touch(struct box b)
{
	if (b.x0 < dirty.x0) dirty.x0 = b.x0;
	if (b.y0 < dirty.y0) dirty.y0 = b.y0;
	if (b.x1 > dirty.x1) dirty.x1 = b.x1;
	if (b.y1 > dirty.y1) dirty.y1 = b.y1;
}

static struct box inside(float x0, float y0, float x1, float y1)
{
	struct box b = { (int)x0 - 1, (int)y0 - 1, (int)x1 + 2, (int)y1 + 2 };

	if (b.x0 < 0) b.x0 = 0;
	if (b.y0 < 0) b.y0 = 0;
	if (b.x1 > W) b.x1 = W;
	if (b.y1 > H) b.y1 = H;
	if (b.x1 < b.x0) b.x1 = b.x0;
	if (b.y1 < b.y0) b.y1 = b.y0;
	return b;
}

/* distance: how far the pixel is outside the shape. The brighter color stays. */
static void dot(int x, int y, float distance, struct color c)
{
	uint8_t *p = fb + (y * W + x) * 3;
	float a = 0.5f - distance;
	int k;

	if (a <= 0)
		return;
	k = a >= 1 ? 256 : (int)(a * 256);
	if (c.b * k >> 8 > p[0]) p[0] = c.b * k >> 8;
	if (c.g * k >> 8 > p[1]) p[1] = c.g * k >> 8;
	if (c.r * k >> 8 > p[2]) p[2] = c.r * k >> 8;
}

void clear(struct box b)
{
	for (int y = b.y0; y < b.y1; y++)
		for (int i = (y * W + b.x0) * 3; i < (y * W + b.x1) * 3; i++)
			fb[i] = 0;
	touch(b);
}

/* sin and cos of a turn, by the first terms of the series around the nearest axis */
void around(float turn, float *s, float *c)
{
	int q;
	float x, x2, ss, cc;

	turn -= (int)turn;
	if (turn < 0)
		turn += 1;
	q = (int)(turn * 4 + 0.5f);
	x = (turn - q * 0.25f) * 6.2831853f;
	x2 = x * x;
	ss = x * (1 - x2 / 6 * (1 - x2 / 20 * (1 - x2 / 42)));
	cc = 1 - x2 / 2 * (1 - x2 / 12 * (1 - x2 / 30));
	switch (q & 3) {
	case 0: *s = ss; *c = cc; break;
	case 1: *s = cc; *c = -ss; break;
	case 2: *s = -ss; *c = -cc; break;
	default: *s = -cc; *c = ss; break;
	}
}

void disc(float x, float y, float radius, struct color c)
{
	struct box b = inside(x - radius, y - radius, x + radius, y + radius);

	for (int j = b.y0; j < b.y1; j++)
		for (int i = b.x0; i < b.x1; i++)
			dot(i, j, root((i - x) * (i - x) + (j - y) * (j - y)) - radius, c);
	touch(b);
}

void ring(float x, float y, float radius, float width, float a0, float a1, struct color c)
{
	float s0, c0, s1, c1, reach = radius + width / 2;
	float bx0 = x + reach, by0 = y + reach, bx1 = x - reach, by1 = y - reach;
	int whole = a1 - a0 >= 1, large = a1 - a0 > 0.5f;
	struct box b;

	around(a0, &s0, &c0);
	around(a1, &s1, &c1);
	/* The box holds both ends and every axis the arc crosses */
	for (float a = a0;; a = (int)(a * 4 + 1.0001f) / 4.0f) {
		float s, k;

		if (a > a1)
			a = a1;
		around(a, &s, &k);
		bx0 = fmin2(bx0, x + s * radius - width / 2);
		bx1 = fmax2(bx1, x + s * radius + width / 2);
		by0 = fmin2(by0, y - k * radius - width / 2);
		by1 = fmax2(by1, y - k * radius + width / 2);
		if (a >= a1)
			break;
	}
	b = inside(bx0, by0, bx1, by1);
	for (int j = b.y0; j < b.y1; j++)
		for (int i = b.x0; i < b.x1; i++) {
			float dx = i - x, dy = j - y, d2 = dx * dx + dy * dy, d;
			int after0, before1, in;

			if (d2 > (reach + 2) * (reach + 2) || d2 < (reach - width - 2) * (reach - width - 2))
				continue;
			after0 = s0 * -dy - c0 * dx <= 0;	/* clockwise of the start */
			before1 = s1 * -dy - c1 * dx >= 0;	/* not yet at the end */
			in = whole || (large ? after0 || before1 : after0 && before1);
			if (in) {
				d = root(d2) - radius;
				d = d < 0 ? -d : d;
			} else {	/* round ends */
				float ex = dx - s0 * radius, ey = dy + c0 * radius;
				float fx = dx - s1 * radius, fy = dy + c1 * radius;

				d = root(fmin2(ex * ex + ey * ey, fx * fx + fy * fy));
			}
			dot(i, j, d - width / 2, c);
		}
	touch(b);
}

static void line(float x0, float y0, float x1, float y1, float width, struct color c)
{
	float dx = x1 - x0, dy = y1 - y0, l2 = dx * dx + dy * dy, r = width / 2;
	struct box b = inside(fmin2(x0, x1) - r, fmin2(y0, y1) - r, fmax2(x0, x1) + r, fmax2(y0, y1) + r);

	for (int j = b.y0; j < b.y1; j++)
		for (int i = b.x0; i < b.x1; i++) {
			float t = l2 > 0 ? ((i - x0) * dx + (j - y0) * dy) / l2 : 0, ex, ey;

			t = t < 0 ? 0 : t > 1 ? 1 : t;
			ex = i - x0 - t * dx;
			ey = j - y0 - t * dy;
			dot(i, j, root(ex * ex + ey * ey) - r, c);
		}
	touch(b);
}

/*
 * A digit lies in a box 0.5 wide and 1 high. L: a line, A: an arc around a
 * point from one angle to another.
 */
struct stroke { char kind; float a, b, c, d, e; };
#define L(x0, y0, x1, y1) { 'L', x0, y0, x1, y1, 0 }
#define A(x, y, r, from, to) { 'A', x, y, r, from, to }
static const struct stroke shapes[11][5] = {
	{ A(.25, .25, .25, .75, 1.25), L(.5, .25, .5, .75), A(.25, .75, .25, .25, .75), L(0, .75, 0, .25) },
	{ L(.06, .2, .3, 0), L(.3, 0, .3, 1) },
	{ A(.25, .25, .25, .72, 1.36), L(.443, .409, 0, 1), L(0, 1, .5, 1) },
	{ L(.02, 0, .47, 0), L(.47, 0, .22, .39), A(.2, .69, .3, .02, .645) },
	{ L(.33, 0, 0, .7), L(0, .7, .5, .7), L(.38, .42, .38, 1) },
	{ L(.45, 0, .08, 0), L(.08, 0, .04, .44), A(.2, .69, .3, .9, 1.645) },
	{ L(.34, 0, .035, .6), A(.25, .74, .25, 0, 1) },
	{ L(0, 0, .5, 0), L(.5, 0, .16, 1) },
	{ A(.25, .235, .215, 0, 1), A(.25, .735, .265, 0, 1) },
	{ L(.16, 1, .465, .4), A(.25, .26, .25, 0, 1) },
	{ L(0, .32, 0, .32), L(0, .74, 0, .74) },
};

float digits(float x, float y, float height, float stroke, const char *s, struct color c)
{
	float x0 = x, gap = height * 0.24f;

	for (; *s; s++) {
		const struct stroke *k = shapes[*s == ':' ? 10 : *s - '0'];
		float wide = *s == ':' ? 0 : height * 0.5f;

		for (int i = 0; i < 5 && k[i].kind; i++)
			if (k[i].kind == 'L')
				line(x + k[i].a * height, y + k[i].b * height,
				     x + k[i].c * height, y + k[i].d * height, stroke, c);
			else
				ring(x + k[i].a * height, y + k[i].b * height, k[i].c * height,
				     stroke, k[i].d, k[i].e, c);
		x += wide + gap;
	}
	return x - x0 - gap;
}

int text_width(int scale, const char *s)
{
	int n = 0;

	while (*s++)
		n++;
	return n * 16 * scale;
}

void text(int x, int y, int scale, const char *s, struct color c)
{
	struct box b = inside(x, y, x + text_width(scale, s), y + 32 * scale);

	for (; *s; s++, x += 16 * scale)
		for (int j = 0; j < 32 * scale; j++)
			for (int i = 0; i < 16 * scale; i++) {
				const unsigned char *g = font + (*s & 127) * 64 + j / scale * 2;

				if (x + i >= 0 && x + i < W && y + j >= 0 && y + j < H &&
				    g[i / scale / 8] >> (7 - i / scale % 8) & 1)
					dot(x + i, y + j, -1, c);
			}
	touch(b);
}
