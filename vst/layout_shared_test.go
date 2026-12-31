package vst

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_shared_test(t *testing.T) {
	if got := unsafe.Sizeof(Note{}); got != 24 {
		t.Errorf("Sizeof(Note) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Note{}.At); got != 0 {
		t.Errorf("Offsetof(Note.At) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Note{}.Key); got != 8 {
		t.Errorf("Offsetof(Note.Key) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Note{}.Vel); got != 16 {
		t.Errorf("Offsetof(Note.Vel) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(Param{}); got != 64 {
		t.Errorf("Sizeof(Param) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Param{}.ID); got != 0 {
		t.Errorf("Offsetof(Param.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Param{}.Name); got != 8 {
		t.Errorf("Offsetof(Param.Name) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Param{}.Units); got != 24 {
		t.Errorf("Offsetof(Param.Units) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Param{}.Steps); got != 40 {
		t.Errorf("Offsetof(Param.Steps) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Param{}.Def); got != 48 {
		t.Errorf("Offsetof(Param.Def) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Param{}.Flags); got != 56 {
		t.Errorf("Offsetof(Param.Flags) = %d, want 56", got)
	}
}
