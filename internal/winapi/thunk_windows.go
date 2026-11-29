//go:build windows

// Package winapi holds the few Win32 calls RailScope needs (no cgo).
package winapi

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"syscall"
	"unsafe"
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procVirtualAlloc = kernel32.NewProc("VirtualAlloc")
	thunkMu          sync.Mutex
	thunks           = map[uintptr]uintptr{}
)

// floatThunk returns a tiny machine-code wrapper around fn that moves a float
// result (returned by Windows x64 functions in XMM0) into EAX, so that
// syscall.SyscallN can deliver it. Integer/float arguments pass through
// unchanged (Go's Windows call path loads the first four arguments into both
// RCX..R9 and XMM0..XMM3).
//
//	sub rsp,0x28 ; mov rax,fn ; call rax ; movd eax,xmm0 ; add rsp,0x28 ; ret
func floatThunk(fn uintptr) (uintptr, error) {
	thunkMu.Lock()
	defer thunkMu.Unlock()
	if t, ok := thunks[fn]; ok {
		return t, nil
	}
	code := []byte{0x48, 0x83, 0xEC, 0x28, 0x48, 0xB8, 0, 0, 0, 0, 0, 0, 0, 0, 0xFF, 0xD0,
		0x66, 0x0F, 0x7E, 0xC0, 0x48, 0x83, 0xC4, 0x28, 0xC3}
	binary.LittleEndian.PutUint64(code[6:], uint64(fn))
	const memCommitReserve, pageExecRW = 0x3000, 0x40
	mem, _, err := procVirtualAlloc.Call(0, uintptr(len(code)), memCommitReserve, pageExecRW)
	if mem == 0 {
		return 0, fmt.Errorf("VirtualAlloc: %v", err)
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(mem)), len(code)), code)
	thunks[fn] = mem
	return mem, nil
}

// CallFloat calls a C function that returns a 32-bit float.
func CallFloat(p *syscall.LazyProc, args ...uintptr) (float32, error) {
	if err := p.Find(); err != nil {
		return 0, err
	}
	t, err := floatThunk(p.Addr())
	if err != nil {
		return 0, err
	}
	r, _, _ := syscall.SyscallN(t, args...)
	return math.Float32frombits(uint32(r)), nil
}

// FloatArg packs a float32 argument (it travels in the XMM register of its position).
func FloatArg(v float32) uintptr { return uintptr(math.Float32bits(v)) }

// CString reads a NUL-terminated ANSI string.
func CString(p uintptr) string {
	if p == 0 {
		return ""
	}
	var b []byte
	for i := uintptr(0); i < 1<<20; i++ {
		c := *(*byte)(unsafe.Pointer(p + i))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}
