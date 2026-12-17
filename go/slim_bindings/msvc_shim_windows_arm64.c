// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

// Windows arm64 links the aarch64-pc-windows-msvc static library, because Rust
// has no aarch64 MinGW (-gnu) target. cgo on Windows needs a GNU-style C
// toolchain (llvm-mingw), whose lld resolves nearly everything the MSVC library
// needs. The few symbols below come from the MSVC static CRT, which llvm-mingw
// does not ship. They are referenced by the C and C++ code compiled into the
// library with /GS (aws-lc, sqlite, the Rust panic runtime), so they are
// supplied here.
//
// The file name suffix restricts it to windows/arm64. Go ignores C files when
// cgo is disabled, so CGO_ENABLED=0 builds are unaffected.
//
// Only this package carries the shim: slim_rpc links the same library through
// its import of slim_bindings, and a second copy would define the symbols twice.

#include <stdint.h>
#include <stdlib.h>
#include <windows.h>

// The stack cookie the /GS prologues store and the epilogues compare. MSVC
// randomizes it at CRT startup; the Go runtime does not run that code, so keep
// the documented static default. The check still catches stack smashing, only
// the cookie value is predictable.
uintptr_t __security_cookie = 0x00002B992DDFA232ULL;
uintptr_t __security_cookie_complement = ~0x00002B992DDFA232ULL;

// Called by /GS epilogues with the recovered cookie in x0. It must not clobber
// any register except x16/x17 and the flags, which is the contract of MSVC's own
// routine, so it is written in assembly rather than left to the compiler's
// register allocation. A mismatch raises fast-fail code 2
// (FAST_FAIL_STACK_COOKIE_CHECK_FAILURE), as MSVC does.
__asm__(
	".text\n"
	".def __security_check_cookie\n"
	".scl 2\n"
	".type 32\n"
	".endef\n"
	".globl __security_check_cookie\n"
	".p2align 2\n"
	"__security_check_cookie:\n"
	"\tadrp x16, __security_cookie\n"
	"\tldr x16, [x16, :lo12:__security_cookie]\n"
	"\tcmp x0, x16\n"
	"\tb.ne 1f\n"
	"\tret\n"
	"1:\n"
	"\tmov w0, #2\n"
	"\tbrk #0xf003\n");

void __report_rangecheckfailure(void) { abort(); }

void __security_push_cookie(void) {}
void __security_pop_cookie(void) {}

// Exception handlers attached to /GS frames. They only verify the frame's
// cookie alignment in MSVC; declining to handle the exception is always valid.
EXCEPTION_DISPOSITION __GSHandlerCheck(PEXCEPTION_RECORD record, PVOID frame,
                                       PCONTEXT context, PVOID dispatcher) {
	(void)record; (void)frame; (void)context; (void)dispatcher;
	return ExceptionContinueSearch;
}

EXCEPTION_DISPOSITION __GSHandlerCheck_SEH(PEXCEPTION_RECORD record, PVOID frame,
                                           PCONTEXT context, PVOID dispatcher) {
	(void)record; (void)frame; (void)context; (void)dispatcher;
	return ExceptionContinueSearch;
}

// Marker the MSVC compiler emits when a translation unit uses floating point.
int _fltused = 0x9875;

// MSVC's std::type_info vtable (`const type_info::`vftable'`), referenced by
// the type_info objects of the C++ exception types the Rust panic runtime
// declares. Nothing calls through it, so eight null slots are enough.
__asm__(
	".section .rdata,\"dr\"\n"
	".globl \"??_7type_info@@6B@\"\n"
	".p2align 3\n"
	"\"??_7type_info@@6B@\":\n"
	".fill 8,8,0\n");
