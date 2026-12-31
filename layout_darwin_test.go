//go:build darwin

package main

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_darwin_test(t *testing.T) {
	if got := unsafe.Sizeof(macMsg{}); got != 32 {
		t.Errorf("Sizeof(macMsg) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(macMsg{}.k); got != 0 {
		t.Errorf("Offsetof(macMsg.k) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(macMsg{}.b); got != 8 {
		t.Errorf("Offsetof(macMsg.b) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(pipeBell{}); got != 8 {
		t.Errorf("Sizeof(pipeBell) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pipeBell{}.f); got != 0 {
		t.Errorf("Offsetof(pipeBell.f) = %d, want 0", got)
	}
}
