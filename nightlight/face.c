// SPDX-License-Identifier: GPL-2.0-only
/* What the screen shows: a night clock */
#include "draw.h"
#include "face.h"

static const struct color bright = { 255, 170, 84 }, middle = { 168, 98, 44 }, faint = { 46, 26, 12 }, grey = { 120, 112, 104 };

static char *number(char *p, unsigned int v, int width)
{
	char s[10];
	int n = 0;

	do s[n++] = '0' + v % 10; while (v /= 10);
	while (n < width) s[n++] = '0';
	while (n) *p++ = s[--n];
	*p = 0;
	return p;
}

static char *add(char *p, const char *s)
{
	while ((*p = *s++)) p++;
	return p;
}

static void middle_text(int cx, int y, int scale, const char *s, struct color c)
{
	text(cx - text_width(scale, s) / 2, y, scale, s, c);
}

/* Days since 1970 to a date, by the method of Howard Hinnant */
static void date(long days, int *y, int *m, int *d)
{
	long z = days + 719468, era = z / 146097, doe = z - era * 146097;
	long yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365, doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
	long mp = (5 * doy + 2) / 153;

	*d = doy - (153 * mp + 2) / 5 + 1;
	*m = mp < 10 ? mp + 3 : mp - 9;
	*y = yoe + era * 400 + (*m <= 2);
}

void face(const struct facts *f)
{
	static const char * const day[] = { "Thursday", "Friday", "Saturday", "Sunday", "Monday", "Tuesday", "Wednesday" };
	static const char * const month[] = { "January", "February", "March", "April", "May", "June", "July",
		"August", "September", "October", "November", "December" };
	static long minute = -1;
	static int cx, cy, second = -1;
	long m = f->time / 60;
	int s = f->time % 60, hour = f->time / 3600 % 24, y, mo, d;
	char line[64], *p;

	if (m != minute) {
		/* It moves a little every minute, so that no pixel ages alone */
		clear((struct box){ 0, 0, W, H });
		cx = W / 2 + (int)(m * 7 % 41) - 20;
		cy = 1060 + (int)(m * 11 % 121) - 60;
		minute = m;
		second = -1;
		ring(cx, cy, 560, 6, 0, 1, faint);
		for (int i = 0; i < 12; i++) {
			float sn, cs;

			around(i / 12.0f, &sn, &cs);
			disc(cx + sn * 500, cy - cs * 500, i % 3 ? 5 : 9, middle);
		}
		p = number(line, hour, 2);
		*p++ = ':';
		number(p, m % 60, 2);
		digits(cx - 385, cy - 135, 260, 28, line, bright);
		date(f->time / 86400, &y, &mo, &d);
		p = add(line, day[f->time / 86400 % 7]);
		p = add(p, ", ");
		p = add(p, month[mo - 1]);
		p = add(p, " ");
		number(p, d, 1);
		middle_text(cx, cy + 230, 2, line, middle);
	}
	/* The ring fills up in a minute. Only the new piece is drawn. */
	if (s != second)
		ring(cx, cy, 560, 14, second < 0 ? 0 : second / 60.0f, (s ? s : 0.05f) / 60.0f, bright);
	second = s;

	clear((struct box){ 0, 2150, W, 2330 });
	p = add(line, "Nightlight, a whole system in ");
	p = number(p, (f->size + 512) / 1024, 1);
	add(p, " KB");
	middle_text(W / 2, 2160, 2, line, grey);
	p = add(line, "awake ");
	p = number(p, f->awake / 100, 1);
	p = add(p, ".");
	p = number(p, f->awake % 100, 2);
	p = add(p, " % of the time, up ");
	p = number(p, f->up / 3600, 1);
	p = add(p, ":");
	p = number(p, f->up / 60 % 60, 2);
	p = add(p, ":");
	number(p, f->up % 60, 2);
	middle_text(W / 2, 2250, 2, line, faint.r ? (struct color){ 84, 78, 72 } : grey);
}
