//go:build wasm

package main

import (
	"unsafe"

	apicwasm "github.com/gunawanwijaya/apic/internal/wasm"
)

var (
	buildVersion = ""
	engine       = apicwasm.NewEngine(buildVersion)
	pinned       = make(map[uint32][]byte)
)

//go:wasmexport alloc
func alloc(size uint32) uint32 {
	if size == 0 || size > apicwasm.MaxFrameBytes {
		return 0
	}
	buf := make([]byte, size)
	ptr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(buf))))
	pinned[ptr] = buf
	return ptr
}

//go:wasmexport dealloc
func dealloc(ptr, size uint32) {
	if ptr == 0 || size == 0 {
		return
	}
	delete(pinned, ptr)
}

//go:wasmexport apic_call
func apic_call(opcode, ptr, size uint32) uint64 {
	var in []byte
	if size > 0 {
		buf, ok := pinned[ptr]
		if !ok || int(size) > len(buf) {
			return packOutput(apicwasm.ErrorEnvelope("E_INVALID_PTR", "invalid input pointer or length"))
		}
		in = buf[:size]
	}
	return packOutput(engine.Call(opcode, in))
}

func packOutput(out []byte) uint64 {
	if len(out) == 0 || len(out) > apicwasm.MaxFrameBytes {
		return 0
	}
	ptr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(out))))
	pinned[ptr] = out
	return (uint64(ptr) << 32) | uint64(len(out))
}

func main() {}
