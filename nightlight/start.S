/* SPDX-License-Identifier: GPL-2.0-only */
/*
 * The first instructions. The bootloader takes this for a Linux kernel: it
 * looks for the same header, puts the address of the device tree into x0 and
 * jumps here with memory protection and caches off.
 */
	.section .head, "ax"
	.global _head
_head:
	b	start
	.long	0
	.quad	0x80000			// where it would like to be in memory
	.quad	_end - _head
	.quad	0xa			// little endian, 4 KB pages, anywhere
	.quad	0, 0, 0
	.ascii	"ARM\x64"
	.long	0

start:
	msr	daifset, #15
	/*
	 * Whatever goes wrong from here on, the watchdog restarts the phone, and
	 * this note makes the bootloader show its menu then.
	 */
	ldr	x1, =0xfe87f65c
	ldr	w2, =0x77665500
	str	w2, [x1]
	ldr	x1, =0xf9017000
	str	wzr, [x1, #0x08]
	ldr	w2, =32765 * 10
	str	w2, [x1, #0x10]
	str	w2, [x1, #0x14]
	mov	w2, #1
	str	w2, [x1, #0x04]
	str	w2, [x1, #0x08]
	dsb	sy

	/* Move to the address this was linked for */
	adrp	x1, _head
	add	x1, x1, :lo12:_head
	ldr	x2, =_head
	ldr	x3, =_bss
1:	ldp	x4, x5, [x1], #16
	stp	x4, x5, [x2], #16
	cmp	x2, x3
	b.lo	1b
	ldr	x3, =_end
2:	stp	xzr, xzr, [x2], #16
	cmp	x2, x3
	b.lo	2b

	/* Keep a copy of the device tree, it lies in memory that is not mapped later */
	ldr	x2, =tree
	ldr	w3, [x0, #4]		// its size, the other way round
	rev	w3, w3
	ldr	w4, =TREE_ROOM
	cmp	w3, w4
	csel	w3, w3, wzr, ls
3:	cbz	w3, 4f
	ldr	w5, [x0], #4
	str	w5, [x2], #4
	subs	w3, w3, #4
	b.hi	3b
4:	dsb	sy
	/* All this went past the caches. Drop what they may still hold for these addresses. */
	ldr	x2, =_head
	ldr	x3, =_end
9:	dc	ivac, x2
	add	x2, x2, #64
	cmp	x2, x3
	b.lo	9b
	dsb	sy
	ic	iallu
	dsb	sy
	isb
	ldr	x1, =5f
	br	x1

5:	mrs	x1, CurrentEL
	cmp	x1, #8
	b.ne	6f
	mov	x1, #1 << 31		// 64 bit below
	msr	hcr_el2, x1
	mov	x1, #0x33ff		// floating point does not trap
	msr	cptr_el2, x1
	mov	x1, #3			// the timers belong to EL1
	msr	cnthctl_el2, x1
	msr	cntvoff_el2, xzr
	mov	x1, #0x3c5
	msr	spsr_el2, x1
	adr	x1, 6f
	msr	elr_el2, x1
	eret

6:	ldr	x1, =0x30d00800		// a known state, everything off
	msr	sctlr_el1, x1
	mov	x1, #3 << 20		// floating point allowed
	msr	cpacr_el1, x1
	ldr	x1, =vectors
	msr	vbar_el1, x1
	msr	spsel, #1
	isb
	ldr	x1, =boot_stack_top
	mov	sp, x1

	/* Memory: 0 device, 1 normal, 2 normal without cache */
	bl	map_memory
	ldr	x1, =0x44ff00
	msr	mair_el1, x1
	ldr	x1, =32 | 1 << 8 | 1 << 10 | 3 << 12 | 1 << 23	// 4 GB, cached walks
	msr	tcr_el1, x1
	msr	ttbr0_el1, x0
	dsb	sy
	tlbi	vmalle1
	dsb	sy
	isb
	mrs	x1, sctlr_el1
	mov	x2, #0x1005		// protection, data cache, instruction cache
	orr	x1, x1, x2
	msr	sctlr_el1, x1
	isb
	bl	main
7:	wfe
	b	7b

/* Everything a task owns goes on its own stack, then C code picks the next one */
	.macro	enter, kind
	sub	sp, sp, #784
	stp	x0, x1, [sp]
	stp	x2, x3, [sp, #16]
	stp	x4, x5, [sp, #32]
	stp	x6, x7, [sp, #48]
	stp	x8, x9, [sp, #64]
	stp	x10, x11, [sp, #80]
	stp	x12, x13, [sp, #96]
	stp	x14, x15, [sp, #112]
	stp	x16, x17, [sp, #128]
	stp	x18, x19, [sp, #144]
	stp	x20, x21, [sp, #160]
	stp	x22, x23, [sp, #176]
	stp	x24, x25, [sp, #192]
	stp	x26, x27, [sp, #208]
	stp	x28, x29, [sp, #224]
	mrs	x1, elr_el1
	mrs	x2, spsr_el1
	stp	x30, x1, [sp, #240]
	mrs	x3, fpcr
	stp	x2, x3, [sp, #256]
	mov	x0, #\kind
	b	common
	.endm

common:
	add	x1, sp, #272
	st1	{v0.2d-v3.2d}, [x1], #64
	st1	{v4.2d-v7.2d}, [x1], #64
	st1	{v8.2d-v11.2d}, [x1], #64
	st1	{v12.2d-v15.2d}, [x1], #64
	st1	{v16.2d-v19.2d}, [x1], #64
	st1	{v20.2d-v23.2d}, [x1], #64
	st1	{v24.2d-v27.2d}, [x1], #64
	st1	{v28.2d-v31.2d}, [x1], #64
	mov	x1, sp
	bl	event
	mov	sp, x0
	.global	resume
resume:
	add	x1, sp, #272
	ld1	{v0.2d-v3.2d}, [x1], #64
	ld1	{v4.2d-v7.2d}, [x1], #64
	ld1	{v8.2d-v11.2d}, [x1], #64
	ld1	{v12.2d-v15.2d}, [x1], #64
	ld1	{v16.2d-v19.2d}, [x1], #64
	ld1	{v20.2d-v23.2d}, [x1], #64
	ld1	{v24.2d-v27.2d}, [x1], #64
	ld1	{v28.2d-v31.2d}, [x1], #64
	ldp	x2, x3, [sp, #256]
	msr	spsr_el1, x2
	msr	fpcr, x3
	ldp	x30, x1, [sp, #240]
	msr	elr_el1, x1
	ldp	x0, x1, [sp]
	ldp	x2, x3, [sp, #16]
	ldp	x4, x5, [sp, #32]
	ldp	x6, x7, [sp, #48]
	ldp	x8, x9, [sp, #64]
	ldp	x10, x11, [sp, #80]
	ldp	x12, x13, [sp, #96]
	ldp	x14, x15, [sp, #112]
	ldp	x16, x17, [sp, #128]
	ldp	x18, x19, [sp, #144]
	ldp	x20, x21, [sp, #160]
	ldp	x22, x23, [sp, #176]
	ldp	x24, x25, [sp, #192]
	ldp	x26, x27, [sp, #208]
	ldp	x28, x29, [sp, #224]
	add	sp, sp, #784
	eret

	.macro	vector, kind
	.balign	128
	b	enter_\kind
	.endm

	.balign	2048
vectors:
	.rept	4
	vector	2
	.endr
	vector	0			// a fault, or a task that wants to sleep
	vector	1			// an interrupt
	vector	2
	vector	2
	.rept	8
	vector	2
	.endr
enter_0:
	enter	0
enter_1:
	enter	1
enter_2:
	enter	2
