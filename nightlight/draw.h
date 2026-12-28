/* SPDX-License-Identifier: GPL-2.0-only */
#ifndef DRAW_H
#define DRAW_H
#include <stdint.h>

#define W 1440
#define H 2560

struct color { uint8_t r, g, b; };
struct box { int x0, y0, x1, y1; };	/* x1 and y1 are outside */

/* The picture, three bytes a pixel: blue, green, red */
extern uint8_t *fb;
/* Everything drawn since the last look, so only that is sent to the memory */
extern struct box dirty;

void clear(struct box b);
/* A ring around x, y from angle a0 to a1, in turns, clockwise from the top */
void ring(float x, float y, float radius, float width, float a0, float a1, struct color c);
void disc(float x, float y, float radius, struct color c);
/* Digits and a colon, made of round strokes. Returns the width. */
float digits(float x, float y, float height, float stroke, const char *s, struct color c);
void text(int x, int y, int scale, const char *s, struct color c);
int text_width(int scale, const char *s);
#endif
