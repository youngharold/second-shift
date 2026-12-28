// SPDX-License-Identifier: GPL-2.0-only
/* Draws the face into a file, on a normal computer: try-face TIME OUT.ppm */
#include <stdio.h>
#include <stdlib.h>
#include "draw.h"
#include "face.h"

int main(int argc, char **argv) /* TIME FILE */
{
	struct facts f = { atol(argv[1]), 4000, 21764, 350 };
	FILE *o = fopen(argv[2], "wb");

	fb = calloc(W * H, 3);
	f.time -= 40;
	for (int i = 0; i < 41; i++, f.time++)
		face(&f);
	fprintf(o, "P6 %d %d 255\n", W, H);
	for (int i = 0; i < W * H * 3; i += 3) {
		fputc(fb[i + 2], o); fputc(fb[i + 1], o); fputc(fb[i], o);
	}
	return fclose(o);
}
