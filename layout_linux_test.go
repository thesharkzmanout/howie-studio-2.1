//go:build linux

package main

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_linux_test(t *testing.T) {
	if got := unsafe.Sizeof(lsDev{}); got != 32 {
		t.Errorf("Sizeof(lsDev) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(lsDev{}.id); got != 0 {
		t.Errorf("Offsetof(lsDev.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lsDev{}.name); got != 16 {
		t.Errorf("Offsetof(lsDev.name) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(lsTail{}); got != 8 {
		t.Errorf("Sizeof(lsTail) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(lsTail{}.w); got != 0 {
		t.Errorf("Offsetof(lsTail.w) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(xconn{}); got != 200 {
		t.Errorf("Sizeof(xconn) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(xconn{}.c); got != 0 {
		t.Errorf("Offsetof(xconn.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(xconn{}.mu); got != 16 {
		t.Errorf("Offsetof(xconn.mu) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(xconn{}.seq); got != 24 {
		t.Errorf("Offsetof(xconn.seq) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(xconn{}.wait); got != 32 {
		t.Errorf("Offsetof(xconn.wait) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(xconn{}.wmu); got != 40 {
		t.Errorf("Offsetof(xconn.wmu) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(xconn{}.ev); got != 48 {
		t.Errorf("Offsetof(xconn.ev) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(xconn{}.base); got != 56 {
		t.Errorf("Offsetof(xconn.base) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(xconn{}.mask); got != 60 {
		t.Errorf("Offsetof(xconn.mask) = %d, want 60", got)
	}
	if got := unsafe.Offsetof(xconn{}.last); got != 64 {
		t.Errorf("Offsetof(xconn.last) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(xconn{}.root); got != 68 {
		t.Errorf("Offsetof(xconn.root) = %d, want 68", got)
	}
	if got := unsafe.Offsetof(xconn{}.visual); got != 72 {
		t.Errorf("Offsetof(xconn.visual) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(xconn{}.depth); got != 76 {
		t.Errorf("Offsetof(xconn.depth) = %d, want 76", got)
	}
	if got := unsafe.Offsetof(xconn{}.white); got != 80 {
		t.Errorf("Offsetof(xconn.white) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(xconn{}.minK); got != 88 {
		t.Errorf("Offsetof(xconn.minK) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(xconn{}.maxK); got != 96 {
		t.Errorf("Offsetof(xconn.maxK) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(xconn{}.maxReq); got != 104 {
		t.Errorf("Offsetof(xconn.maxReq) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(xconn{}.big); got != 112 {
		t.Errorf("Offsetof(xconn.big) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(xconn{}.atoms); got != 120 {
		t.Errorf("Offsetof(xconn.atoms) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(xconn{}.proto); got != 128 {
		t.Errorf("Offsetof(xconn.proto) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(xconn{}.ping); got != 132 {
		t.Errorf("Offsetof(xconn.ping) = %d, want 132", got)
	}
	if got := unsafe.Offsetof(xconn{}.syms); got != 136 {
		t.Errorf("Offsetof(xconn.syms) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(xconn{}.per); got != 160 {
		t.Errorf("Offsetof(xconn.per) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(xconn{}.rend); got != 168 {
		t.Errorf("Offsetof(xconn.rend) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(xconn{}.argb); got != 172 {
		t.Errorf("Offsetof(xconn.argb) = %d, want 172", got)
	}
	if got := unsafe.Offsetof(xconn{}.out); got != 176 {
		t.Errorf("Offsetof(xconn.out) = %d, want 176", got)
	}
}
