/* SPDX-License-Identifier: GPL-2.0-only */
#ifndef FACE_H
#define FACE_H
struct facts {
	long time;		/* seconds since 1970, in the local time zone */
	long up;		/* seconds since the start */
	unsigned int size;	/* of the whole system, in bytes */
	unsigned int awake;	/* hundredths of a percent */
};
void face(const struct facts *f);
void around(float turn, float *s, float *c);
#endif
