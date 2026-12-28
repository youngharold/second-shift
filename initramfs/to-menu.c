/*
 * Restart the phone into its fastboot menu. No C library, so it stays tiny and
 * can be sent over the USB shell.
 */
static long call(long n, long a, long b, long c, long d)
{
	register long x8 asm("x8") = n;
	register long x0 asm("x0") = a;
	register long x1 asm("x1") = b;
	register long x2 asm("x2") = c;
	register long x3 asm("x3") = d;

	asm volatile("svc 0" : "+r"(x0) : "r"(x8), "r"(x1), "r"(x2), "r"(x3)
		     : "memory");
	return x0;
}

void _start(void)
{
	static const char mode[] = "bootloader";

	call(81, 0, 0, 0, 0);				/* sync */
	call(142, 0xfee1dead, 672274793, 0xA1B2C3D4, (long)mode);
	call(93, 1, 0, 0, 0);				/* only on failure */
}
