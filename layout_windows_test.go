//go:build windows

package main

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_windows_test(t *testing.T) {
	if got := unsafe.Sizeof(GUID{}); got != 16 {
		t.Errorf("Sizeof(GUID) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(GUID{}.a); got != 0 {
		t.Errorf("Offsetof(GUID.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(GUID{}.b); got != 4 {
		t.Errorf("Offsetof(GUID.b) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(GUID{}.c); got != 6 {
		t.Errorf("Offsetof(GUID.c) = %d, want 6", got)
	}
	if got := unsafe.Offsetof(GUID{}.d); got != 8 {
		t.Errorf("Offsetof(GUID.d) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(bi{}); got != 64 {
		t.Errorf("Sizeof(bi) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(bi{}.owner); got != 0 {
		t.Errorf("Offsetof(bi.owner) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bi{}.root); got != 8 {
		t.Errorf("Offsetof(bi.root) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(bi{}.name); got != 16 {
		t.Errorf("Offsetof(bi.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(bi{}.title); got != 24 {
		t.Errorf("Offsetof(bi.title) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(bi{}.flags); got != 32 {
		t.Errorf("Offsetof(bi.flags) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(bi{}.fn); got != 40 {
		t.Errorf("Offsetof(bi.fn) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(bi{}.lp); got != 48 {
		t.Errorf("Offsetof(bi.lp) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(bi{}.img); got != 56 {
		t.Errorf("Offsetof(bi.img) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(bmi{}); got != 44 {
		t.Errorf("Sizeof(bmi) = %d, want 44", got)
	}
	if got := unsafe.Offsetof(bmi{}.size); got != 0 {
		t.Errorf("Offsetof(bmi.size) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bmi{}.w); got != 4 {
		t.Errorf("Offsetof(bmi.w) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(bmi{}.h); got != 8 {
		t.Errorf("Offsetof(bmi.h) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(bmi{}.planes); got != 12 {
		t.Errorf("Offsetof(bmi.planes) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(bmi{}.bits); got != 14 {
		t.Errorf("Offsetof(bmi.bits) = %d, want 14", got)
	}
	if got := unsafe.Offsetof(bmi{}.comp); got != 16 {
		t.Errorf("Offsetof(bmi.comp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(bmi{}.image); got != 20 {
		t.Errorf("Offsetof(bmi.image) = %d, want 20", got)
	}
	if got := unsafe.Offsetof(bmi{}.xp); got != 24 {
		t.Errorf("Offsetof(bmi.xp) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(bmi{}.yp); got != 28 {
		t.Errorf("Offsetof(bmi.yp) = %d, want 28", got)
	}
	if got := unsafe.Offsetof(bmi{}.used); got != 32 {
		t.Errorf("Offsetof(bmi.used) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(bmi{}.imp); got != 36 {
		t.Errorf("Offsetof(bmi.imp) = %d, want 36", got)
	}
	if got := unsafe.Sizeof(micConv{}); got != 160 {
		t.Errorf("Sizeof(micConv) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(micConv{}.ch); got != 0 {
		t.Errorf("Offsetof(micConv.ch) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(micConv{}.size); got != 8 {
		t.Errorf("Offsetof(micConv.size) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(micConv{}.rate); got != 16 {
		t.Errorf("Offsetof(micConv.rate) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(micConv{}.float); got != 24 {
		t.Errorf("Offsetof(micConv.float) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(micConv{}.h); got != 32 {
		t.Errorf("Offsetof(micConv.h) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(micConv{}.rows); got != 40 {
		t.Errorf("Offsetof(micConv.rows) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(micConv{}.tab); got != 48 {
		t.Errorf("Offsetof(micConv.tab) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(micConv{}.past); got != 72 {
		t.Errorf("Offsetof(micConv.past) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(micConv{}.at); got != 120 {
		t.Errorf("Offsetof(micConv.at) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(micConv{}.step); got != 128 {
		t.Errorf("Offsetof(micConv.step) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(micConv{}.out); got != 136 {
		t.Errorf("Offsetof(micConv.out) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(msg{}); got != 48 {
		t.Errorf("Sizeof(msg) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(msg{}.h); got != 0 {
		t.Errorf("Offsetof(msg.h) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(msg{}.m); got != 8 {
		t.Errorf("Offsetof(msg.m) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(msg{}.wp); got != 16 {
		t.Errorf("Offsetof(msg.wp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(msg{}.lp); got != 24 {
		t.Errorf("Offsetof(msg.lp) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(msg{}.t); got != 32 {
		t.Errorf("Offsetof(msg.t) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(msg{}.x); got != 36 {
		t.Errorf("Offsetof(msg.x) = %d, want 36", got)
	}
	if got := unsafe.Offsetof(msg{}.y); got != 40 {
		t.Errorf("Offsetof(msg.y) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(ofn{}); got != 152 {
		t.Errorf("Sizeof(ofn) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(ofn{}.size); got != 0 {
		t.Errorf("Offsetof(ofn.size) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ofn{}.owner); got != 8 {
		t.Errorf("Offsetof(ofn.owner) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(ofn{}.inst); got != 16 {
		t.Errorf("Offsetof(ofn.inst) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(ofn{}.filter); got != 24 {
		t.Errorf("Offsetof(ofn.filter) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(ofn{}.custom); got != 32 {
		t.Errorf("Offsetof(ofn.custom) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(ofn{}.maxCust); got != 40 {
		t.Errorf("Offsetof(ofn.maxCust) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(ofn{}.filterIx); got != 44 {
		t.Errorf("Offsetof(ofn.filterIx) = %d, want 44", got)
	}
	if got := unsafe.Offsetof(ofn{}.file); got != 48 {
		t.Errorf("Offsetof(ofn.file) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(ofn{}.maxFile); got != 56 {
		t.Errorf("Offsetof(ofn.maxFile) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(ofn{}.fileTitle); got != 64 {
		t.Errorf("Offsetof(ofn.fileTitle) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(ofn{}.maxTitle); got != 72 {
		t.Errorf("Offsetof(ofn.maxTitle) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(ofn{}.initDir); got != 80 {
		t.Errorf("Offsetof(ofn.initDir) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(ofn{}.title); got != 88 {
		t.Errorf("Offsetof(ofn.title) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(ofn{}.flags); got != 96 {
		t.Errorf("Offsetof(ofn.flags) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(ofn{}.fileOff); got != 100 {
		t.Errorf("Offsetof(ofn.fileOff) = %d, want 100", got)
	}
	if got := unsafe.Offsetof(ofn{}.fileExt); got != 102 {
		t.Errorf("Offsetof(ofn.fileExt) = %d, want 102", got)
	}
	if got := unsafe.Offsetof(ofn{}.defExt); got != 104 {
		t.Errorf("Offsetof(ofn.defExt) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(ofn{}.custData); got != 112 {
		t.Errorf("Offsetof(ofn.custData) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(ofn{}.hook); got != 120 {
		t.Errorf("Offsetof(ofn.hook) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(ofn{}.tmpl); got != 128 {
		t.Errorf("Offsetof(ofn.tmpl) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(ofn{}.res1); got != 136 {
		t.Errorf("Offsetof(ofn.res1) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(ofn{}.res2); got != 144 {
		t.Errorf("Offsetof(ofn.res2) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(ofn{}.flagsEx); got != 148 {
		t.Errorf("Offsetof(ofn.flagsEx) = %d, want 148", got)
	}
	if got := unsafe.Sizeof(plugHost{}); got != 56 {
		t.Errorf("Sizeof(plugHost) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(plugHost{}.load); got != 0 {
		t.Errorf("Offsetof(plugHost.load) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugHost{}.open); got != 8 {
		t.Errorf("Offsetof(plugHost.open) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(plugHost{}.shut); got != 16 {
		t.Errorf("Offsetof(plugHost.shut) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(plugHost{}.die); got != 24 {
		t.Errorf("Offsetof(plugHost.die) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(plugHost{}.pump); got != 32 {
		t.Errorf("Offsetof(plugHost.pump) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(plugHost{}.loud); got != 40 {
		t.Errorf("Offsetof(plugHost.loud) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(plugHost{}.wake); got != 48 {
		t.Errorf("Offsetof(plugHost.wake) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(plugWin{}); got != 72 {
		t.Errorf("Sizeof(plugWin) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(plugWin{}.h); got != 0 {
		t.Errorf("Offsetof(plugWin.h) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugWin{}.p); got != 8 {
		t.Errorf("Offsetof(plugWin.p) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(plugWin{}.boss); got != 16 {
		t.Errorf("Offsetof(plugWin.boss) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(plugWin{}.made); got != 20 {
		t.Errorf("Offsetof(plugWin.made) = %d, want 20", got)
	}
	if got := unsafe.Offsetof(plugWin{}.style); got != 24 {
		t.Errorf("Offsetof(plugWin.style) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(plugWin{}.top); got != 32 {
		t.Errorf("Offsetof(plugWin.top) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(plugWin{}.mine); got != 33 {
		t.Errorf("Offsetof(plugWin.mine) = %d, want 33", got)
	}
	if got := unsafe.Offsetof(plugWin{}.gone); got != 34 {
		t.Errorf("Offsetof(plugWin.gone) = %d, want 34", got)
	}
	if got := unsafe.Offsetof(plugWin{}.last); got != 40 {
		t.Errorf("Offsetof(plugWin.last) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(plugWin{}.seen); got != 64 {
		t.Errorf("Offsetof(plugWin.seen) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(reRate{}); got != 72 {
		t.Errorf("Sizeof(reRate) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(reRate{}.from); got != 0 {
		t.Errorf("Offsetof(reRate.from) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(reRate{}.to); got != 8 {
		t.Errorf("Offsetof(reRate.to) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(reRate{}.h); got != 16 {
		t.Errorf("Offsetof(reRate.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(reRate{}.ph); got != 40 {
		t.Errorf("Offsetof(reRate.ph) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(reRate{}.tab); got != 48 {
		t.Errorf("Offsetof(reRate.tab) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(stream{}); got != 72 {
		t.Errorf("Sizeof(stream) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(stream{}.cl); got != 0 {
		t.Errorf("Offsetof(stream.cl) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stream{}.svc); got != 8 {
		t.Errorf("Offsetof(stream.svc) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(stream{}.ev); got != 16 {
		t.Errorf("Offsetof(stream.ev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(stream{}.frames); got != 24 {
		t.Errorf("Offsetof(stream.frames) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(stream{}.name); got != 32 {
		t.Errorf("Offsetof(stream.name) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(stream{}.lat); got != 48 {
		t.Errorf("Offsetof(stream.lat) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(stream{}.conv); got != 56 {
		t.Errorf("Offsetof(stream.conv) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(stream{}.vol); got != 64 {
		t.Errorf("Offsetof(stream.vol) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(wavefmt{}); got != 40 {
		t.Errorf("Sizeof(wavefmt) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(wavefmt{}.b); got != 0 {
		t.Errorf("Offsetof(wavefmt.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(wmsg{}); got != 48 {
		t.Errorf("Sizeof(wmsg) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(wmsg{}.hwnd); got != 0 {
		t.Errorf("Offsetof(wmsg.hwnd) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wmsg{}.msg); got != 8 {
		t.Errorf("Offsetof(wmsg.msg) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(wmsg{}.wp); got != 16 {
		t.Errorf("Offsetof(wmsg.wp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(wmsg{}.lp); got != 24 {
		t.Errorf("Offsetof(wmsg.lp) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(wmsg{}.time); got != 32 {
		t.Errorf("Offsetof(wmsg.time) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(wmsg{}.pt); got != 36 {
		t.Errorf("Offsetof(wmsg.pt) = %d, want 36", got)
	}
	if got := unsafe.Sizeof(wndclass{}); got != 80 {
		t.Errorf("Sizeof(wndclass) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(wndclass{}.size); got != 0 {
		t.Errorf("Offsetof(wndclass.size) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wndclass{}.style); got != 4 {
		t.Errorf("Offsetof(wndclass.style) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(wndclass{}.proc); got != 8 {
		t.Errorf("Offsetof(wndclass.proc) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(wndclass{}.clsExtra); got != 16 {
		t.Errorf("Offsetof(wndclass.clsExtra) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(wndclass{}.wndExtra); got != 20 {
		t.Errorf("Offsetof(wndclass.wndExtra) = %d, want 20", got)
	}
	if got := unsafe.Offsetof(wndclass{}.inst); got != 24 {
		t.Errorf("Offsetof(wndclass.inst) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(wndclass{}.icon); got != 32 {
		t.Errorf("Offsetof(wndclass.icon) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(wndclass{}.cursor); got != 40 {
		t.Errorf("Offsetof(wndclass.cursor) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(wndclass{}.bg); got != 48 {
		t.Errorf("Offsetof(wndclass.bg) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(wndclass{}.menu); got != 56 {
		t.Errorf("Offsetof(wndclass.menu) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(wndclass{}.name); got != 64 {
		t.Errorf("Offsetof(wndclass.name) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(wndclass{}.iconSm); got != 72 {
		t.Errorf("Offsetof(wndclass.iconSm) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(wpoint{}); got != 8 {
		t.Errorf("Sizeof(wpoint) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(wpoint{}.x); got != 0 {
		t.Errorf("Offsetof(wpoint.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wpoint{}.y); got != 4 {
		t.Errorf("Offsetof(wpoint.y) = %d, want 4", got)
	}
	if got := unsafe.Sizeof(wrect{}); got != 16 {
		t.Errorf("Sizeof(wrect) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(wrect{}.l); got != 0 {
		t.Errorf("Offsetof(wrect.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wrect{}.t); got != 4 {
		t.Errorf("Offsetof(wrect.t) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(wrect{}.r); got != 8 {
		t.Errorf("Offsetof(wrect.r) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(wrect{}.b); got != 12 {
		t.Errorf("Offsetof(wrect.b) = %d, want 12", got)
	}
}
