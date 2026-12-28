/* Far away from everything the bootloader and the secure firmware use */
ENTRY(_head)
SECTIONS
{
	. = 0x40000000;
	.text : { *(.head) *(.text*) }
	.rodata : { *(.rodata*) }
	.data : { *(.data*) }
	. = ALIGN(16);
	_bss = .;
	.bss : { *(.bss*) *(COMMON) }
	. = ALIGN(4096);
	_end = .;
	/DISCARD/ : { *(.comment) *(.note*) *(.eh_frame*) }
}
