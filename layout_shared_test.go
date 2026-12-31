package main

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_shared_test(t *testing.T) {
	if got := unsafe.Sizeof(App{}); got != 4464 {
		t.Errorf("Sizeof(App) = %d, want 4464", got)
	}
	if got := unsafe.Offsetof(App{}.tk); got != 0 {
		t.Errorf("Offsetof(App.tk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(App{}.pic); got != 48 {
		t.Errorf("Offsetof(App.pic) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(App{}.picTried); got != 56 {
		t.Errorf("Offsetof(App.picTried) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(App{}.popShut); got != 64 {
		t.Errorf("Offsetof(App.popShut) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(App{}.setAt); got != 72 {
		t.Errorf("Offsetof(App.setAt) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(App{}.headOn); got != 88 {
		t.Errorf("Offsetof(App.headOn) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(App{}.more); got != 96 {
		t.Errorf("Offsetof(App.more) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(App{}.trace); got != 104 {
		t.Errorf("Offsetof(App.trace) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(App{}.traceT); got != 112 {
		t.Errorf("Offsetof(App.traceT) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(App{}.sights); got != 120 {
		t.Errorf("Offsetof(App.sights) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(App{}.waveMem); got != 128 {
		t.Errorf("Offsetof(App.waveMem) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(App{}.st); got != 136 {
		t.Errorf("Offsetof(App.st) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(App{}.scr); got != 168 {
		t.Errorf("Offsetof(App.scr) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(App{}.hs); got != 208 {
		t.Errorf("Offsetof(App.hs) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(App{}.sm); got != 248 {
		t.Errorf("Offsetof(App.sm) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(App{}.frames); got != 288 {
		t.Errorf("Offsetof(App.frames) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(App{}.faceBox); got != 296 {
		t.Errorf("Offsetof(App.faceBox) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(App{}.bl); got != 328 {
		t.Errorf("Offsetof(App.bl) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(App{}.bringing); got != 336 {
		t.Errorf("Offsetof(App.bringing) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(App{}.u); got != 440 {
		t.Errorf("Offsetof(App.u) = %d, want 440", got)
	}
	if got := unsafe.Offsetof(App{}.e); got != 448 {
		t.Errorf("Offsetof(App.e) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(App{}.P); got != 456 {
		t.Errorf("Offsetof(App.P) = %d, want 456", got)
	}
	if got := unsafe.Offsetof(App{}.path); got != 464 {
		t.Errorf("Offsetof(App.path) = %d, want 464", got)
	}
	if got := unsafe.Offsetof(App{}.W); got != 480 {
		t.Errorf("Offsetof(App.W) = %d, want 480", got)
	}
	if got := unsafe.Offsetof(App{}.H); got != 488 {
		t.Errorf("Offsetof(App.H) = %d, want 488", got)
	}
	if got := unsafe.Offsetof(App{}.t0); got != 496 {
		t.Errorf("Offsetof(App.t0) = %d, want 496", got)
	}
	if got := unsafe.Offsetof(App{}.pps); got != 504 {
		t.Errorf("Offsetof(App.pps) = %d, want 504", got)
	}
	if got := unsafe.Offsetof(App{}.sy); got != 512 {
		t.Errorf("Offsetof(App.sy) = %d, want 512", got)
	}
	if got := unsafe.Offsetof(App{}.th); got != 520 {
		t.Errorf("Offsetof(App.th) = %d, want 520", got)
	}
	if got := unsafe.Offsetof(App{}.panel); got != 528 {
		t.Errorf("Offsetof(App.panel) = %d, want 528", got)
	}
	if got := unsafe.Offsetof(App{}.tab); got != 536 {
		t.Errorf("Offsetof(App.tab) = %d, want 536", got)
	}
	if got := unsafe.Offsetof(App{}.zTo); got != 544 {
		t.Errorf("Offsetof(App.zTo) = %d, want 544", got)
	}
	if got := unsafe.Offsetof(App{}.zX); got != 552 {
		t.Errorf("Offsetof(App.zX) = %d, want 552", got)
	}
	if got := unsafe.Offsetof(App{}.zT); got != 560 {
		t.Errorf("Offsetof(App.zT) = %d, want 560", got)
	}
	if got := unsafe.Offsetof(App{}.fit); got != 568 {
		t.Errorf("Offsetof(App.fit) = %d, want 568", got)
	}
	if got := unsafe.Offsetof(App{}.glide); got != 576 {
		t.Errorf("Offsetof(App.glide) = %d, want 576", got)
	}
	if got := unsafe.Offsetof(App{}.syTo); got != 584 {
		t.Errorf("Offsetof(App.syTo) = %d, want 584", got)
	}
	if got := unsafe.Offsetof(App{}.openK); got != 592 {
		t.Errorf("Offsetof(App.openK) = %d, want 592", got)
	}
	if got := unsafe.Offsetof(App{}.woke); got != 600 {
		t.Errorf("Offsetof(App.woke) = %d, want 600", got)
	}
	if got := unsafe.Offsetof(App{}.recAt); got != 624 {
		t.Errorf("Offsetof(App.recAt) = %d, want 624", got)
	}
	if got := unsafe.Offsetof(App{}.recMic); got != 648 {
		t.Errorf("Offsetof(App.recMic) = %d, want 648", got)
	}
	if got := unsafe.Offsetof(App{}.laneEnd); got != 656 {
		t.Errorf("Offsetof(App.laneEnd) = %d, want 656", got)
	}
	if got := unsafe.Offsetof(App{}.syMax); got != 664 {
		t.Errorf("Offsetof(App.syMax) = %d, want 664", got)
	}
	if got := unsafe.Offsetof(App{}.head); got != 672 {
		t.Errorf("Offsetof(App.head) = %d, want 672", got)
	}
	if got := unsafe.Offsetof(App{}.headP); got != 680 {
		t.Errorf("Offsetof(App.headP) = %d, want 680", got)
	}
	if got := unsafe.Offsetof(App{}.headT); got != 688 {
		t.Errorf("Offsetof(App.headT) = %d, want 688", got)
	}
	if got := unsafe.Offsetof(App{}.inHold); got != 696 {
		t.Errorf("Offsetof(App.inHold) = %d, want 696", got)
	}
	if got := unsafe.Offsetof(App{}.savedAt); got != 704 {
		t.Errorf("Offsetof(App.savedAt) = %d, want 704", got)
	}
	if got := unsafe.Offsetof(App{}.stage); got != 720 {
		t.Errorf("Offsetof(App.stage) = %d, want 720", got)
	}
	if got := unsafe.Offsetof(App{}.pvTo); got != 728 {
		t.Errorf("Offsetof(App.pvTo) = %d, want 728", got)
	}
	if got := unsafe.Offsetof(App{}.pvMid); got != 736 {
		t.Errorf("Offsetof(App.pvMid) = %d, want 736", got)
	}
	if got := unsafe.Offsetof(App{}.pvY); got != 744 {
		t.Errorf("Offsetof(App.pvY) = %d, want 744", got)
	}
	if got := unsafe.Offsetof(App{}.pg); got != 752 {
		t.Errorf("Offsetof(App.pg) = %d, want 752", got)
	}
	if got := unsafe.Offsetof(App{}.pgSlot); got != 776 {
		t.Errorf("Offsetof(App.pgSlot) = %d, want 776", got)
	}
	if got := unsafe.Offsetof(App{}.pgNow); got != 784 {
		t.Errorf("Offsetof(App.pgNow) = %d, want 784", got)
	}
	if got := unsafe.Offsetof(App{}.pgLo); got != 792 {
		t.Errorf("Offsetof(App.pgLo) = %d, want 792", got)
	}
	if got := unsafe.Offsetof(App{}.pgTo); got != 800 {
		t.Errorf("Offsetof(App.pgTo) = %d, want 800", got)
	}
	if got := unsafe.Offsetof(App{}.open); got != 808 {
		t.Errorf("Offsetof(App.open) = %d, want 808", got)
	}
	if got := unsafe.Offsetof(App{}.sel); got != 816 {
		t.Errorf("Offsetof(App.sel) = %d, want 816", got)
	}
	if got := unsafe.Offsetof(App{}.clips); got != 824 {
		t.Errorf("Offsetof(App.clips) = %d, want 824", got)
	}
	if got := unsafe.Offsetof(App{}.dg); got != 832 {
		t.Errorf("Offsetof(App.dg) = %d, want 832", got)
	}
	if got := unsafe.Offsetof(App{}.auto); got != 960 {
		t.Errorf("Offsetof(App.auto) = %d, want 960", got)
	}
	if got := unsafe.Offsetof(App{}.awrite); got != 961 {
		t.Errorf("Offsetof(App.awrite) = %d, want 961", got)
	}
	if got := unsafe.Offsetof(App{}.snap); got != 968 {
		t.Errorf("Offsetof(App.snap) = %d, want 968", got)
	}
	if got := unsafe.Offsetof(App{}.magnet); got != 976 {
		t.Errorf("Offsetof(App.magnet) = %d, want 976", got)
	}
	if got := unsafe.Offsetof(App{}.pullT); got != 984 {
		t.Errorf("Offsetof(App.pullT) = %d, want 984", got)
	}
	if got := unsafe.Offsetof(App{}.pullAt); got != 992 {
		t.Errorf("Offsetof(App.pullAt) = %d, want 992", got)
	}
	if got := unsafe.Offsetof(App{}.pageT0); got != 1000 {
		t.Errorf("Offsetof(App.pageT0) = %d, want 1000", got)
	}
	if got := unsafe.Offsetof(App{}.pagePps); got != 1008 {
		t.Errorf("Offsetof(App.pagePps) = %d, want 1008", got)
	}
	if got := unsafe.Offsetof(App{}.pageIn); got != 1016 {
		t.Errorf("Offsetof(App.pageIn) = %d, want 1016", got)
	}
	if got := unsafe.Offsetof(App{}.hist); got != 1024 {
		t.Errorf("Offsetof(App.hist) = %d, want 1024", got)
	}
	if got := unsafe.Offsetof(App{}.hi); got != 1048 {
		t.Errorf("Offsetof(App.hi) = %d, want 1048", got)
	}
	if got := unsafe.Offsetof(App{}.armSel); got != 1056 {
		t.Errorf("Offsetof(App.armSel) = %d, want 1056", got)
	}
	if got := unsafe.Offsetof(App{}.armMany); got != 1064 {
		t.Errorf("Offsetof(App.armMany) = %d, want 1064", got)
	}
	if got := unsafe.Offsetof(App{}.dirty); got != 1065 {
		t.Errorf("Offsetof(App.dirty) = %d, want 1065", got)
	}
	if got := unsafe.Offsetof(App{}.saved); got != 1072 {
		t.Errorf("Offsetof(App.saved) = %d, want 1072", got)
	}
	if got := unsafe.Offsetof(App{}.unsaved); got != 1096 {
		t.Errorf("Offsetof(App.unsaved) = %d, want 1096", got)
	}
	if got := unsafe.Offsetof(App{}.job); got != 1104 {
		t.Errorf("Offsetof(App.job) = %d, want 1104", got)
	}
	if got := unsafe.Offsetof(App{}.mu); got != 1112 {
		t.Errorf("Offsetof(App.mu) = %d, want 1112", got)
	}
	if got := unsafe.Offsetof(App{}.posts); got != 1120 {
		t.Errorf("Offsetof(App.posts) = %d, want 1120", got)
	}
	if got := unsafe.Offsetof(App{}.toast); got != 1144 {
		t.Errorf("Offsetof(App.toast) = %d, want 1144", got)
	}
	if got := unsafe.Offsetof(App{}.toastT); got != 1160 {
		t.Errorf("Offsetof(App.toastT) = %d, want 1160", got)
	}
	if got := unsafe.Offsetof(App{}.cb); got != 1168 {
		t.Errorf("Offsetof(App.cb) = %d, want 1168", got)
	}
	if got := unsafe.Offsetof(App{}.cbT); got != 1192 {
		t.Errorf("Offsetof(App.cbT) = %d, want 1192", got)
	}
	if got := unsafe.Offsetof(App{}.cbPat); got != 1216 {
		t.Errorf("Offsetof(App.cbPat) = %d, want 1216", got)
	}
	if got := unsafe.Offsetof(App{}.cbTrk); got != 1240 {
		t.Errorf("Offsetof(App.cbTrk) = %d, want 1240", got)
	}
	if got := unsafe.Offsetof(App{}.cbFX); got != 1248 {
		t.Errorf("Offsetof(App.cbFX) = %d, want 1248", got)
	}
	if got := unsafe.Offsetof(App{}.rackX); got != 1272 {
		t.Errorf("Offsetof(App.rackX) = %d, want 1272", got)
	}
	if got := unsafe.Offsetof(App{}.mixX); got != 1280 {
		t.Errorf("Offsetof(App.mixX) = %d, want 1280", got)
	}
	if got := unsafe.Offsetof(App{}.barT); got != 1288 {
		t.Errorf("Offsetof(App.barT) = %d, want 1288", got)
	}
	if got := unsafe.Offsetof(App{}.stripAt); got != 1296 {
		t.Errorf("Offsetof(App.stripAt) = %d, want 1296", got)
	}
	if got := unsafe.Offsetof(App{}.mixSel); got != 1304 {
		t.Errorf("Offsetof(App.mixSel) = %d, want 1304", got)
	}
	if got := unsafe.Offsetof(App{}.mixW); got != 1312 {
		t.Errorf("Offsetof(App.mixW) = %d, want 1312", got)
	}
	if got := unsafe.Offsetof(App{}.autoSaved); got != 1320 {
		t.Errorf("Offsetof(App.autoSaved) = %d, want 1320", got)
	}
	if got := unsafe.Offsetof(App{}.up); got != 1328 {
		t.Errorf("Offsetof(App.up) = %d, want 1328", got)
	}
	if got := unsafe.Offsetof(App{}.cab); got != 1424 {
		t.Errorf("Offsetof(App.cab) = %d, want 1424", got)
	}
	if got := unsafe.Offsetof(App{}.backing); got != 1464 {
		t.Errorf("Offsetof(App.backing) = %d, want 1464", got)
	}
	if got := unsafe.Offsetof(App{}.jb); got != 1472 {
		t.Errorf("Offsetof(App.jb) = %d, want 1472", got)
	}
	if got := unsafe.Offsetof(App{}.rd); got != 1632 {
		t.Errorf("Offsetof(App.rd) = %d, want 1632", got)
	}
	if got := unsafe.Offsetof(App{}.lift); got != 1712 {
		t.Errorf("Offsetof(App.lift) = %d, want 1712", got)
	}
	if got := unsafe.Offsetof(App{}.stemOff); got != 1720 {
		t.Errorf("Offsetof(App.stemOff) = %d, want 1720", got)
	}
	if got := unsafe.Offsetof(App{}.plugShow); got != 1728 {
		t.Errorf("Offsetof(App.plugShow) = %d, want 1728", got)
	}
	if got := unsafe.Offsetof(App{}.plugShowAt); got != 1736 {
		t.Errorf("Offsetof(App.plugShowAt) = %d, want 1736", got)
	}
	if got := unsafe.Offsetof(App{}.plugAt); got != 1744 {
		t.Errorf("Offsetof(App.plugAt) = %d, want 1744", got)
	}
	if got := unsafe.Offsetof(App{}.lt); got != 1752 {
		t.Errorf("Offsetof(App.lt) = %d, want 1752", got)
	}
	if got := unsafe.Offsetof(App{}.lastCaret); got != 1808 {
		t.Errorf("Offsetof(App.lastCaret) = %d, want 1808", got)
	}
	if got := unsafe.Offsetof(App{}.hush); got != 1816 {
		t.Errorf("Offsetof(App.hush) = %d, want 1816", got)
	}
	if got := unsafe.Offsetof(App{}.atPt); got != 1824 {
		t.Errorf("Offsetof(App.atPt) = %d, want 1824", got)
	}
	if got := unsafe.Offsetof(App{}.atPtN); got != 1832 {
		t.Errorf("Offsetof(App.atPtN) = %d, want 1832", got)
	}
	if got := unsafe.Offsetof(App{}.wrote); got != 1840 {
		t.Errorf("Offsetof(App.wrote) = %d, want 1840", got)
	}
	if got := unsafe.Offsetof(App{}.eqSel); got != 1864 {
		t.Errorf("Offsetof(App.eqSel) = %d, want 1864", got)
	}
	if got := unsafe.Offsetof(App{}.notesFocus); got != 1872 {
		t.Errorf("Offsetof(App.notesFocus) = %d, want 1872", got)
	}
	if got := unsafe.Offsetof(App{}.peakDb); got != 1880 {
		t.Errorf("Offsetof(App.peakDb) = %d, want 1880", got)
	}
	if got := unsafe.Offsetof(App{}.fftc); got != 1888 {
		t.Errorf("Offsetof(App.fftc) = %d, want 1888", got)
	}
	if got := unsafe.Offsetof(App{}.specA); got != 1896 {
		t.Errorf("Offsetof(App.specA) = %d, want 1896", got)
	}
	if got := unsafe.Offsetof(App{}.specB); got != 1920 {
		t.Errorf("Offsetof(App.specB) = %d, want 1920", got)
	}
	if got := unsafe.Offsetof(App{}.live); got != 1944 {
		t.Errorf("Offsetof(App.live) = %d, want 1944", got)
	}
	if got := unsafe.Offsetof(App{}.quitting); got != 1992 {
		t.Errorf("Offsetof(App.quitting) = %d, want 1992", got)
	}
	if got := unsafe.Offsetof(App{}.clipHot); got != 2000 {
		t.Errorf("Offsetof(App.clipHot) = %d, want 2000", got)
	}
	if got := unsafe.Offsetof(App{}.clipView); got != 2008 {
		t.Errorf("Offsetof(App.clipView) = %d, want 2008", got)
	}
	if got := unsafe.Offsetof(App{}.hello); got != 2088 {
		t.Errorf("Offsetof(App.hello) = %d, want 2088", got)
	}
	if got := unsafe.Offsetof(App{}.mstAdv); got != 2096 {
		t.Errorf("Offsetof(App.mstAdv) = %d, want 2096", got)
	}
	if got := unsafe.Offsetof(App{}.pb); got != 2104 {
		t.Errorf("Offsetof(App.pb) = %d, want 2104", got)
	}
	if got := unsafe.Offsetof(App{}.fb); got != 2152 {
		t.Errorf("Offsetof(App.fb) = %d, want 2152", got)
	}
	if got := unsafe.Offsetof(App{}.b); got != 2192 {
		t.Errorf("Offsetof(App.b) = %d, want 2192", got)
	}
	if got := unsafe.Offsetof(App{}.ph); got != 2328 {
		t.Errorf("Offsetof(App.ph) = %d, want 2328", got)
	}
	if got := unsafe.Offsetof(App{}.ply); got != 2832 {
		t.Errorf("Offsetof(App.ply) = %d, want 2832", got)
	}
	if got := unsafe.Offsetof(App{}.rl); got != 2952 {
		t.Errorf("Offsetof(App.rl) = %d, want 2952", got)
	}
	if got := unsafe.Offsetof(App{}.dr); got != 3336 {
		t.Errorf("Offsetof(App.dr) = %d, want 3336", got)
	}
	if got := unsafe.Offsetof(App{}.pd); got != 3424 {
		t.Errorf("Offsetof(App.pd) = %d, want 3424", got)
	}
	if got := unsafe.Offsetof(App{}.syn); got != 3544 {
		t.Errorf("Offsetof(App.syn) = %d, want 3544", got)
	}
	if got := unsafe.Offsetof(App{}.sp); got != 3632 {
		t.Errorf("Offsetof(App.sp) = %d, want 3632", got)
	}
	if got := unsafe.Offsetof(App{}.hm); got != 3784 {
		t.Errorf("Offsetof(App.hm) = %d, want 3784", got)
	}
	if got := unsafe.Offsetof(App{}.vx); got != 3992 {
		t.Errorf("Offsetof(App.vx) = %d, want 3992", got)
	}
	if got := unsafe.Offsetof(App{}.lp); got != 4304 {
		t.Errorf("Offsetof(App.lp) = %d, want 4304", got)
	}
	if got := unsafe.Offsetof(App{}.cbPad); got != 4392 {
		t.Errorf("Offsetof(App.cbPad) = %d, want 4392", got)
	}
	if got := unsafe.Offsetof(App{}.midiTo); got != 4400 {
		t.Errorf("Offsetof(App.midiTo) = %d, want 4400", got)
	}
	if got := unsafe.Offsetof(App{}.on); got != 4408 {
		t.Errorf("Offsetof(App.on) = %d, want 4408", got)
	}
	if got := unsafe.Offsetof(App{}.onTrk); got != 4416 {
		t.Errorf("Offsetof(App.onTrk) = %d, want 4416", got)
	}
	if got := unsafe.Offsetof(App{}.prevChain); got != 4424 {
		t.Errorf("Offsetof(App.prevChain) = %d, want 4424", got)
	}
	if got := unsafe.Offsetof(App{}.prevName); got != 4448 {
		t.Errorf("Offsetof(App.prevName) = %d, want 4448", got)
	}
	if got := unsafe.Sizeof(CKnob{}); got != 48 {
		t.Errorf("Sizeof(CKnob) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(CKnob{}.Name); got != 0 {
		t.Errorf("Offsetof(CKnob.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(CKnob{}.Def); got != 16 {
		t.Errorf("Offsetof(CKnob.Def) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(CKnob{}.Maps); got != 24 {
		t.Errorf("Offsetof(CKnob.Maps) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(Canvas{}); got != 120 {
		t.Errorf("Sizeof(Canvas) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Canvas{}.W); got != 0 {
		t.Errorf("Offsetof(Canvas.W) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Canvas{}.H); got != 8 {
		t.Errorf("Offsetof(Canvas.H) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Canvas{}.Pix); got != 16 {
		t.Errorf("Offsetof(Canvas.Pix) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Canvas{}.S); got != 40 {
		t.Errorf("Offsetof(Canvas.S) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Canvas{}.clip); got != 48 {
		t.Errorf("Offsetof(Canvas.clip) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Canvas{}.stack); got != 80 {
		t.Errorf("Offsetof(Canvas.stack) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Canvas{}.off); got != 104 {
		t.Errorf("Offsetof(Canvas.off) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Canvas{}.l); got != 112 {
		t.Errorf("Offsetof(Canvas.l) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(Clip{}); got != 224 {
		t.Errorf("Sizeof(Clip) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(Clip{}.ID); got != 0 {
		t.Errorf("Offsetof(Clip.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Clip{}.Src); got != 8 {
		t.Errorf("Offsetof(Clip.Src) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Clip{}.Name); got != 16 {
		t.Errorf("Offsetof(Clip.Name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Clip{}.Start); got != 32 {
		t.Errorf("Offsetof(Clip.Start) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Clip{}.Off); got != 40 {
		t.Errorf("Offsetof(Clip.Off) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Clip{}.Len); got != 48 {
		t.Errorf("Offsetof(Clip.Len) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Clip{}.Gain); got != 56 {
		t.Errorf("Offsetof(Clip.Gain) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Clip{}.FadeIn); got != 64 {
		t.Errorf("Offsetof(Clip.FadeIn) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Clip{}.FadeOut); got != 72 {
		t.Errorf("Offsetof(Clip.FadeOut) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Clip{}.Pitch); got != 80 {
		t.Errorf("Offsetof(Clip.Pitch) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Clip{}.Rate); got != 88 {
		t.Errorf("Offsetof(Clip.Rate) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Clip{}.Det); got != 96 {
		t.Errorf("Offsetof(Clip.Det) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Clip{}.Rev); got != 104 {
		t.Errorf("Offsetof(Clip.Rev) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Clip{}.Mute); got != 105 {
		t.Errorf("Offsetof(Clip.Mute) = %d, want 105", got)
	}
	if got := unsafe.Offsetof(Clip{}.Loop); got != 112 {
		t.Errorf("Offsetof(Clip.Loop) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Clip{}.Takes); got != 120 {
		t.Errorf("Offsetof(Clip.Takes) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Clip{}.Take); got != 144 {
		t.Errorf("Offsetof(Clip.Take) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Clip{}.Notes); got != 152 {
		t.Errorf("Offsetof(Clip.Notes) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(Clip{}.Pat); got != 176 {
		t.Errorf("Offsetof(Clip.Pat) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(Clip{}.Beat); got != 184 {
		t.Errorf("Offsetof(Clip.Beat) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(Clip{}.Vox); got != 192 {
		t.Errorf("Offsetof(Clip.Vox) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Clip{}.VoxSrc); got != 216 {
		t.Errorf("Offsetof(Clip.VoxSrc) = %d, want 216", got)
	}
	if got := unsafe.Sizeof(CustomFx{}); got != 120 {
		t.Errorf("Sizeof(CustomFx) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.ID); got != 0 {
		t.Errorf("Offsetof(CustomFx.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Name); got != 16 {
		t.Errorf("Offsetof(CustomFx.Name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Desc); got != 32 {
		t.Errorf("Offsetof(CustomFx.Desc) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Cat); got != 48 {
		t.Errorf("Offsetof(CustomFx.Cat) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Chain); got != 64 {
		t.Errorf("Offsetof(CustomFx.Chain) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Knobs); got != 88 {
		t.Errorf("Offsetof(CustomFx.Knobs) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(CustomFx{}.Ver); got != 112 {
		t.Errorf("Offsetof(CustomFx.Ver) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(Duck{}); got != 48 {
		t.Errorf("Sizeof(Duck) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Duck{}.From); got != 0 {
		t.Errorf("Offsetof(Duck.From) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Duck{}.Amt); got != 8 {
		t.Errorf("Offsetof(Duck.Amt) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Duck{}.Rel); got != 16 {
		t.Errorf("Offsetof(Duck.Rel) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Duck{}.Att); got != 24 {
		t.Errorf("Offsetof(Duck.Att) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Duck{}.Trig); got != 32 {
		t.Errorf("Offsetof(Duck.Trig) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Duck{}.Low); got != 40 {
		t.Errorf("Offsetof(Duck.Low) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(Engine{}); got != 18200 {
		t.Errorf("Sizeof(Engine) = %d, want 18200", got)
	}
	if got := unsafe.Offsetof(Engine{}.border); got != 0 {
		t.Errorf("Offsetof(Engine.border) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Engine{}.mu); got != 24 {
		t.Errorf("Offsetof(Engine.mu) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Engine{}.P); got != 32 {
		t.Errorf("Offsetof(Engine.P) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Engine{}.playing); got != 40 {
		t.Errorf("Offsetof(Engine.playing) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Engine{}.rec); got != 41 {
		t.Errorf("Offsetof(Engine.rec) = %d, want 41", got)
	}
	if got := unsafe.Offsetof(Engine{}.pos); got != 48 {
		t.Errorf("Offsetof(Engine.pos) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Engine{}.startAt); got != 56 {
		t.Errorf("Offsetof(Engine.startAt) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Engine{}.met); got != 64 {
		t.Errorf("Offsetof(Engine.met) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Engine{}.metVol); got != 72 {
		t.Errorf("Offsetof(Engine.metVol) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Engine{}.count); got != 80 {
		t.Errorf("Offsetof(Engine.count) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Engine{}.countN); got != 88 {
		t.Errorf("Offsetof(Engine.countN) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Engine{}.countIn); got != 96 {
		t.Errorf("Offsetof(Engine.countIn) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Engine{}.twoBars); got != 97 {
		t.Errorf("Offsetof(Engine.twoBars) = %d, want 97", got)
	}
	if got := unsafe.Offsetof(Engine{}.mst); got != 104 {
		t.Errorf("Offsetof(Engine.mst) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Engine{}.pdc); got != 112 {
		t.Errorf("Offsetof(Engine.pdc) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Engine{}.load); got != 120 {
		t.Errorf("Offsetof(Engine.load) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Engine{}.l); got != 128 {
		t.Errorf("Offsetof(Engine.l) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Engine{}.r); got != 640 {
		t.Errorf("Offsetof(Engine.r) = %d, want 640", got)
	}
	if got := unsafe.Offsetof(Engine{}.dl); got != 1152 {
		t.Errorf("Offsetof(Engine.dl) = %d, want 1152", got)
	}
	if got := unsafe.Offsetof(Engine{}.mph); got != 1168 {
		t.Errorf("Offsetof(Engine.mph) = %d, want 1168", got)
	}
	if got := unsafe.Offsetof(Engine{}.menv); got != 1176 {
		t.Errorf("Offsetof(Engine.menv) = %d, want 1176", got)
	}
	if got := unsafe.Offsetof(Engine{}.mf); got != 1184 {
		t.Errorf("Offsetof(Engine.mf) = %d, want 1184", got)
	}
	if got := unsafe.Offsetof(Engine{}.offline); got != 1192 {
		t.Errorf("Offsetof(Engine.offline) = %d, want 1192", got)
	}
	if got := unsafe.Offsetof(Engine{}.later); got != 1200 {
		t.Errorf("Offsetof(Engine.later) = %d, want 1200", got)
	}
	if got := unsafe.Offsetof(Engine{}.job); got != 1208 {
		t.Errorf("Offsetof(Engine.job) = %d, want 1208", got)
	}
	if got := unsafe.Offsetof(Engine{}.crew); got != 1368 {
		t.Errorf("Offsetof(Engine.crew) = %d, want 1368", got)
	}
	if got := unsafe.Offsetof(Engine{}.pl); got != 1376 {
		t.Errorf("Offsetof(Engine.pl) = %d, want 1376", got)
	}
	if got := unsafe.Offsetof(Engine{}.inMu); got != 1384 {
		t.Errorf("Offsetof(Engine.inMu) = %d, want 1384", got)
	}
	if got := unsafe.Offsetof(Engine{}.ring); got != 1392 {
		t.Errorf("Offsetof(Engine.ring) = %d, want 1392", got)
	}
	if got := unsafe.Offsetof(Engine{}.rw); got != 1416 {
		t.Errorf("Offsetof(Engine.rw) = %d, want 1416", got)
	}
	if got := unsafe.Offsetof(Engine{}.rr); got != 1424 {
		t.Errorf("Offsetof(Engine.rr) = %d, want 1424", got)
	}
	if got := unsafe.Offsetof(Engine{}.inPk); got != 1432 {
		t.Errorf("Offsetof(Engine.inPk) = %d, want 1432", got)
	}
	if got := unsafe.Offsetof(Engine{}.inCut); got != 1448 {
		t.Errorf("Offsetof(Engine.inCut) = %d, want 1448", got)
	}
	if got := unsafe.Offsetof(Engine{}.top); got != 1512 {
		t.Errorf("Offsetof(Engine.top) = %d, want 1512", got)
	}
	if got := unsafe.Offsetof(Engine{}.inAt); got != 1520 {
		t.Errorf("Offsetof(Engine.inAt) = %d, want 1520", got)
	}
	if got := unsafe.Offsetof(Engine{}.side); got != 1528 {
		t.Errorf("Offsetof(Engine.side) = %d, want 1528", got)
	}
	if got := unsafe.Offsetof(Engine{}.lone); got != 1544 {
		t.Errorf("Offsetof(Engine.lone) = %d, want 1544", got)
	}
	if got := unsafe.Offsetof(Engine{}.recBuf); got != 1552 {
		t.Errorf("Offsetof(Engine.recBuf) = %d, want 1552", got)
	}
	if got := unsafe.Offsetof(Engine{}.recOn); got != 1576 {
		t.Errorf("Offsetof(Engine.recOn) = %d, want 1576", got)
	}
	if got := unsafe.Offsetof(Engine{}.padOn); got != 1577 {
		t.Errorf("Offsetof(Engine.padOn) = %d, want 1577", got)
	}
	if got := unsafe.Offsetof(Engine{}.padBuf); got != 1584 {
		t.Errorf("Offsetof(Engine.padBuf) = %d, want 1584", got)
	}
	if got := unsafe.Offsetof(Engine{}.recStart); got != 1608 {
		t.Errorf("Offsetof(Engine.recStart) = %d, want 1608", got)
	}
	if got := unsafe.Offsetof(Engine{}.recWrap); got != 1616 {
		t.Errorf("Offsetof(Engine.recWrap) = %d, want 1616", got)
	}
	if got := unsafe.Offsetof(Engine{}.recBase); got != 1624 {
		t.Errorf("Offsetof(Engine.recBase) = %d, want 1624", got)
	}
	if got := unsafe.Offsetof(Engine{}.outLat); got != 1632 {
		t.Errorf("Offsetof(Engine.outLat) = %d, want 1632", got)
	}
	if got := unsafe.Offsetof(Engine{}.hush); got != 1640 {
		t.Errorf("Offsetof(Engine.hush) = %d, want 1640", got)
	}
	if got := unsafe.Offsetof(Engine{}.nap); got != 1648 {
		t.Errorf("Offsetof(Engine.nap) = %d, want 1648", got)
	}
	if got := unsafe.Offsetof(Engine{}.inLat); got != 1656 {
		t.Errorf("Offsetof(Engine.inLat) = %d, want 1656", got)
	}
	if got := unsafe.Offsetof(Engine{}.recOff); got != 1664 {
		t.Errorf("Offsetof(Engine.recOff) = %d, want 1664", got)
	}
	if got := unsafe.Offsetof(Engine{}.probe); got != 1672 {
		t.Errorf("Offsetof(Engine.probe) = %d, want 1672", got)
	}
	if got := unsafe.Offsetof(Engine{}.tunerBuf); got != 1680 {
		t.Errorf("Offsetof(Engine.tunerBuf) = %d, want 1680", got)
	}
	if got := unsafe.Offsetof(Engine{}.tunerN); got != 1704 {
		t.Errorf("Offsetof(Engine.tunerN) = %d, want 1704", got)
	}
	if got := unsafe.Offsetof(Engine{}.spec); got != 1712 {
		t.Errorf("Offsetof(Engine.spec) = %d, want 1712", got)
	}
	if got := unsafe.Offsetof(Engine{}.specN); got != 9904 {
		t.Errorf("Offsetof(Engine.specN) = %d, want 9904", got)
	}
	if got := unsafe.Offsetof(Engine{}.specPre); got != 9912 {
		t.Errorf("Offsetof(Engine.specPre) = %d, want 9912", got)
	}
	if got := unsafe.Offsetof(Engine{}.specTrk); got != 18104 {
		t.Errorf("Offsetof(Engine.specTrk) = %d, want 18104", got)
	}
	if got := unsafe.Offsetof(Engine{}.specSlot); got != 18112 {
		t.Errorf("Offsetof(Engine.specSlot) = %d, want 18112", got)
	}
	if got := unsafe.Offsetof(Engine{}.prev); got != 18120 {
		t.Errorf("Offsetof(Engine.prev) = %d, want 18120", got)
	}
	if got := unsafe.Offsetof(Engine{}.prevPos); got != 18128 {
		t.Errorf("Offsetof(Engine.prevPos) = %d, want 18128", got)
	}
	if got := unsafe.Offsetof(Engine{}.xruns); got != 18136 {
		t.Errorf("Offsetof(Engine.xruns) = %d, want 18136", got)
	}
	if got := unsafe.Offsetof(Engine{}.notedMu); got != 18144 {
		t.Errorf("Offsetof(Engine.notedMu) = %d, want 18144", got)
	}
	if got := unsafe.Offsetof(Engine{}.noted); got != 18152 {
		t.Errorf("Offsetof(Engine.noted) = %d, want 18152", got)
	}
	if got := unsafe.Offsetof(Engine{}.stamp); got != 18176 {
		t.Errorf("Offsetof(Engine.stamp) = %d, want 18176", got)
	}
	if got := unsafe.Sizeof(FFT{}); got != 80 {
		t.Errorf("Sizeof(FFT) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(FFT{}.n); got != 0 {
		t.Errorf("Offsetof(FFT.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(FFT{}.cs); got != 8 {
		t.Errorf("Offsetof(FFT.cs) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(FFT{}.sn); got != 32 {
		t.Errorf("Offsetof(FFT.sn) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(FFT{}.rev); got != 56 {
		t.Errorf("Offsetof(FFT.rev) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(Font{}); got != 96 {
		t.Errorf("Sizeof(Font) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Font{}.d); got != 0 {
		t.Errorf("Offsetof(Font.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Font{}.glyf); got != 24 {
		t.Errorf("Offsetof(Font.glyf) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Font{}.loca); got != 32 {
		t.Errorf("Offsetof(Font.loca) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Font{}.hmtx); got != 40 {
		t.Errorf("Offsetof(Font.hmtx) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Font{}.cmap); got != 48 {
		t.Errorf("Offsetof(Font.cmap) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Font{}.upem); got != 56 {
		t.Errorf("Offsetof(Font.upem) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Font{}.nh); got != 64 {
		t.Errorf("Offsetof(Font.nh) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Font{}.long); got != 72 {
		t.Errorf("Offsetof(Font.long) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Font{}.cache); got != 80 {
		t.Errorf("Offsetof(Font.cache) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Font{}.adv); got != 88 {
		t.Errorf("Offsetof(Font.adv) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(FxCtx{}); got != 112 {
		t.Errorf("Sizeof(FxCtx) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.BPM); got != 0 {
		t.Errorf("Offsetof(FxCtx.BPM) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Pos); got != 8 {
		t.Errorf("Offsetof(FxCtx.Pos) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Playing); got != 16 {
		t.Errorf("Offsetof(FxCtx.Playing) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.SL); got != 24 {
		t.Errorf("Offsetof(FxCtx.SL) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.SR); got != 48 {
		t.Errorf("Offsetof(FxCtx.SR) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Key); got != 72 {
		t.Errorf("Offsetof(FxCtx.Key) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Scale); got != 80 {
		t.Errorf("Offsetof(FxCtx.Scale) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Sig); got != 88 {
		t.Errorf("Offsetof(FxCtx.Sig) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Src); got != 96 {
		t.Errorf("Offsetof(FxCtx.Src) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Live); got != 104 {
		t.Errorf("Offsetof(FxCtx.Live) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(FxCtx{}.Mon); got != 105 {
		t.Errorf("Offsetof(FxCtx.Mon) = %d, want 105", got)
	}
	if got := unsafe.Sizeof(FxDef{}); got != 136 {
		t.Errorf("Sizeof(FxDef) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(FxDef{}.ID); got != 0 {
		t.Errorf("Offsetof(FxDef.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Name); got != 16 {
		t.Errorf("Offsetof(FxDef.Name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Cat); got != 32 {
		t.Errorf("Offsetof(FxDef.Cat) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Desc); got != 48 {
		t.Errorf("Offsetof(FxDef.Desc) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(FxDef{}.P); got != 64 {
		t.Errorf("Offsetof(FxDef.P) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(FxDef{}.New); got != 88 {
		t.Errorf("Offsetof(FxDef.New) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(FxDef{}.SC); got != 96 {
		t.Errorf("Offsetof(FxDef.SC) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Custom); got != 104 {
		t.Errorf("Offsetof(FxDef.Custom) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Old); got != 112 {
		t.Errorf("Offsetof(FxDef.Old) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Plug); got != 120 {
		t.Errorf("Offsetof(FxDef.Plug) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(FxDef{}.Lost); got != 128 {
		t.Errorf("Offsetof(FxDef.Lost) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(FxState{}); got != 64 {
		t.Errorf("Sizeof(FxState) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(FxState{}.Type); got != 0 {
		t.Errorf("Offsetof(FxState.Type) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(FxState{}.Off); got != 16 {
		t.Errorf("Offsetof(FxState.Off) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(FxState{}.Mix); got != 24 {
		t.Errorf("Offsetof(FxState.Mix) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(FxState{}.P); got != 32 {
		t.Errorf("Offsetof(FxState.P) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(FxState{}.Look); got != 40 {
		t.Errorf("Offsetof(FxState.Look) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(FxState{}.Plug); got != 56 {
		t.Errorf("Offsetof(FxState.Plug) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(ImportOpts{}); got != 4 {
		t.Errorf("Sizeof(ImportOpts) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ImportOpts{}.Levels); got != 0 {
		t.Errorf("Offsetof(ImportOpts.Levels) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ImportOpts{}.Effects); got != 1 {
		t.Errorf("Offsetof(ImportOpts.Effects) = %d, want 1", got)
	}
	if got := unsafe.Offsetof(ImportOpts{}.Tempo); got != 2 {
		t.Errorf("Offsetof(ImportOpts.Tempo) = %d, want 2", got)
	}
	if got := unsafe.Offsetof(ImportOpts{}.Exact); got != 3 {
		t.Errorf("Offsetof(ImportOpts.Exact) = %d, want 3", got)
	}
	if got := unsafe.Sizeof(ImportReport{}); got != 32 {
		t.Errorf("Sizeof(ImportReport) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(ImportReport{}.Notes); got != 0 {
		t.Errorf("Offsetof(ImportReport.Notes) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ImportReport{}.NoPads); got != 24 {
		t.Errorf("Offsetof(ImportReport.NoPads) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(ImportSet{}); got != 200 {
		t.Errorf("Sizeof(ImportSet) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Name); got != 0 {
		t.Errorf("Offsetof(ImportSet.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Audio); got != 16 {
		t.Errorf("Offsetof(ImportSet.Audio) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.JSON); got != 40 {
		t.Errorf("Offsetof(ImportSet.JSON) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Tmp); got != 64 {
		t.Errorf("Offsetof(ImportSet.Tmp) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Skip); got != 80 {
		t.Errorf("Offsetof(ImportSet.Skip) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.FL); got != 104 {
		t.Errorf("Offsetof(ImportSet.FL) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Dir); got != 128 {
		t.Errorf("Offsetof(ImportSet.Dir) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Exact); got != 144 {
		t.Errorf("Offsetof(ImportSet.Exact) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.ID); got != 152 {
		t.Errorf("Offsetof(ImportSet.ID) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Mod); got != 168 {
		t.Errorf("Offsetof(ImportSet.Mod) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(ImportSet{}.Lost); got != 192 {
		t.Errorf("Offsetof(ImportSet.Lost) = %d, want 192", got)
	}
	if got := unsafe.Sizeof(Input{}); got != 144 {
		t.Errorf("Sizeof(Input) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Input{}.MX); got != 0 {
		t.Errorf("Offsetof(Input.MX) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Input{}.MY); got != 8 {
		t.Errorf("Offsetof(Input.MY) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Input{}.Down); got != 16 {
		t.Errorf("Offsetof(Input.Down) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Input{}.Hit); got != 19 {
		t.Errorf("Offsetof(Input.Hit) = %d, want 19", got)
	}
	if got := unsafe.Offsetof(Input{}.Up); got != 22 {
		t.Errorf("Offsetof(Input.Up) = %d, want 22", got)
	}
	if got := unsafe.Offsetof(Input{}.Dbl); got != 25 {
		t.Errorf("Offsetof(Input.Dbl) = %d, want 25", got)
	}
	if got := unsafe.Offsetof(Input{}.Wheel); got != 32 {
		t.Errorf("Offsetof(Input.Wheel) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Input{}.HWheel); got != 40 {
		t.Errorf("Offsetof(Input.HWheel) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Input{}.Tall); got != 48 {
		t.Errorf("Offsetof(Input.Tall) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Input{}.Shift); got != 56 {
		t.Errorf("Offsetof(Input.Shift) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Input{}.Ctrl); got != 57 {
		t.Errorf("Offsetof(Input.Ctrl) = %d, want 57", got)
	}
	if got := unsafe.Offsetof(Input{}.Alt); got != 58 {
		t.Errorf("Offsetof(Input.Alt) = %d, want 58", got)
	}
	if got := unsafe.Offsetof(Input{}.Keys); got != 64 {
		t.Errorf("Offsetof(Input.Keys) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Input{}.Text); got != 88 {
		t.Errorf("Offsetof(Input.Text) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Input{}.Drop); got != 112 {
		t.Errorf("Offsetof(Input.Drop) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Input{}.Over); got != 136 {
		t.Errorf("Offsetof(Input.Over) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(Inst{}); got != 192 {
		t.Errorf("Sizeof(Inst) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Inst{}.Kind); got != 0 {
		t.Errorf("Offsetof(Inst.Kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Inst{}.Snd); got != 8 {
		t.Errorf("Offsetof(Inst.Snd) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Inst{}.Pads); got != 24 {
		t.Errorf("Offsetof(Inst.Pads) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Inst{}.Pats); got != 48 {
		t.Errorf("Offsetof(Inst.Pats) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Inst{}.Kit); got != 72 {
		t.Errorf("Offsetof(Inst.Kit) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Inst{}.Cur); got != 88 {
		t.Errorf("Offsetof(Inst.Cur) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Inst{}.Oct); got != 96 {
		t.Errorf("Offsetof(Inst.Oct) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Inst{}.Det); got != 104 {
		t.Errorf("Offsetof(Inst.Det) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Inst{}.Slide); got != 112 {
		t.Errorf("Offsetof(Inst.Slide) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Inst{}.Smart); got != 113 {
		t.Errorf("Offsetof(Inst.Smart) = %d, want 113", got)
	}
	if got := unsafe.Offsetof(Inst{}.Chord); got != 120 {
		t.Errorf("Offsetof(Inst.Chord) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Inst{}.Spread); got != 128 {
		t.Errorf("Offsetof(Inst.Spread) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Inst{}.Strum); got != 136 {
		t.Errorf("Offsetof(Inst.Strum) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(Inst{}.StrumWay); got != 144 {
		t.Errorf("Offsetof(Inst.StrumWay) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Inst{}.Arp); got != 152 {
		t.Errorf("Offsetof(Inst.Arp) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(Inst{}.ArpDiv); got != 160 {
		t.Errorf("Offsetof(Inst.ArpDiv) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(Inst{}.ArpOct); got != 168 {
		t.Errorf("Offsetof(Inst.ArpOct) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Inst{}.Plug); got != 176 {
		t.Errorf("Offsetof(Inst.Plug) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(Inst{}.pfx); got != 184 {
		t.Errorf("Offsetof(Inst.pfx) = %d, want 184", got)
	}
	if got := unsafe.Sizeof(KnobMap{}); got != 40 {
		t.Errorf("Sizeof(KnobMap) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(KnobMap{}.Slot); got != 0 {
		t.Errorf("Offsetof(KnobMap.Slot) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(KnobMap{}.Param); got != 8 {
		t.Errorf("Offsetof(KnobMap.Param) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(KnobMap{}.Lo); got != 24 {
		t.Errorf("Offsetof(KnobMap.Lo) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(KnobMap{}.Hi); got != 32 {
		t.Errorf("Offsetof(KnobMap.Hi) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(Lane{}); got != 72 {
		t.Errorf("Sizeof(Lane) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Lane{}.Target); got != 0 {
		t.Errorf("Offsetof(Lane.Target) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Lane{}.Pts); got != 16 {
		t.Errorf("Offsetof(Lane.Pts) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Lane{}.Off); got != 40 {
		t.Errorf("Offsetof(Lane.Off) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Lane{}.now); got != 48 {
		t.Errorf("Offsetof(Lane.now) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Lane{}.next); got != 56 {
		t.Errorf("Offsetof(Lane.next) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Lane{}.moving); got != 64 {
		t.Errorf("Offsetof(Lane.moving) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(MI{}); got != 48 {
		t.Errorf("Sizeof(MI) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(MI{}.S); got != 0 {
		t.Errorf("Offsetof(MI.S) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(MI{}.K); got != 16 {
		t.Errorf("Offsetof(MI.K) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(MI{}.On); got != 32 {
		t.Errorf("Offsetof(MI.On) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(MI{}.Dis); got != 33 {
		t.Errorf("Offsetof(MI.Dis) = %d, want 33", got)
	}
	if got := unsafe.Offsetof(MI{}.Sep); got != 34 {
		t.Errorf("Offsetof(MI.Sep) = %d, want 34", got)
	}
	if got := unsafe.Offsetof(MI{}.Head); got != 35 {
		t.Errorf("Offsetof(MI.Head) = %d, want 35", got)
	}
	if got := unsafe.Offsetof(MI{}.F); got != 40 {
		t.Errorf("Offsetof(MI.F) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(Marker{}); got != 24 {
		t.Errorf("Sizeof(Marker) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Marker{}.T); got != 0 {
		t.Errorf("Offsetof(Marker.T) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Marker{}.N); got != 8 {
		t.Errorf("Offsetof(Marker.N) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(Master{}); got != 120 {
		t.Errorf("Sizeof(Master) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Master{}.On); got != 0 {
		t.Errorf("Offsetof(Master.On) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Master{}.Style); got != 8 {
		t.Errorf("Offsetof(Master.Style) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Master{}.Intensity); got != 16 {
		t.Errorf("Offsetof(Master.Intensity) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Master{}.Low); got != 24 {
		t.Errorf("Offsetof(Master.Low) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Master{}.Mid); got != 32 {
		t.Errorf("Offsetof(Master.Mid) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Master{}.High); got != 40 {
		t.Errorf("Offsetof(Master.High) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Master{}.Width); got != 48 {
		t.Errorf("Offsetof(Master.Width) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Master{}.Loud); got != 56 {
		t.Errorf("Offsetof(Master.Loud) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Master{}.Match); got != 64 {
		t.Errorf("Offsetof(Master.Match) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Master{}.MatchAmt); got != 88 {
		t.Errorf("Offsetof(Master.MatchAmt) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Master{}.MatchName); got != 96 {
		t.Errorf("Offsetof(Master.MatchName) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Master{}.moves); got != 112 {
		t.Errorf("Offsetof(Master.moves) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(Note{}); got != 40 {
		t.Errorf("Sizeof(Note) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Note{}.T); got != 0 {
		t.Errorf("Offsetof(Note.T) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Note{}.D); got != 8 {
		t.Errorf("Offsetof(Note.D) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Note{}.P); got != 16 {
		t.Errorf("Offsetof(Note.P) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Note{}.V); got != 24 {
		t.Errorf("Offsetof(Note.V) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Note{}.S); got != 32 {
		t.Errorf("Offsetof(Note.S) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Note{}.sel); got != 33 {
		t.Errorf("Offsetof(Note.sel) = %d, want 33", got)
	}
	if got := unsafe.Sizeof(PD{}); got != 88 {
		t.Errorf("Sizeof(PD) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(PD{}.N); got != 0 {
		t.Errorf("Offsetof(PD.N) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(PD{}.Min); got != 16 {
		t.Errorf("Offsetof(PD.Min) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(PD{}.Max); got != 24 {
		t.Errorf("Offsetof(PD.Max) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(PD{}.Def); got != 32 {
		t.Errorf("Offsetof(PD.Def) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(PD{}.U); got != 40 {
		t.Errorf("Offsetof(PD.U) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(PD{}.Log); got != 56 {
		t.Errorf("Offsetof(PD.Log) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(PD{}.Vol); got != 57 {
		t.Errorf("Offsetof(PD.Vol) = %d, want 57", got)
	}
	if got := unsafe.Offsetof(PD{}.Opt); got != 64 {
		t.Errorf("Offsetof(PD.Opt) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(Pad{}); got != 136 {
		t.Errorf("Sizeof(Pad) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(Pad{}.Src); got != 0 {
		t.Errorf("Offsetof(Pad.Src) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Pad{}.Name); got != 8 {
		t.Errorf("Offsetof(Pad.Name) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Pad{}.Color); got != 24 {
		t.Errorf("Offsetof(Pad.Color) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Pad{}.Vol); got != 32 {
		t.Errorf("Offsetof(Pad.Vol) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Pad{}.Pan); got != 40 {
		t.Errorf("Offsetof(Pad.Pan) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Pad{}.Pitch); got != 48 {
		t.Errorf("Offsetof(Pad.Pitch) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Pad{}.Fine); got != 56 {
		t.Errorf("Offsetof(Pad.Fine) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Pad{}.Atk); got != 64 {
		t.Errorf("Offsetof(Pad.Atk) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Pad{}.Rel); got != 72 {
		t.Errorf("Offsetof(Pad.Rel) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Pad{}.Tone); got != 80 {
		t.Errorf("Offsetof(Pad.Tone) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Pad{}.A); got != 88 {
		t.Errorf("Offsetof(Pad.A) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Pad{}.B); got != 96 {
		t.Errorf("Offsetof(Pad.B) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Pad{}.Mode); got != 104 {
		t.Errorf("Offsetof(Pad.Mode) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Pad{}.Group); got != 112 {
		t.Errorf("Offsetof(Pad.Group) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Pad{}.Rev); got != 120 {
		t.Errorf("Offsetof(Pad.Rev) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Pad{}.Root); got != 128 {
		t.Errorf("Offsetof(Pad.Root) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(Pat{}); got != 208 {
		t.Errorf("Sizeof(Pat) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(Pat{}.Bars); got != 0 {
		t.Errorf("Offsetof(Pat.Bars) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Pat{}.Swing); got != 8 {
		t.Errorf("Offsetof(Pat.Swing) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Pat{}.Steps); got != 16 {
		t.Errorf("Offsetof(Pat.Steps) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(PlugRef{}); got != 120 {
		t.Errorf("Sizeof(PlugRef) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.ID); got != 0 {
		t.Errorf("Offsetof(PlugRef.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.Name); got != 16 {
		t.Errorf("Offsetof(PlugRef.Name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.Vendor); got != 32 {
		t.Errorf("Offsetof(PlugRef.Vendor) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.Sub); got != 48 {
		t.Errorf("Offsetof(PlugRef.Sub) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.File); got != 64 {
		t.Errorf("Offsetof(PlugRef.File) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.Key); got != 80 {
		t.Errorf("Offsetof(PlugRef.Key) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(PlugRef{}.State); got != 96 {
		t.Errorf("Offsetof(PlugRef.State) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(Preset{}); got != 104 {
		t.Errorf("Sizeof(Preset) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Preset{}.Name); got != 0 {
		t.Errorf("Offsetof(Preset.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Preset{}.Cat); got != 16 {
		t.Errorf("Offsetof(Preset.Cat) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Preset{}.Desc); got != 32 {
		t.Errorf("Offsetof(Preset.Desc) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Preset{}.Chain); got != 48 {
		t.Errorf("Offsetof(Preset.Chain) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Preset{}.Ver); got != 72 {
		t.Errorf("Offsetof(Preset.Ver) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Preset{}.user); got != 80 {
		t.Errorf("Offsetof(Preset.user) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Preset{}.path); got != 88 {
		t.Errorf("Offsetof(Preset.path) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(Project{}); got != 496 {
		t.Errorf("Sizeof(Project) = %d, want 496", got)
	}
	if got := unsafe.Offsetof(Project{}.Name); got != 0 {
		t.Errorf("Offsetof(Project.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Project{}.BPM); got != 16 {
		t.Errorf("Offsetof(Project.BPM) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Project{}.Sig); got != 24 {
		t.Errorf("Offsetof(Project.Sig) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Project{}.Key); got != 32 {
		t.Errorf("Offsetof(Project.Key) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Project{}.Scale); got != 40 {
		t.Errorf("Offsetof(Project.Scale) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Project{}.Tracks); got != 48 {
		t.Errorf("Offsetof(Project.Tracks) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Project{}.Buses); got != 72 {
		t.Errorf("Offsetof(Project.Buses) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Project{}.Master); got != 96 {
		t.Errorf("Offsetof(Project.Master) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Project{}.Mst); got != 104 {
		t.Errorf("Offsetof(Project.Mst) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Project{}.CycleOn); got != 224 {
		t.Errorf("Offsetof(Project.CycleOn) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(Project{}.CycleA); got != 232 {
		t.Errorf("Offsetof(Project.CycleA) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(Project{}.CycleB); got != 240 {
		t.Errorf("Offsetof(Project.CycleB) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(Project{}.Notes); got != 248 {
		t.Errorf("Offsetof(Project.Notes) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(Project{}.Markers); got != 264 {
		t.Errorf("Offsetof(Project.Markers) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(Project{}.NextID); got != 288 {
		t.Errorf("Offsetof(Project.NextID) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(Project{}.Srcs); got != 296 {
		t.Errorf("Offsetof(Project.Srcs) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(Project{}.Custom); got != 320 {
		t.Errorf("Offsetof(Project.Custom) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(Project{}.Thumb); got != 344 {
		t.Errorf("Offsetof(Project.Thumb) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(Project{}.Dur); got != 368 {
		t.Errorf("Offsetof(Project.Dur) = %d, want 368", got)
	}
	if got := unsafe.Offsetof(Project{}.Ending); got != 376 {
		t.Errorf("Offsetof(Project.Ending) = %d, want 376", got)
	}
	if got := unsafe.Offsetof(Project{}.HistIn); got != 384 {
		t.Errorf("Offsetof(Project.HistIn) = %d, want 384", got)
	}
	if got := unsafe.Offsetof(Project{}.hist); got != 400 {
		t.Errorf("Offsetof(Project.hist) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(Project{}.auto); got != 408 {
		t.Errorf("Offsetof(Project.auto) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(Project{}.lost); got != 416 {
		t.Errorf("Offsetof(Project.lost) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(Project{}.kept); got != 424 {
		t.Errorf("Offsetof(Project.kept) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(Project{}.Ver); got != 448 {
		t.Errorf("Offsetof(Project.Ver) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(Project{}.Jam); got != 456 {
		t.Errorf("Offsetof(Project.Jam) = %d, want 456", got)
	}
	if got := unsafe.Offsetof(Project{}.jam); got != 464 {
		t.Errorf("Offsetof(Project.jam) = %d, want 464", got)
	}
	if got := unsafe.Offsetof(Project{}.cover); got != 472 {
		t.Errorf("Offsetof(Project.cover) = %d, want 472", got)
	}
	if got := unsafe.Sizeof(Pt{}); got != 16 {
		t.Errorf("Sizeof(Pt) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Pt{}.T); got != 0 {
		t.Errorf("Offsetof(Pt.T) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Pt{}.V); got != 8 {
		t.Errorf("Offsetof(Pt.V) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(Settings{}); got != 408 {
		t.Errorf("Sizeof(Settings) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(Settings{}.Scale); got != 0 {
		t.Errorf("Offsetof(Settings.Scale) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Settings{}.Out); got != 8 {
		t.Errorf("Offsetof(Settings.Out) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Settings{}.In); got != 24 {
		t.Errorf("Offsetof(Settings.In) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Settings{}.Asio); got != 40 {
		t.Errorf("Offsetof(Settings.Asio) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Settings{}.AsioBuf); got != 56 {
		t.Errorf("Offsetof(Settings.AsioBuf) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Settings{}.AsioRate); got != 64 {
		t.Errorf("Offsetof(Settings.AsioRate) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Settings{}.MacBuf); got != 72 {
		t.Errorf("Offsetof(Settings.MacBuf) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Settings{}.AsioIn); got != 80 {
		t.Errorf("Offsetof(Settings.AsioIn) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Settings{}.Buffer); got != 88 {
		t.Errorf("Offsetof(Settings.Buffer) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Settings{}.RecOff); got != 96 {
		t.Errorf("Offsetof(Settings.RecOff) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Settings{}.Recent); got != 104 {
		t.Errorf("Offsetof(Settings.Recent) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Settings{}.CountIn); got != 128 {
		t.Errorf("Offsetof(Settings.CountIn) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Settings{}.TwoBars); got != 129 {
		t.Errorf("Offsetof(Settings.TwoBars) = %d, want 129", got)
	}
	if got := unsafe.Offsetof(Settings{}.MetVol); got != 136 {
		t.Errorf("Offsetof(Settings.MetVol) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(Settings{}.Seen); got != 144 {
		t.Errorf("Offsetof(Settings.Seen) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Settings{}.Light); got != 145 {
		t.Errorf("Offsetof(Settings.Light) = %d, want 145", got)
	}
	if got := unsafe.Offsetof(Settings{}.Theme); got != 152 {
		t.Errorf("Offsetof(Settings.Theme) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(Settings{}.PicK); got != 168 {
		t.Errorf("Offsetof(Settings.PicK) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Settings{}.PicPix); got != 176 {
		t.Errorf("Offsetof(Settings.PicPix) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(Settings{}.PicTone); got != 184 {
		t.Errorf("Offsetof(Settings.PicTone) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(Settings{}.Wave); got != 192 {
		t.Errorf("Offsetof(Settings.Wave) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Settings{}.PlugDirs); got != 200 {
		t.Errorf("Offsetof(Settings.PlugDirs) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(Settings{}.NoHello); got != 224 {
		t.Errorf("Offsetof(Settings.NoHello) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(Settings{}.HowieCur); got != 225 {
		t.Errorf("Offsetof(Settings.HowieCur) = %d, want 225", got)
	}
	if got := unsafe.Offsetof(Settings{}.LibVol); got != 232 {
		t.Errorf("Offsetof(Settings.LibVol) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(Settings{}.MicAt); got != 240 {
		t.Errorf("Offsetof(Settings.MicAt) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(Settings{}.NoScan); got != 248 {
		t.Errorf("Offsetof(Settings.NoScan) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(Settings{}.Build); got != 256 {
		t.Errorf("Offsetof(Settings.Build) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(Settings{}.Exe); got != 264 {
		t.Errorf("Offsetof(Settings.Exe) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(Settings{}.UpdAsk); got != 280 {
		t.Errorf("Offsetof(Settings.UpdAsk) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(Settings{}.Back); got != 288 {
		t.Errorf("Offsetof(Settings.Back) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(Settings{}.Albums); got != 304 {
		t.Errorf("Offsetof(Settings.Albums) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(Settings{}.RollSmart); got != 312 {
		t.Errorf("Offsetof(Settings.RollSmart) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(Settings{}.PickMany); got != 313 {
		t.Errorf("Offsetof(Settings.PickMany) = %d, want 313", got)
	}
	if got := unsafe.Offsetof(Settings{}.BigPC); got != 314 {
		t.Errorf("Offsetof(Settings.BigPC) = %d, want 314", got)
	}
	if got := unsafe.Offsetof(Settings{}.NoFollow); got != 315 {
		t.Errorf("Offsetof(Settings.NoFollow) = %d, want 315", got)
	}
	if got := unsafe.Offsetof(Settings{}.NoAuto); got != 316 {
		t.Errorf("Offsetof(Settings.NoAuto) = %d, want 316", got)
	}
	if got := unsafe.Offsetof(Settings{}.Who); got != 320 {
		t.Errorf("Offsetof(Settings.Who) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(Settings{}.TuneVis); got != 336 {
		t.Errorf("Offsetof(Settings.TuneVis) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(Settings{}.VidBy); got != 344 {
		t.Errorf("Offsetof(Settings.VidBy) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(Settings{}.VidSet); got != 360 {
		t.Errorf("Offsetof(Settings.VidSet) = %d, want 360", got)
	}
	if got := unsafe.Offsetof(Settings{}.Jams); got != 368 {
		t.Errorf("Offsetof(Settings.Jams) = %d, want 368", got)
	}
	if got := unsafe.Offsetof(Settings{}.JamSend); got != 376 {
		t.Errorf("Offsetof(Settings.JamSend) = %d, want 376", got)
	}
	if got := unsafe.Offsetof(Settings{}.SampOff); got != 384 {
		t.Errorf("Offsetof(Settings.SampOff) = %d, want 384", got)
	}
	if got := unsafe.Offsetof(Settings{}.SampChop); got != 392 {
		t.Errorf("Offsetof(Settings.SampChop) = %d, want 392", got)
	}
	if got := unsafe.Offsetof(Settings{}.FLWay); got != 400 {
		t.Errorf("Offsetof(Settings.FLWay) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(Settings{}.BpmGrid); got != 401 {
		t.Errorf("Offsetof(Settings.BpmGrid) = %d, want 401", got)
	}
	if got := unsafe.Sizeof(Slot{}); got != 184 {
		t.Errorf("Sizeof(Slot) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(Slot{}.ID); got != 0 {
		t.Errorf("Offsetof(Slot.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Slot{}.Type); got != 8 {
		t.Errorf("Offsetof(Slot.Type) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Slot{}.Off); got != 24 {
		t.Errorf("Offsetof(Slot.Off) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Slot{}.Mix); got != 32 {
		t.Errorf("Offsetof(Slot.Mix) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Slot{}.P); got != 40 {
		t.Errorf("Offsetof(Slot.P) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Slot{}.SC); got != 64 {
		t.Errorf("Offsetof(Slot.SC) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Slot{}.Min); got != 72 {
		t.Errorf("Offsetof(Slot.Min) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Slot{}.Look); got != 80 {
		t.Errorf("Offsetof(Slot.Look) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Slot{}.Plug); got != 96 {
		t.Errorf("Offsetof(Slot.Plug) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Slot{}.fx); got != 104 {
		t.Errorf("Offsetof(Slot.fx) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Slot{}.def); got != 120 {
		t.Errorf("Offsetof(Slot.def) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Slot{}.rp); got != 128 {
		t.Errorf("Offsetof(Slot.rp) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Slot{}.dl); got != 152 {
		t.Errorf("Offsetof(Slot.dl) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(Slot{}.bad); got != 160 {
		t.Errorf("Offsetof(Slot.bad) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(Slot{}.lm); got != 168 {
		t.Errorf("Offsetof(Slot.lm) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Slot{}.lmOn); got != 176 {
		t.Errorf("Offsetof(Slot.lmOn) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(Slot{}.lv); got != 180 {
		t.Errorf("Offsetof(Slot.lv) = %d, want 180", got)
	}
	if got := unsafe.Sizeof(Src{}); got != 248 {
		t.Errorf("Sizeof(Src) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(Src{}.ID); got != 0 {
		t.Errorf("Offsetof(Src.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Src{}.Name); got != 8 {
		t.Errorf("Offsetof(Src.Name) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Src{}.File); got != 24 {
		t.Errorf("Offsetof(Src.File) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Src{}.IR); got != 40 {
		t.Errorf("Offsetof(Src.IR) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Src{}.In); got != 48 {
		t.Errorf("Offsetof(Src.In) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Src{}.Parts); got != 64 {
		t.Errorf("Offsetof(Src.Parts) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Src{}.parts); got != 88 {
		t.Errorf("Offsetof(Src.parts) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Src{}.disk); got != 112 {
		t.Errorf("Offsetof(Src.disk) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Src{}.bak); got != 128 {
		t.Errorf("Offsetof(Src.bak) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Src{}.L); got != 144 {
		t.Errorf("Offsetof(Src.L) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Src{}.R); got != 168 {
		t.Errorf("Offsetof(Src.R) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Src{}.pk); got != 192 {
		t.Errorf("Offsetof(Src.pk) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Src{}.proc); got != 200 {
		t.Errorf("Offsetof(Src.proc) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(Src{}.busy); got != 208 {
		t.Errorf("Offsetof(Src.busy) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(Src{}.rough); got != 216 {
		t.Errorf("Offsetof(Src.rough) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(Src{}.asked); got != 224 {
		t.Errorf("Offsetof(Src.asked) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(Src{}.vm); got != 232 {
		t.Errorf("Offsetof(Src.vm) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(Src{}.mu); got != 240 {
		t.Errorf("Offsetof(Src.mu) = %d, want 240", got)
	}
	if got := unsafe.Sizeof(Take{}); got != 16 {
		t.Errorf("Sizeof(Take) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Take{}.Src); got != 0 {
		t.Errorf("Offsetof(Take.Src) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Take{}.Off); got != 8 {
		t.Errorf("Offsetof(Take.Off) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(Track{}); got != 344 {
		t.Errorf("Sizeof(Track) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(Track{}.ID); got != 0 {
		t.Errorf("Offsetof(Track.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Track{}.Name); got != 8 {
		t.Errorf("Offsetof(Track.Name) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Track{}.Kind); got != 24 {
		t.Errorf("Offsetof(Track.Kind) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Track{}.Color); got != 32 {
		t.Errorf("Offsetof(Track.Color) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Track{}.Vol); got != 40 {
		t.Errorf("Offsetof(Track.Vol) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Track{}.Pan); got != 48 {
		t.Errorf("Offsetof(Track.Pan) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Track{}.Trim); got != 56 {
		t.Errorf("Offsetof(Track.Trim) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Track{}.Mute); got != 64 {
		t.Errorf("Offsetof(Track.Mute) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Track{}.Solo); got != 65 {
		t.Errorf("Offsetof(Track.Solo) = %d, want 65", got)
	}
	if got := unsafe.Offsetof(Track{}.Arm); got != 66 {
		t.Errorf("Offsetof(Track.Arm) = %d, want 66", got)
	}
	if got := unsafe.Offsetof(Track{}.Mon); got != 67 {
		t.Errorf("Offsetof(Track.Mon) = %d, want 67", got)
	}
	if got := unsafe.Offsetof(Track{}.Input); got != 72 {
		t.Errorf("Offsetof(Track.Input) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Track{}.Out); got != 80 {
		t.Errorf("Offsetof(Track.Out) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Track{}.Sends); got != 88 {
		t.Errorf("Offsetof(Track.Sends) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Track{}.PreSend); got != 96 {
		t.Errorf("Offsetof(Track.PreSend) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Track{}.Duck); got != 104 {
		t.Errorf("Offsetof(Track.Duck) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Track{}.Ghost); got != 128 {
		t.Errorf("Offsetof(Track.Ghost) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(Track{}.Lead); got != 129 {
		t.Errorf("Offsetof(Track.Lead) = %d, want 129", got)
	}
	if got := unsafe.Offsetof(Track{}.FX); got != 136 {
		t.Errorf("Offsetof(Track.FX) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(Track{}.FXMix); got != 160 {
		t.Errorf("Offsetof(Track.FXMix) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(Track{}.FXOff); got != 168 {
		t.Errorf("Offsetof(Track.FXOff) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Track{}.Preset); got != 176 {
		t.Errorf("Offsetof(Track.Preset) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(Track{}.PresetSum); got != 192 {
		t.Errorf("Offsetof(Track.PresetSum) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Track{}.Two); got != 200 {
		t.Errorf("Offsetof(Track.Two) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(Track{}.Flip); got != 201 {
		t.Errorf("Offsetof(Track.Flip) = %d, want 201", got)
	}
	if got := unsafe.Offsetof(Track{}.FXB); got != 208 {
		t.Errorf("Offsetof(Track.FXB) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(Track{}.PresetB); got != 232 {
		t.Errorf("Offsetof(Track.PresetB) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(Track{}.SumB); got != 248 {
		t.Errorf("Offsetof(Track.SumB) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(Track{}.Clips); got != 256 {
		t.Errorf("Offsetof(Track.Clips) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(Track{}.Auto); got != 280 {
		t.Errorf("Offsetof(Track.Auto) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(Track{}.AutoShow); got != 304 {
		t.Errorf("Offsetof(Track.AutoShow) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(Track{}.Inst); got != 320 {
		t.Errorf("Offsetof(Track.Inst) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(Track{}.rt); got != 328 {
		t.Errorf("Offsetof(Track.rt) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(Track{}.look); got != 336 {
		t.Errorf("Offsetof(Track.look) = %d, want 336", got)
	}
	if got := unsafe.Sizeof(UI{}); got != 784 {
		t.Errorf("Sizeof(UI) = %d, want 784", got)
	}
	if got := unsafe.Offsetof(UI{}.noPaste); got != 0 {
		t.Errorf("Offsetof(UI.noPaste) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(UI{}.ring); got != 8 {
		t.Errorf("Offsetof(UI.ring) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(UI{}.popHeld); got != 12 {
		t.Errorf("Offsetof(UI.popHeld) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(UI{}.c); got != 16 {
		t.Errorf("Offsetof(UI.c) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(UI{}.in); got != 24 {
		t.Errorf("Offsetof(UI.in) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(UI{}.active); got != 168 {
		t.Errorf("Offsetof(UI.active) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(UI{}.focus); got != 184 {
		t.Errorf("Offsetof(UI.focus) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(UI{}.edit); got != 200 {
		t.Errorf("Offsetof(UI.edit) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(UI{}.caret); got != 216 {
		t.Errorf("Offsetof(UI.caret) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(UI{}.sel); got != 224 {
		t.Errorf("Offsetof(UI.sel) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(UI{}.selAll); got != 232 {
		t.Errorf("Offsetof(UI.selAll) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(UI{}.clip); got != 240 {
		t.Errorf("Offsetof(UI.clip) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(UI{}.marking); got != 256 {
		t.Errorf("Offsetof(UI.marking) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(UI{}.markX); got != 272 {
		t.Errorf("Offsetof(UI.markX) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(UI{}.markNew); got != 280 {
		t.Errorf("Offsetof(UI.markNew) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(UI{}.doKey); got != 288 {
		t.Errorf("Offsetof(UI.doKey) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(UI{}.setSel); got != 296 {
		t.Errorf("Offsetof(UI.setSel) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(UI{}.textIn); got != 304 {
		t.Errorf("Offsetof(UI.textIn) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(UI{}.menuIt); got != 320 {
		t.Errorf("Offsetof(UI.menuIt) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(UI{}.cursor); got != 344 {
		t.Errorf("Offsetof(UI.cursor) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(UI{}.layers); got != 352 {
		t.Errorf("Offsetof(UI.layers) = %d, want 352", got)
	}
	if got := unsafe.Offsetof(UI{}.cur); got != 376 {
		t.Errorf("Offsetof(UI.cur) = %d, want 376", got)
	}
	if got := unsafe.Offsetof(UI{}.top); got != 384 {
		t.Errorf("Offsetof(UI.top) = %d, want 384", got)
	}
	if got := unsafe.Offsetof(UI{}.lastX); got != 392 {
		t.Errorf("Offsetof(UI.lastX) = %d, want 392", got)
	}
	if got := unsafe.Offsetof(UI{}.lastY); got != 400 {
		t.Errorf("Offsetof(UI.lastY) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(UI{}.acc); got != 408 {
		t.Errorf("Offsetof(UI.acc) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(UI{}.tip); got != 416 {
		t.Errorf("Offsetof(UI.tip) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(UI{}.tipID); got != 432 {
		t.Errorf("Offsetof(UI.tipID) = %d, want 432", got)
	}
	if got := unsafe.Offsetof(UI{}.tipT); got != 448 {
		t.Errorf("Offsetof(UI.tipT) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(UI{}.now); got != 456 {
		t.Errorf("Offsetof(UI.now) = %d, want 456", got)
	}
	if got := unsafe.Offsetof(UI{}.fades); got != 464 {
		t.Errorf("Offsetof(UI.fades) = %d, want 464", got)
	}
	if got := unsafe.Offsetof(UI{}.dt); got != 472 {
		t.Errorf("Offsetof(UI.dt) = %d, want 472", got)
	}
	if got := unsafe.Offsetof(UI{}.last); got != 480 {
		t.Errorf("Offsetof(UI.last) = %d, want 480", got)
	}
	if got := unsafe.Offsetof(UI{}.moving); got != 488 {
		t.Errorf("Offsetof(UI.moving) = %d, want 488", got)
	}
	if got := unsafe.Offsetof(UI{}.winID); got != 496 {
		t.Errorf("Offsetof(UI.winID) = %d, want 496", got)
	}
	if got := unsafe.Offsetof(UI{}.win); got != 512 {
		t.Errorf("Offsetof(UI.win) = %d, want 512", got)
	}
	if got := unsafe.Offsetof(UI{}.winT); got != 528 {
		t.Errorf("Offsetof(UI.winT) = %d, want 528", got)
	}
	if got := unsafe.Offsetof(UI{}.glides); got != 536 {
		t.Errorf("Offsetof(UI.glides) = %d, want 536", got)
	}
	if got := unsafe.Offsetof(UI{}.numAt); got != 544 {
		t.Errorf("Offsetof(UI.numAt) = %d, want 544", got)
	}
	if got := unsafe.Offsetof(UI{}.numBox); got != 576 {
		t.Errorf("Offsetof(UI.numBox) = %d, want 576", got)
	}
	if got := unsafe.Offsetof(UI{}.numWas); got != 608 {
		t.Errorf("Offsetof(UI.numWas) = %d, want 608", got)
	}
	if got := unsafe.Offsetof(UI{}.numWasS); got != 624 {
		t.Errorf("Offsetof(UI.numWasS) = %d, want 624", got)
	}
	if got := unsafe.Offsetof(UI{}.numLeft); got != 640 {
		t.Errorf("Offsetof(UI.numLeft) = %d, want 640", got)
	}
	if got := unsafe.Offsetof(UI{}.numLeftS); got != 656 {
		t.Errorf("Offsetof(UI.numLeftS) = %d, want 656", got)
	}
	if got := unsafe.Offsetof(UI{}.numLeftT); got != 672 {
		t.Errorf("Offsetof(UI.numLeftT) = %d, want 672", got)
	}
	if got := unsafe.Offsetof(UI{}.spy); got != 680 {
		t.Errorf("Offsetof(UI.spy) = %d, want 680", got)
	}
	if got := unsafe.Offsetof(UI{}.numSeen); got != 688 {
		t.Errorf("Offsetof(UI.numSeen) = %d, want 688", got)
	}
	if got := unsafe.Offsetof(UI{}.tabTo); got != 696 {
		t.Errorf("Offsetof(UI.tabTo) = %d, want 696", got)
	}
	if got := unsafe.Offsetof(UI{}.touched); got != 697 {
		t.Errorf("Offsetof(UI.touched) = %d, want 697", got)
	}
	if got := unsafe.Offsetof(UI{}.kindOf); got != 704 {
		t.Errorf("Offsetof(UI.kindOf) = %d, want 704", got)
	}
	if got := unsafe.Offsetof(UI{}.thumb); got != 720 {
		t.Errorf("Offsetof(UI.thumb) = %d, want 720", got)
	}
	if got := unsafe.Offsetof(UI{}.grabs); got != 728 {
		t.Errorf("Offsetof(UI.grabs) = %d, want 728", got)
	}
	if got := unsafe.Offsetof(UI{}.scrolls); got != 752 {
		t.Errorf("Offsetof(UI.scrolls) = %d, want 752", got)
	}
	if got := unsafe.Offsetof(UI{}.kmenu); got != 776 {
		t.Errorf("Offsetof(UI.kmenu) = %d, want 776", got)
	}
	if got := unsafe.Sizeof(VNote{}); got != 96 {
		t.Errorf("Sizeof(VNote) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(VNote{}.A); got != 0 {
		t.Errorf("Offsetof(VNote.A) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(VNote{}.V); got != 8 {
		t.Errorf("Offsetof(VNote.V) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(VNote{}.B); got != 16 {
		t.Errorf("Offsetof(VNote.B) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(VNote{}.M); got != 24 {
		t.Errorf("Offsetof(VNote.M) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(VNote{}.D); got != 32 {
		t.Errorf("Offsetof(VNote.D) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(VNote{}.Flat); got != 40 {
		t.Errorf("Offsetof(VNote.Flat) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(VNote{}.Calm); got != 48 {
		t.Errorf("Offsetof(VNote.Calm) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(VNote{}.G); got != 56 {
		t.Errorf("Offsetof(VNote.G) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(VNote{}.F); got != 64 {
		t.Errorf("Offsetof(VNote.F) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(VNote{}.T); got != 72 {
		t.Errorf("Offsetof(VNote.T) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(VNote{}.S); got != 80 {
		t.Errorf("Offsetof(VNote.S) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(VNote{}.Own); got != 88 {
		t.Errorf("Offsetof(VNote.Own) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(aacEnc{}); got != 224072 {
		t.Errorf("Sizeof(aacEnc) = %d, want 224072", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.f); got != 0 {
		t.Errorf("Offsetof(aacEnc.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.win); got != 8 {
		t.Errorf("Offsetof(aacEnc.win) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.c); got != 16392 {
		t.Errorf("Offsetof(aacEnc.c) = %d, want 16392", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.s); got != 32776 {
		t.Errorf("Offsetof(aacEnc.s) = %d, want 32776", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.pc); got != 49160 {
		t.Errorf("Offsetof(aacEnc.pc) = %d, want 49160", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.ps); got != 57352 {
		t.Errorf("Offsetof(aacEnc.ps) = %d, want 57352", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.re); got != 65544 {
		t.Errorf("Offsetof(aacEnc.re) = %d, want 65544", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.im); got != 81928 {
		t.Errorf("Offsetof(aacEnc.im) = %d, want 81928", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.p43); got != 98312 {
		t.Errorf("Offsetof(aacEnc.p43) = %d, want 98312", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.mask); got != 163912 {
		t.Errorf("Offsetof(aacEnc.mask) = %d, want 163912", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.x); got != 180840 {
		t.Errorf("Offsetof(aacEnc.x) = %d, want 180840", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.x34); got != 197224 {
		t.Errorf("Offsetof(aacEnc.x34) = %d, want 197224", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.q); got != 205416 {
		t.Errorf("Offsetof(aacEnc.q) = %d, want 205416", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.sf); got != 221800 {
		t.Errorf("Offsetof(aacEnc.sf) = %d, want 221800", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.book); got != 222536 {
		t.Errorf("Offsetof(aacEnc.book) = %d, want 222536", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.ms); got != 223272 {
		t.Errorf("Offsetof(aacEnc.ms) = %d, want 223272", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.thr); got != 223320 {
		t.Errorf("Offsetof(aacEnc.thr) = %d, want 223320", got)
	}
	if got := unsafe.Offsetof(aacEnc{}.was); got != 224056 {
		t.Errorf("Offsetof(aacEnc.was) = %d, want 224056", got)
	}
	if got := unsafe.Sizeof(act{}); got != 40 {
		t.Errorf("Sizeof(act) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(act{}.n); got != 0 {
		t.Errorf("Offsetof(act.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(act{}.ic); got != 16 {
		t.Errorf("Offsetof(act.ic) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(act{}.f); got != 32 {
		t.Errorf("Offsetof(act.f) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(aheadMark{}); got != 16 {
		t.Errorf("Sizeof(aheadMark) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(aheadMark{}.at); got != 0 {
		t.Errorf("Offsetof(aheadMark.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(aheadMark{}.pos); got != 8 {
		t.Errorf("Offsetof(aheadMark.pos) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(amp{}); got != 10744 {
		t.Errorf("Sizeof(amp) = %d, want 10744", got)
	}
	if got := unsafe.Offsetof(amp{}.a); got != 0 {
		t.Errorf("Offsetof(amp.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(amp{}.b); got != 4848 {
		t.Errorf("Offsetof(amp.b) = %d, want 4848", got)
	}
	if got := unsafe.Offsetof(amp{}.c); got != 9696 {
		t.Errorf("Offsetof(amp.c) = %d, want 9696", got)
	}
	if got := unsafe.Offsetof(amp{}.bass); got != 10320 {
		t.Errorf("Offsetof(amp.bass) = %d, want 10320", got)
	}
	if got := unsafe.Offsetof(amp{}.t); got != 10328 {
		t.Errorf("Offsetof(amp.t) = %d, want 10328", got)
	}
	if got := unsafe.Sizeof(amyRoad{}); got != 368 {
		t.Errorf("Sizeof(amyRoad) = %d, want 368", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.tone); got != 0 {
		t.Errorf("Offsetof(amyRoad.tone) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.bias); got != 32 {
		t.Errorf("Offsetof(amyRoad.bias) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.d); got != 64 {
		t.Errorf("Offsetof(amyRoad.d) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.up); got != 80 {
		t.Errorf("Offsetof(amyRoad.up) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.ph); got != 128 {
		t.Errorf("Offsetof(amyRoad.ph) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.wn); got != 136 {
		t.Errorf("Offsetof(amyRoad.wn) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.fn); got != 144 {
		t.Errorf("Offsetof(amyRoad.fn) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.rnd); got != 152 {
		t.Errorf("Offsetof(amyRoad.rnd) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(amyRoad{}.hiss); got != 160 {
		t.Errorf("Offsetof(amyRoad.hiss) = %d, want 160", got)
	}
	if got := unsafe.Sizeof(arpState{}); got != 40 {
		t.Errorf("Sizeof(arpState) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(arpState{}.keys); got != 0 {
		t.Errorf("Offsetof(arpState.keys) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(arpState{}.left); got != 24 {
		t.Errorf("Offsetof(arpState.left) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(arpState{}.n); got != 32 {
		t.Errorf("Offsetof(arpState.n) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(artKey{}); got != 48 {
		t.Errorf("Sizeof(artKey) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(artKey{}.path); got != 0 {
		t.Errorf("Offsetof(artKey.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(artKey{}.t); got != 16 {
		t.Errorf("Offsetof(artKey.t) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(artKey{}.px); got != 24 {
		t.Errorf("Offsetof(artKey.px) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(artKey{}.r); got != 32 {
		t.Errorf("Offsetof(artKey.r) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(artKey{}.th); got != 40 {
		t.Errorf("Offsetof(artKey.th) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(artKey{}.own); got != 41 {
		t.Errorf("Offsetof(artKey.own) = %d, want 41", got)
	}
	if got := unsafe.Sizeof(artT{}); got != 16 {
		t.Errorf("Sizeof(artT) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(artT{}.q); got != 0 {
		t.Errorf("Offsetof(artT.q) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(artT{}.used); got != 8 {
		t.Errorf("Offsetof(artT.used) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(asHeard{}); got != 144 {
		t.Errorf("Sizeof(asHeard) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(asHeard{}.a); got != 0 {
		t.Errorf("Offsetof(asHeard.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(asHeard{}.b); got != 8 {
		t.Errorf("Offsetof(asHeard.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(asHeard{}.bpm); got != 16 {
		t.Errorf("Offsetof(asHeard.bpm) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(asHeard{}.key); got != 24 {
		t.Errorf("Offsetof(asHeard.key) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(asHeard{}.scale); got != 32 {
		t.Errorf("Offsetof(asHeard.scale) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(asHeard{}.cents); got != 40 {
		t.Errorf("Offsetof(asHeard.cents) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(asHeard{}.one); got != 48 {
		t.Errorf("Offsetof(asHeard.one) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(asHeard{}.note); got != 56 {
		t.Errorf("Offsetof(asHeard.note) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(asHeard{}.hiss); got != 64 {
		t.Errorf("Offsetof(asHeard.hiss) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(asHeard{}.hum); got != 72 {
		t.Errorf("Offsetof(asHeard.hum) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(asHeard{}.rumble); got != 80 {
		t.Errorf("Offsetof(asHeard.rumble) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(asHeard{}.floor); got != 88 {
		t.Errorf("Offsetof(asHeard.floor) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(asHeard{}.said); got != 112 {
		t.Errorf("Offsetof(asHeard.said) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(asHeard{}.humAt); got != 120 {
		t.Errorf("Offsetof(asHeard.humAt) = %d, want 120", got)
	}
	if got := unsafe.Sizeof(asLine{}); got != 16 {
		t.Errorf("Sizeof(asLine) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(asLine{}.hz); got != 0 {
		t.Errorf("Offsetof(asLine.hz) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(asLine{}.amp); got != 8 {
		t.Errorf("Offsetof(asLine.amp) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(asMade{}); got != 72 {
		t.Errorf("Sizeof(asMade) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(asMade{}.l); got != 0 {
		t.Errorf("Offsetof(asMade.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(asMade{}.r); got != 24 {
		t.Errorf("Offsetof(asMade.r) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(asMade{}.cuts); got != 48 {
		t.Errorf("Offsetof(asMade.cuts) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(asPlan{}); got != 40 {
		t.Errorf("Sizeof(asPlan) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(asPlan{}.do); got != 0 {
		t.Errorf("Offsetof(asPlan.do) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(asPlan{}.chop); got != 8 {
		t.Errorf("Offsetof(asPlan.chop) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(asPlan{}.most); got != 16 {
		t.Errorf("Offsetof(asPlan.most) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(asPlan{}.shift); got != 24 {
		t.Errorf("Offsetof(asPlan.shift) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(asPlan{}.rate); got != 32 {
		t.Errorf("Offsetof(asPlan.rate) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(asUI{}); got != 120 {
		t.Errorf("Sizeof(asUI) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(asUI{}.l); got != 0 {
		t.Errorf("Offsetof(asUI.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(asUI{}.r); got != 24 {
		t.Errorf("Offsetof(asUI.r) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(asUI{}.name); got != 48 {
		t.Errorf("Offsetof(asUI.name) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(asUI{}.h); got != 64 {
		t.Errorf("Offsetof(asUI.h) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(asUI{}.pk); got != 72 {
		t.Errorf("Offsetof(asUI.pk) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(asUI{}.gain); got != 80 {
		t.Errorf("Offsetof(asUI.gain) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(asUI{}.voice); got != 88 {
		t.Errorf("Offsetof(asUI.voice) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(asUI{}.where); got != 96 {
		t.Errorf("Offsetof(asUI.where) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(asUI{}.most); got != 104 {
		t.Errorf("Offsetof(asUI.most) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(asUI{}.put); got != 112 {
		t.Errorf("Offsetof(asUI.put) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(autoFilt{}); got != 224 {
		t.Errorf("Sizeof(autoFilt) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(autoFilt{}.ph); got != 0 {
		t.Errorf("Offsetof(autoFilt.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(autoFilt{}.env); got != 8 {
		t.Errorf("Offsetof(autoFilt.env) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(autoFilt{}.b); got != 16 {
		t.Errorf("Offsetof(autoFilt.b) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(autoGroup{}); got != 48 {
		t.Errorf("Sizeof(autoGroup) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(autoGroup{}.s); got != 0 {
		t.Errorf("Offsetof(autoGroup.s) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(autoGroup{}.name); got != 8 {
		t.Errorf("Offsetof(autoGroup.name) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(autoGroup{}.it); got != 24 {
		t.Errorf("Offsetof(autoGroup.it) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(autoWahX{}); got != 224 {
		t.Errorf("Sizeof(autoWahX) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(autoWahX{}.ph); got != 0 {
		t.Errorf("Offsetof(autoWahX.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(autoWahX{}.env); got != 8 {
		t.Errorf("Offsetof(autoWahX.env) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(autoWahX{}.hp); got != 16 {
		t.Errorf("Offsetof(autoWahX.hp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(autoWahX{}.f); got != 120 {
		t.Errorf("Offsetof(autoWahX.f) = %d, want 120", got)
	}
	if got := unsafe.Sizeof(backX{}); got != 24 {
		t.Errorf("Sizeof(backX) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(backX{}.d); got != 0 {
		t.Errorf("Offsetof(backX.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(backX{}.ph); got != 16 {
		t.Errorf("Offsetof(backX.ph) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(backdrop{}); got != 48 {
		t.Errorf("Sizeof(backdrop) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(backdrop{}.im); got != 0 {
		t.Errorf("Offsetof(backdrop.im) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(backdrop{}.w); got != 8 {
		t.Errorf("Offsetof(backdrop.w) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(backdrop{}.h); got != 16 {
		t.Errorf("Offsetof(backdrop.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(backdrop{}.k); got != 24 {
		t.Errorf("Offsetof(backdrop.k) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(backdrop{}.pix); got != 32 {
		t.Errorf("Offsetof(backdrop.pix) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(backdrop{}.lay); got != 40 {
		t.Errorf("Offsetof(backdrop.lay) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(banditX{}); got != 16 {
		t.Errorf("Sizeof(banditX) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(banditX{}.env); got != 0 {
		t.Errorf("Offsetof(banditX.env) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(banditX{}.n); got != 8 {
		t.Errorf("Offsetof(banditX.n) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(bank{}); got != 48 {
		t.Errorf("Sizeof(bank) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(bank{}.s); got != 0 {
		t.Errorf("Offsetof(bank.s) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bank{}.mu); got != 8 {
		t.Errorf("Offsetof(bank.mu) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(bank{}.z); got != 16 {
		t.Errorf("Offsetof(bank.z) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(bank{}.busy); got != 24 {
		t.Errorf("Offsetof(bank.busy) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(bank{}.full); got != 32 {
		t.Errorf("Offsetof(bank.full) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(bank{}.prev); got != 40 {
		t.Errorf("Offsetof(bank.prev) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(bitW{}); got != 40 {
		t.Errorf("Sizeof(bitW) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(bitW{}.b); got != 0 {
		t.Errorf("Offsetof(bitW.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bitW{}.a); got != 24 {
		t.Errorf("Offsetof(bitW.a) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(bitW{}.n); got != 32 {
		t.Errorf("Offsetof(bitW.n) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(blBody{}); got != 40 {
		t.Errorf("Sizeof(blBody) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(blBody{}.path); got != 0 {
		t.Errorf("Offsetof(blBody.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blBody{}.data); got != 16 {
		t.Errorf("Offsetof(blBody.data) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(blCtl{}); got != 80 {
		t.Errorf("Sizeof(blCtl) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(blCtl{}.n); got != 0 {
		t.Errorf("Offsetof(blCtl.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blCtl{}.to); got != 16 {
		t.Errorf("Offsetof(blCtl.to) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(blCtl{}.unit); got != 32 {
		t.Errorf("Offsetof(blCtl.unit) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(blCtl{}.opt); got != 48 {
		t.Errorf("Offsetof(blCtl.opt) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(blCtl{}.f); got != 72 {
		t.Errorf("Offsetof(blCtl.f) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(blFx{}); got != 88 {
		t.Errorf("Sizeof(blFx) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(blFx{}.look); got != 0 {
		t.Errorf("Offsetof(blFx.look) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blFx{}.n); got != 16 {
		t.Errorf("Offsetof(blFx.n) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(blFx{}.id); got != 32 {
		t.Errorf("Offsetof(blFx.id) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(blFx{}.base); got != 48 {
		t.Errorf("Offsetof(blFx.base) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(blFx{}.ctl); got != 56 {
		t.Errorf("Offsetof(blFx.ctl) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(blFx{}.raw); got != 80 {
		t.Errorf("Offsetof(blFx.raw) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(blPt{}); got != 24 {
		t.Errorf("Sizeof(blPt) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(blPt{}.t); got != 0 {
		t.Errorf("Offsetof(blPt.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blPt{}.v); got != 8 {
		t.Errorf("Offsetof(blPt.v) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(blRow{}); got != 40 {
		t.Errorf("Sizeof(blRow) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(blRow{}.fx); got != 0 {
		t.Errorf("Offsetof(blRow.fx) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blRow{}.vals); got != 8 {
		t.Errorf("Offsetof(blRow.vals) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(blRow{}.ctl); got != 16 {
		t.Errorf("Offsetof(blRow.ctl) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(blSeen{}); got != 40 {
		t.Errorf("Sizeof(blSeen) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(blSeen{}.File); got != 0 {
		t.Errorf("Offsetof(blSeen.File) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blSeen{}.Mod); got != 16 {
		t.Errorf("Offsetof(blSeen.Mod) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(blSession{}); got != 192 {
		t.Errorf("Sizeof(blSession) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(blSession{}.mu); got != 0 {
		t.Errorf("Offsetof(blSession.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blSession{}.st); got != 8 {
		t.Errorf("Offsetof(blSession.st) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(blSession{}.err); got != 16 {
		t.Errorf("Offsetof(blSession.err) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(blSession{}.songs); got != 32 {
		t.Errorf("Offsetof(blSession.songs) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(blSession{}.d); got != 56 {
		t.Errorf("Offsetof(blSession.d) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(blSession{}.sess); got != 72 {
		t.Errorf("Offsetof(blSession.sess) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(blSession{}.page); got != 88 {
		t.Errorf("Offsetof(blSession.page) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(blSession{}.reqs); got != 104 {
		t.Errorf("Offsetof(blSession.reqs) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(blSession{}.bodies); got != 112 {
		t.Errorf("Offsetof(blSession.bodies) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(blSession{}.ctx); got != 120 {
		t.Errorf("Offsetof(blSession.ctx) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(blSession{}.stop); got != 136 {
		t.Errorf("Offsetof(blSession.stop) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(blSession{}.kick); got != 144 {
		t.Errorf("Offsetof(blSession.kick) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(blSession{}.ph); got != 152 {
		t.Errorf("Offsetof(blSession.ph) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(blSession{}.im); got != 168 {
		t.Errorf("Offsetof(blSession.im) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(blSession{}.desk); got != 172 {
		t.Errorf("Offsetof(blSession.desk) = %d, want 172", got)
	}
	if got := unsafe.Offsetof(blSession{}.fresh); got != 176 {
		t.Errorf("Offsetof(blSession.fresh) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(blSession{}.made); got != 184 {
		t.Errorf("Offsetof(blSession.made) = %d, want 184", got)
	}
	if got := unsafe.Sizeof(blSong{}); got != 136 {
		t.Errorf("Sizeof(blSong) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(blSong{}.ID); got != 0 {
		t.Errorf("Offsetof(blSong.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blSong{}.Name); got != 16 {
		t.Errorf("Offsetof(blSong.Name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(blSong{}.By); got != 32 {
		t.Errorf("Offsetof(blSong.By) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(blSong{}.Mod); got != 48 {
		t.Errorf("Offsetof(blSong.Mod) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(blSong{}.on); got != 72 {
		t.Errorf("Offsetof(blSong.on) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(blSong{}.st); got != 80 {
		t.Errorf("Offsetof(blSong.st) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(blSong{}.note); got != 88 {
		t.Errorf("Offsetof(blSong.note) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(blSong{}.p); got != 104 {
		t.Errorf("Offsetof(blSong.p) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(blSong{}.file); got != 112 {
		t.Errorf("Offsetof(blSong.file) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(blSong{}.newer); got != 128 {
		t.Errorf("Offsetof(blSong.newer) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(blk{}); got != 16 {
		t.Errorf("Sizeof(blk) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(blk{}.x); got != 0 {
		t.Errorf("Offsetof(blk.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(blk{}.k); got != 8 {
		t.Errorf("Offsetof(blk.k) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(bounce{}); got != 272 {
		t.Errorf("Sizeof(bounce) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(bounce{}.d); got != 0 {
		t.Errorf("Offsetof(bounce.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bounce{}.lp); got != 16 {
		t.Errorf("Offsetof(bounce.lp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(bounce{}.t); got != 224 {
		t.Errorf("Offsetof(bounce.t) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(box{}); got != 112 {
		t.Errorf("Sizeof(box) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(box{}.c); got != 0 {
		t.Errorf("Offsetof(box.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(box{}.i); got != 8 {
		t.Errorf("Offsetof(box.i) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(box{}.x); got != 16 {
		t.Errorf("Offsetof(box.x) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(box{}.y); got != 24 {
		t.Errorf("Offsetof(box.y) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(box{}.w); got != 32 {
		t.Errorf("Offsetof(box.w) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(box{}.ghost); got != 40 {
		t.Errorf("Offsetof(box.ghost) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(box{}.rep); got != 41 {
		t.Errorf("Offsetof(box.rep) = %d, want 41", got)
	}
	if got := unsafe.Offsetof(box{}.n); got != 48 {
		t.Errorf("Offsetof(box.n) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(box{}.on); got != 88 {
		t.Errorf("Offsetof(box.on) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(box{}.cx); got != 96 {
		t.Errorf("Offsetof(box.cx) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(box{}.cw); got != 104 {
		t.Errorf("Offsetof(box.cw) = %d, want 104", got)
	}
	if got := unsafe.Sizeof(bq{}); got != 104 {
		t.Errorf("Sizeof(bq) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(bq{}.b0); got != 0 {
		t.Errorf("Offsetof(bq.b0) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bq{}.b1); got != 8 {
		t.Errorf("Offsetof(bq.b1) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(bq{}.b2); got != 16 {
		t.Errorf("Offsetof(bq.b2) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(bq{}.a1); got != 24 {
		t.Errorf("Offsetof(bq.a1) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(bq{}.a2); got != 32 {
		t.Errorf("Offsetof(bq.a2) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(bq{}.z); got != 40 {
		t.Errorf("Offsetof(bq.z) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(bq{}.k); got != 72 {
		t.Errorf("Offsetof(bq.k) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(breaker{}); got != 72 {
		t.Errorf("Sizeof(breaker) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(breaker{}.c); got != 8 {
		t.Errorf("Offsetof(breaker.c) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(breaker{}.ear); got != 40 {
		t.Errorf("Offsetof(breaker.ear) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(breaker560{}); got != 2080 {
		t.Errorf("Sizeof(breaker560) = %d, want 2080", got)
	}
	if got := unsafe.Offsetof(breaker560{}.b); got != 0 {
		t.Errorf("Offsetof(breaker560.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(bright4{}); got != 232 {
		t.Errorf("Sizeof(bright4) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(bright4{}.hp); got != 0 {
		t.Errorf("Offsetof(bright4.hp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bright4{}.up); got != 104 {
		t.Errorf("Offsetof(bright4.up) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(bright4{}.d); got != 208 {
		t.Errorf("Offsetof(bright4.d) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(bright4{}.g); got != 224 {
		t.Errorf("Offsetof(bright4.g) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(builder{}); got != 136 {
		t.Errorf("Sizeof(builder) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(builder{}.id); got != 0 {
		t.Errorf("Offsetof(builder.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(builder{}.name); got != 16 {
		t.Errorf("Offsetof(builder.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(builder{}.desc); got != 32 {
		t.Errorf("Offsetof(builder.desc) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(builder{}.chain); got != 48 {
		t.Errorf("Offsetof(builder.chain) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(builder{}.defs); got != 72 {
		t.Errorf("Offsetof(builder.defs) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(builder{}.knob); got != 96 {
		t.Errorf("Offsetof(builder.knob) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(builder{}.sel); got != 120 {
		t.Errorf("Offsetof(builder.sel) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(builder{}.sy); got != 128 {
		t.Errorf("Offsetof(builder.sy) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(c{}); got != 16 {
		t.Errorf("Sizeof(c) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(c{}.at); got != 0 {
		t.Errorf("Offsetof(c.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(c{}.v); got != 8 {
		t.Errorf("Offsetof(c.v) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(cab{}); got != 624 {
		t.Errorf("Sizeof(cab) = %d, want 624", got)
	}
	if got := unsafe.Offsetof(cab{}.q); got != 0 {
		t.Errorf("Offsetof(cab.q) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(cabFIR{}); got != 20504 {
		t.Errorf("Sizeof(cabFIR) = %d, want 20504", got)
	}
	if got := unsafe.Offsetof(cabFIR{}.h); got != 0 {
		t.Errorf("Offsetof(cabFIR.h) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cabFIR{}.x); got != 4096 {
		t.Errorf("Offsetof(cabFIR.x) = %d, want 4096", got)
	}
	if got := unsafe.Offsetof(cabFIR{}.at); got != 20480 {
		t.Errorf("Offsetof(cabFIR.at) = %d, want 20480", got)
	}
	if got := unsafe.Offsetof(cabFIR{}.want); got != 20488 {
		t.Errorf("Offsetof(cabFIR.want) = %d, want 20488", got)
	}
	if got := unsafe.Sizeof(cable{}); got != 40 {
		t.Errorf("Sizeof(cable) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(cable{}.from); got != 0 {
		t.Errorf("Offsetof(cable.from) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cable{}.on); got != 8 {
		t.Errorf("Offsetof(cable.on) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cable{}.x0); got != 16 {
		t.Errorf("Offsetof(cable.x0) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cable{}.y0); got != 24 {
		t.Errorf("Offsetof(cable.y0) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cable{}.over); got != 32 {
		t.Errorf("Offsetof(cable.over) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(cand{}); got != 24 {
		t.Errorf("Sizeof(cand) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cand{}.m); got != 0 {
		t.Errorf("Offsetof(cand.m) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cand{}.cost); got != 8 {
		t.Errorf("Offsetof(cand.cost) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cand{}.from); got != 16 {
		t.Errorf("Offsetof(cand.from) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(carried{}); got != 80 {
		t.Errorf("Sizeof(carried) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(carried{}.list); got != 0 {
		t.Errorf("Offsetof(carried.list) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(carried{}.id); got != 16 {
		t.Errorf("Offsetof(carried.id) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(carried{}.y0); got != 24 {
		t.Errorf("Offsetof(carried.y0) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(carried{}.grab); got != 32 {
		t.Errorf("Offsetof(carried.grab) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(carried{}.base); got != 40 {
		t.Errorf("Offsetof(carried.base) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(carried{}.to); got != 48 {
		t.Errorf("Offsetof(carried.to) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(carried{}.fresh); got != 56 {
		t.Errorf("Offsetof(carried.fresh) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(carried{}.moved); got != 57 {
		t.Errorf("Offsetof(carried.moved) = %d, want 57", got)
	}
	if got := unsafe.Offsetof(carried{}.until); got != 64 {
		t.Errorf("Offsetof(carried.until) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(carried{}.menuFor); got != 72 {
		t.Errorf("Offsetof(carried.menuFor) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(carrying{}); got != 104 {
		t.Errorf("Sizeof(carrying) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(carrying{}.mu); got != 0 {
		t.Errorf("Offsetof(carrying.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(carrying{}.wait); got != 8 {
		t.Errorf("Offsetof(carrying.wait) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(carrying{}.on); got != 32 {
		t.Errorf("Offsetof(carrying.on) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(carrying{}.note); got != 40 {
		t.Errorf("Offsetof(carrying.note) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(carrying{}.made); got != 56 {
		t.Errorf("Offsetof(carrying.made) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(carrying{}.bad); got != 64 {
		t.Errorf("Offsetof(carrying.bad) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(carrying{}.dry); got != 80 {
		t.Errorf("Offsetof(carrying.dry) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(cdp{}); got != 96 {
		t.Errorf("Sizeof(cdp) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(cdp{}.conn); got != 0 {
		t.Errorf("Offsetof(cdp.conn) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cdp{}.br); got != 16 {
		t.Errorf("Offsetof(cdp.br) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cdp{}.wmu); got != 24 {
		t.Errorf("Offsetof(cdp.wmu) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cdp{}.mu); got != 32 {
		t.Errorf("Offsetof(cdp.mu) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(cdp{}.n); got != 40 {
		t.Errorf("Offsetof(cdp.n) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(cdp{}.wait); got != 48 {
		t.Errorf("Offsetof(cdp.wait) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(cdp{}.on); got != 56 {
		t.Errorf("Offsetof(cdp.on) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(cdp{}.dead); got != 64 {
		t.Errorf("Offsetof(cdp.dead) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(cdp{}.once); got != 72 {
		t.Errorf("Offsetof(cdp.once) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(cdp{}.cmd); got != 88 {
		t.Errorf("Offsetof(cdp.cmd) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(cdpEv{}); got != 56 {
		t.Errorf("Sizeof(cdpEv) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(cdpEv{}.Session); got != 0 {
		t.Errorf("Offsetof(cdpEv.Session) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cdpEv{}.Method); got != 16 {
		t.Errorf("Offsetof(cdpEv.Method) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cdpEv{}.Params); got != 32 {
		t.Errorf("Offsetof(cdpEv.Params) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(cdpPage{}); got != 48 {
		t.Errorf("Sizeof(cdpPage) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(cdpPage{}.ID); got != 0 {
		t.Errorf("Offsetof(cdpPage.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cdpPage{}.Type); got != 16 {
		t.Errorf("Offsetof(cdpPage.Type) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cdpPage{}.URL); got != 32 {
		t.Errorf("Offsetof(cdpPage.URL) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(cdpRes{}); got != 40 {
		t.Errorf("Sizeof(cdpRes) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(cdpRes{}.Result); got != 0 {
		t.Errorf("Offsetof(cdpRes.Result) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cdpRes{}.err); got != 24 {
		t.Errorf("Offsetof(cdpRes.err) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(choir{}); got != 64 {
		t.Errorf("Sizeof(choir) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(choir{}.v); got != 0 {
		t.Errorf("Offsetof(choir.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(choir{}.g); got != 8 {
		t.Errorf("Offsetof(choir.g) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(choir{}.dl); got != 24 {
		t.Errorf("Offsetof(choir.dl) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(choir{}.rt); got != 40 {
		t.Errorf("Offsetof(choir.rt) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(chorX{}); got != 336 {
		t.Errorf("Sizeof(chorX) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(chorX{}.d); got != 0 {
		t.Errorf("Offsetof(chorX.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(chorX{}.hp); got != 16 {
		t.Errorf("Offsetof(chorX.hp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(chorX{}.l1); got != 120 {
		t.Errorf("Offsetof(chorX.l1) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(chorX{}.l2); got != 224 {
		t.Errorf("Offsetof(chorX.l2) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(chorX{}.ph); got != 328 {
		t.Errorf("Offsetof(chorX.ph) = %d, want 328", got)
	}
	if got := unsafe.Sizeof(chordAt{}); got != 40 {
		t.Errorf("Sizeof(chordAt) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(chordAt{}.clip); got != 0 {
		t.Errorf("Offsetof(chordAt.clip) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(chordAt{}.n); got != 8 {
		t.Errorf("Offsetof(chordAt.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(chordAt{}.t); got != 32 {
		t.Errorf("Offsetof(chordAt.t) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(chunk{}); got != 32 {
		t.Errorf("Sizeof(chunk) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(chunk{}.t); got != 0 {
		t.Errorf("Offsetof(chunk.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(chunk{}.from); got != 8 {
		t.Errorf("Offsetof(chunk.from) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(chunk{}.n); got != 16 {
		t.Errorf("Offsetof(chunk.n) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(chunk{}.size); got != 24 {
		t.Errorf("Offsetof(chunk.size) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(clearVox{}); got != 240 {
		t.Errorf("Sizeof(clearVox) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(clearVox{}.a); got != 0 {
		t.Errorf("Offsetof(clearVox.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(clearVox{}.b); got != 8 {
		t.Errorf("Offsetof(clearVox.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(clearVox{}.d); got != 16 {
		t.Errorf("Offsetof(clearVox.d) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(clearVox{}.q); got != 32 {
		t.Errorf("Offsetof(clearVox.q) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(clipLev{}); got != 16 {
		t.Errorf("Sizeof(clipLev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(clipLev{}.g); got != 0 {
		t.Errorf("Offsetof(clipLev.g) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(clipLev{}.at); got != 8 {
		t.Errorf("Offsetof(clipLev.at) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(comp{}); got != 136 {
		t.Errorf("Sizeof(comp) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(comp{}.env); got != 0 {
		t.Errorf("Offsetof(comp.env) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(comp{}.gr); got != 8 {
		t.Errorf("Offsetof(comp.gr) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(comp{}.hp); got != 16 {
		t.Errorf("Offsetof(comp.hp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(comp{}.look); got != 120 {
		t.Errorf("Offsetof(comp.look) = %d, want 120", got)
	}
	if got := unsafe.Sizeof(compandX{}); got != 16 {
		t.Errorf("Sizeof(compandX) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(compandX{}.pw); got != 0 {
		t.Errorf("Offsetof(compandX.pw) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(compandX{}.gr); got != 8 {
		t.Errorf("Offsetof(compandX.gr) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(compressor{}); got != 136 {
		t.Errorf("Sizeof(compressor) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(convolver{}); got != 74344 {
		t.Errorf("Sizeof(convolver) = %d, want 74344", got)
	}
	if got := unsafe.Offsetof(convolver{}.k); got != 0 {
		t.Errorf("Offsetof(convolver.k) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(convolver{}.next); got != 8 {
		t.Errorf("Offsetof(convolver.next) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(convolver{}.want); got != 16 {
		t.Errorf("Offsetof(convolver.want) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(convolver{}.have); got != 56 {
		t.Errorf("Offsetof(convolver.have) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(convolver{}.busy); got != 60 {
		t.Errorf("Offsetof(convolver.busy) = %d, want 60", got)
	}
	if got := unsafe.Offsetof(convolver{}.n); got != 64 {
		t.Errorf("Offsetof(convolver.n) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(convolver{}.bn); got != 72 {
		t.Errorf("Offsetof(convolver.bn) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(convolver{}.hist); got != 80 {
		t.Errorf("Offsetof(convolver.hist) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(convolver{}.inA); got != 2128 {
		t.Errorf("Offsetof(convolver.inA) = %d, want 2128", got)
	}
	if got := unsafe.Offsetof(convolver{}.outA); got != 6224 {
		t.Errorf("Offsetof(convolver.outA) = %d, want 6224", got)
	}
	if got := unsafe.Offsetof(convolver{}.inB); got != 8272 {
		t.Errorf("Offsetof(convolver.inB) = %d, want 8272", got)
	}
	if got := unsafe.Offsetof(convolver{}.outB); got != 41040 {
		t.Errorf("Offsetof(convolver.outB) = %d, want 41040", got)
	}
	if got := unsafe.Offsetof(convolver{}.nxtB); got != 57424 {
		t.Errorf("Offsetof(convolver.nxtB) = %d, want 57424", got)
	}
	if got := unsafe.Offsetof(convolver{}.fa); got != 73808 {
		t.Errorf("Offsetof(convolver.fa) = %d, want 73808", got)
	}
	if got := unsafe.Offsetof(convolver{}.fb); got != 73856 {
		t.Errorf("Offsetof(convolver.fb) = %d, want 73856", got)
	}
	if got := unsafe.Offsetof(convolver{}.ia); got != 73904 {
		t.Errorf("Offsetof(convolver.ia) = %d, want 73904", got)
	}
	if got := unsafe.Offsetof(convolver{}.ib); got != 73912 {
		t.Errorf("Offsetof(convolver.ib) = %d, want 73912", got)
	}
	if got := unsafe.Offsetof(convolver{}.acc); got != 73920 {
		t.Errorf("Offsetof(convolver.acc) = %d, want 73920", got)
	}
	if got := unsafe.Offsetof(convolver{}.accA); got != 73968 {
		t.Errorf("Offsetof(convolver.accA) = %d, want 73968", got)
	}
	if got := unsafe.Offsetof(convolver{}.step); got != 74016 {
		t.Errorf("Offsetof(convolver.step) = %d, want 74016", got)
	}
	if got := unsafe.Offsetof(convolver{}.fade); got != 74024 {
		t.Errorf("Offsetof(convolver.fade) = %d, want 74024", got)
	}
	if got := unsafe.Offsetof(convolver{}.pre); got != 74032 {
		t.Errorf("Offsetof(convolver.pre) = %d, want 74032", got)
	}
	if got := unsafe.Offsetof(convolver{}.dd); got != 74048 {
		t.Errorf("Offsetof(convolver.dd) = %d, want 74048", got)
	}
	if got := unsafe.Offsetof(convolver{}.lo); got != 74064 {
		t.Errorf("Offsetof(convolver.lo) = %d, want 74064", got)
	}
	if got := unsafe.Offsetof(convolver{}.hi); got != 74168 {
		t.Errorf("Offsetof(convolver.hi) = %d, want 74168", got)
	}
	if got := unsafe.Offsetof(convolver{}.fA); got != 74272 {
		t.Errorf("Offsetof(convolver.fA) = %d, want 74272", got)
	}
	if got := unsafe.Offsetof(convolver{}.fB); got != 74280 {
		t.Errorf("Offsetof(convolver.fB) = %d, want 74280", got)
	}
	if got := unsafe.Offsetof(convolver{}.re); got != 74288 {
		t.Errorf("Offsetof(convolver.re) = %d, want 74288", got)
	}
	if got := unsafe.Offsetof(convolver{}.im); got != 74312 {
		t.Errorf("Offsetof(convolver.im) = %d, want 74312", got)
	}
	if got := unsafe.Offsetof(convolver{}.fixed); got != 74336 {
		t.Errorf("Offsetof(convolver.fixed) = %d, want 74336", got)
	}
	if got := unsafe.Sizeof(crewT{}); got != 96 {
		t.Errorf("Sizeof(crewT) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(crewT{}.mu); got != 0 {
		t.Errorf("Offsetof(crewT.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(crewT{}.live); got != 8 {
		t.Errorf("Offsetof(crewT.live) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(crewT{}.next); got != 12 {
		t.Errorf("Offsetof(crewT.next) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(crewT{}.left); got != 16 {
		t.Errorf("Offsetof(crewT.left) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(crewT{}.n); got != 20 {
		t.Errorf("Offsetof(crewT.n) = %d, want 20", got)
	}
	if got := unsafe.Offsetof(crewT{}.job); got != 24 {
		t.Errorf("Offsetof(crewT.job) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(crewT{}.list); got != 32 {
		t.Errorf("Offsetof(crewT.list) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(crewT{}.wake); got != 56 {
		t.Errorf("Offsetof(crewT.wake) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(crewT{}.once); got != 80 {
		t.Errorf("Offsetof(crewT.once) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(crushX{}); got != 40 {
		t.Errorf("Sizeof(crushX) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(crushX{}.at); got != 0 {
		t.Errorf("Offsetof(crushX.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(crushX{}.h); got != 8 {
		t.Errorf("Offsetof(crushX.h) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(crushX{}.was); got != 24 {
		t.Errorf("Offsetof(crushX.was) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(crusher{}); got != 24 {
		t.Errorf("Sizeof(crusher) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(crusher{}.h); got != 0 {
		t.Errorf("Offsetof(crusher.h) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(crusher{}.ph); got != 16 {
		t.Errorf("Offsetof(crusher.ph) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(ctl{}); got != 24 {
		t.Errorf("Sizeof(ctl) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(ctl{}.k); got != 0 {
		t.Errorf("Offsetof(ctl.k) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ctl{}.name); got != 8 {
		t.Errorf("Offsetof(ctl.name) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(curveEQ{}); got != 832 {
		t.Errorf("Sizeof(curveEQ) = %d, want 832", got)
	}
	if got := unsafe.Offsetof(curveEQ{}.b); got != 0 {
		t.Errorf("Offsetof(curveEQ.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(curveEq19{}); got != 2144 {
		t.Errorf("Sizeof(curveEq19) = %d, want 2144", got)
	}
	if got := unsafe.Offsetof(curveEq19{}.b); got != 0 {
		t.Errorf("Offsetof(curveEq19.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(curveEq19{}.g); got != 1976 {
		t.Errorf("Offsetof(curveEq19.g) = %d, want 1976", got)
	}
	if got := unsafe.Offsetof(curveEq19{}.want); got != 1984 {
		t.Errorf("Offsetof(curveEq19.want) = %d, want 1984", got)
	}
	if got := unsafe.Offsetof(curveEq19{}.ok); got != 2136 {
		t.Errorf("Offsetof(curveEq19.ok) = %d, want 2136", got)
	}
	if got := unsafe.Sizeof(cutTop{}); got != 32 {
		t.Errorf("Sizeof(cutTop) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(cutTop{}.top); got != 0 {
		t.Errorf("Offsetof(cutTop.top) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(cutTop{}.run); got != 8 {
		t.Errorf("Offsetof(cutTop.run) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cutTop{}.hits); got != 16 {
		t.Errorf("Offsetof(cutTop.hits) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cutTop{}.idle); got != 24 {
		t.Errorf("Offsetof(cutTop.idle) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(cwe2a{}); got != 112 {
		t.Errorf("Sizeof(cwe2a) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.g); got != 8 {
		t.Errorf("Offsetof(cwe2a.g) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.h); got != 16 {
		t.Errorf("Offsetof(cwe2a.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.ts); got != 24 {
		t.Errorf("Offsetof(cwe2a.ts) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.ear); got != 32 {
		t.Errorf("Offsetof(cwe2a.ear) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.tone); got != 64 {
		t.Errorf("Offsetof(cwe2a.tone) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(cwe2a{}.dc); got != 96 {
		t.Errorf("Offsetof(cwe2a.dc) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(cwe76{}); got != 80 {
		t.Errorf("Sizeof(cwe76) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(cwe76{}.e1); got != 8 {
		t.Errorf("Offsetof(cwe76.e1) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cwe76{}.e2); got != 16 {
		t.Errorf("Offsetof(cwe76.e2) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(cwe76{}.gs); got != 24 {
		t.Errorf("Offsetof(cwe76.gs) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cwe76{}.tone); got != 32 {
		t.Errorf("Offsetof(cwe76.tone) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(cwe76{}.dc); got != 64 {
		t.Errorf("Offsetof(cwe76.dc) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(cweBass{}); got != 792 {
		t.Errorf("Sizeof(cweBass) = %d, want 792", got)
	}
	if got := unsafe.Offsetof(cweBass{}.l1); got != 8 {
		t.Errorf("Offsetof(cweBass.l1) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cweBass{}.h1); got != 112 {
		t.Errorf("Offsetof(cweBass.h1) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(cweBass{}.l2); got != 216 {
		t.Errorf("Offsetof(cweBass.l2) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(cweBass{}.h2); got != 320 {
		t.Errorf("Offsetof(cweBass.h2) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(cweBass{}.a); got != 424 {
		t.Errorf("Offsetof(cweBass.a) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(cweBass{}.b); got != 528 {
		t.Errorf("Offsetof(cweBass.b) = %d, want 528", got)
	}
	if got := unsafe.Offsetof(cweBass{}.c); got != 632 {
		t.Errorf("Offsetof(cweBass.c) = %d, want 632", got)
	}
	if got := unsafe.Offsetof(cweBass{}.e); got != 736 {
		t.Errorf("Offsetof(cweBass.e) = %d, want 736", got)
	}
	if got := unsafe.Offsetof(cweBass{}.gs); got != 744 {
		t.Errorf("Offsetof(cweBass.gs) = %d, want 744", got)
	}
	if got := unsafe.Offsetof(cweBass{}.lim); got != 752 {
		t.Errorf("Offsetof(cweBass.lim) = %d, want 752", got)
	}
	if got := unsafe.Offsetof(cweBass{}.ee); got != 760 {
		t.Errorf("Offsetof(cweBass.ee) = %d, want 760", got)
	}
	if got := unsafe.Offsetof(cweBass{}.gg); got != 776 {
		t.Errorf("Offsetof(cweBass.gg) = %d, want 776", got)
	}
	if got := unsafe.Sizeof(cweVox{}); got != 4200 {
		t.Errorf("Sizeof(cweVox) = %d, want 4200", got)
	}
	if got := unsafe.Offsetof(cweVox{}.d); got != 8 {
		t.Errorf("Offsetof(cweVox.d) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(cweVox{}.q); got != 24 {
		t.Errorf("Offsetof(cweVox.q) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(cweVox{}.w); got != 2072 {
		t.Errorf("Offsetof(cweVox.w) = %d, want 2072", got)
	}
	if got := unsafe.Offsetof(cweVox{}.h); got != 4120 {
		t.Errorf("Offsetof(cweVox.h) = %d, want 4120", got)
	}
	if got := unsafe.Offsetof(cweVox{}.t); got != 4128 {
		t.Errorf("Offsetof(cweVox.t) = %d, want 4128", got)
	}
	if got := unsafe.Offsetof(cweVox{}.n); got != 4136 {
		t.Errorf("Offsetof(cweVox.n) = %d, want 4136", got)
	}
	if got := unsafe.Offsetof(cweVox{}.f); got != 4144 {
		t.Errorf("Offsetof(cweVox.f) = %d, want 4144", got)
	}
	if got := unsafe.Offsetof(cweVox{}.s0); got != 4152 {
		t.Errorf("Offsetof(cweVox.s0) = %d, want 4152", got)
	}
	if got := unsafe.Offsetof(cweVox{}.s1); got != 4160 {
		t.Errorf("Offsetof(cweVox.s1) = %d, want 4160", got)
	}
	if got := unsafe.Offsetof(cweVox{}.c); got != 4168 {
		t.Errorf("Offsetof(cweVox.c) = %d, want 4168", got)
	}
	if got := unsafe.Offsetof(cweVox{}.gate); got != 4176 {
		t.Errorf("Offsetof(cweVox.gate) = %d, want 4176", got)
	}
	if got := unsafe.Offsetof(cweVox{}.gg); got != 4184 {
		t.Errorf("Offsetof(cweVox.gg) = %d, want 4184", got)
	}
	if got := unsafe.Offsetof(cweVox{}.peak); got != 4192 {
		t.Errorf("Offsetof(cweVox.peak) = %d, want 4192", got)
	}
	if got := unsafe.Sizeof(deess{}); got != 952 {
		t.Errorf("Sizeof(deess) = %d, want 952", got)
	}
	if got := unsafe.Offsetof(deess{}.b); got != 0 {
		t.Errorf("Offsetof(deess.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(deess{}.env); got != 832 {
		t.Errorf("Offsetof(deess.env) = %d, want 832", got)
	}
	if got := unsafe.Offsetof(deess{}.gr); got != 840 {
		t.Errorf("Offsetof(deess.gr) = %d, want 840", got)
	}
	if got := unsafe.Offsetof(deess{}.bp); got != 848 {
		t.Errorf("Offsetof(deess.bp) = %d, want 848", got)
	}
	if got := unsafe.Sizeof(deessX{}); got != 128 {
		t.Errorf("Sizeof(deessX) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(deessX{}.hp); got != 0 {
		t.Errorf("Offsetof(deessX.hp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(deessX{}.env); got != 104 {
		t.Errorf("Offsetof(deessX.env) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(deessX{}.g); got != 112 {
		t.Errorf("Offsetof(deessX.g) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(deessX{}.gr); got != 120 {
		t.Errorf("Offsetof(deessX.gr) = %d, want 120", got)
	}
	if got := unsafe.Sizeof(digi{}); got != 2104 {
		t.Errorf("Sizeof(digi) = %d, want 2104", got)
	}
	if got := unsafe.Offsetof(digi{}.pk); got != 0 {
		t.Errorf("Offsetof(digi.pk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(digi{}.env); got != 8 {
		t.Errorf("Offsetof(digi.env) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(digi{}.gr); got != 16 {
		t.Errorf("Offsetof(digi.gr) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(digi{}.k); got != 24 {
		t.Errorf("Offsetof(digi.k) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(digi{}.tab); got != 48 {
		t.Errorf("Offsetof(digi.tab) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(digi{}.mk); got != 2096 {
		t.Errorf("Offsetof(digi.mk) = %d, want 2096", got)
	}
	if got := unsafe.Sizeof(dimX{}); got != 224 {
		t.Errorf("Sizeof(dimX) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(dimX{}.d); got != 0 {
		t.Errorf("Offsetof(dimX.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(dimX{}.hp); got != 8 {
		t.Errorf("Offsetof(dimX.hp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(dimX{}.lp); got != 112 {
		t.Errorf("Offsetof(dimX.lp) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(dimX{}.ph); got != 216 {
		t.Errorf("Offsetof(dimX.ph) = %d, want 216", got)
	}
	if got := unsafe.Sizeof(dl{}); got != 104 {
		t.Errorf("Sizeof(dl) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(dl{}.d); got != 0 {
		t.Errorf("Offsetof(dl.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(dl{}.lp); got != 16 {
		t.Errorf("Offsetof(dl.lp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(dl{}.hp); got != 48 {
		t.Errorf("Offsetof(dl.hp) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(dl{}.t); got != 80 {
		t.Errorf("Offsetof(dl.t) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(dl{}.ph); got != 88 {
		t.Errorf("Offsetof(dl.ph) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(dl{}.env); got != 96 {
		t.Errorf("Offsetof(dl.env) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(dlayPlus{}); got != 320 {
		t.Errorf("Sizeof(dlayPlus) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(dlayPlus{}.d); got != 0 {
		t.Errorf("Offsetof(dlayPlus.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(dlayPlus{}.hp); got != 16 {
		t.Errorf("Offsetof(dlayPlus.hp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(dlayPlus{}.lp); got != 120 {
		t.Errorf("Offsetof(dlayPlus.lp) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(dlayPlus{}.t); got != 224 {
		t.Errorf("Offsetof(dlayPlus.t) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(dly{}); got != 32 {
		t.Errorf("Sizeof(dly) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(dly{}.b); got != 0 {
		t.Errorf("Offsetof(dly.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(dly{}.i); got != 24 {
		t.Errorf("Offsetof(dly.i) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(done{}); got != 56 {
		t.Errorf("Sizeof(done) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(done{}.t); got != 0 {
		t.Errorf("Offsetof(done.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(done{}.l); got != 8 {
		t.Errorf("Offsetof(done.l) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(done{}.r); got != 32 {
		t.Errorf("Offsetof(done.r) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(drag{}); got != 128 {
		t.Errorf("Sizeof(drag) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(drag{}.kind); got != 0 {
		t.Errorf("Offsetof(drag.kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drag{}.x); got != 16 {
		t.Errorf("Offsetof(drag.x) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(drag{}.y); got != 24 {
		t.Errorf("Offsetof(drag.y) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(drag{}.clip); got != 32 {
		t.Errorf("Offsetof(drag.clip) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(drag{}.orig); got != 40 {
		t.Errorf("Offsetof(drag.orig) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(drag{}.trk); got != 48 {
		t.Errorf("Offsetof(drag.trk) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(drag{}.t0); got != 56 {
		t.Errorf("Offsetof(drag.t0) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(drag{}.moved); got != 64 {
		t.Errorf("Offsetof(drag.moved) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(drag{}.pt); got != 72 {
		t.Errorf("Offsetof(drag.pt) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(drag{}.lane); got != 80 {
		t.Errorf("Offsetof(drag.lane) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(drag{}.mode); got != 88 {
		t.Errorf("Offsetof(drag.mode) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(drag{}.slot); got != 96 {
		t.Errorf("Offsetof(drag.slot) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(drag{}.target); got != 104 {
		t.Errorf("Offsetof(drag.target) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(drag{}.gx); got != 112 {
		t.Errorf("Offsetof(drag.gx) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(drag{}.gy); got != 120 {
		t.Errorf("Offsetof(drag.gy) = %d, want 120", got)
	}
	if got := unsafe.Sizeof(drawList{}); got != 328 {
		t.Errorf("Sizeof(drawList) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(drawList{}.ops); got != 0 {
		t.Errorf("Offsetof(drawList.ops) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drawList{}.pts); got != 24 {
		t.Errorf("Offsetof(drawList.pts) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(drawList{}.gl); got != 48 {
		t.Errorf("Offsetof(drawList.gl) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(drawList{}.rows); got != 72 {
		t.Errorf("Offsetof(drawList.rows) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(drawList{}.pic); got != 96 {
		t.Errorf("Offsetof(drawList.pic) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(drawList{}.sum); got != 120 {
		t.Errorf("Offsetof(drawList.sum) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(drawList{}.was); got != 144 {
		t.Errorf("Offsetof(drawList.was) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(drawList{}.tw); got != 168 {
		t.Errorf("Offsetof(drawList.tw) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(drawList{}.th); got != 176 {
		t.Errorf("Offsetof(drawList.th) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(drawList{}.w); got != 184 {
		t.Errorf("Offsetof(drawList.w) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(drawList{}.h); got != 192 {
		t.Errorf("Offsetof(drawList.h) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(drawList{}.s); got != 200 {
		t.Errorf("Offsetof(drawList.s) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(drawList{}.pix); got != 208 {
		t.Errorf("Offsetof(drawList.pix) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(drawList{}.dirty); got != 216 {
		t.Errorf("Offsetof(drawList.dirty) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(drawList{}.all); got != 240 {
		t.Errorf("Offsetof(drawList.all) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(drawList{}.sh); got != 248 {
		t.Errorf("Offsetof(drawList.sh) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(drawList{}.px0); got != 256 {
		t.Errorf("Offsetof(drawList.px0) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(drawList{}.px1); got != 264 {
		t.Errorf("Offsetof(drawList.px1) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(drawList{}.helpers); got != 272 {
		t.Errorf("Offsetof(drawList.helpers) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(drawList{}.wg); got != 280 {
		t.Errorf("Offsetof(drawList.wg) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(drawList{}.wrong); got != 296 {
		t.Errorf("Offsetof(drawList.wrong) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(drawList{}.painted); got != 304 {
		t.Errorf("Offsetof(drawList.painted) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(drawList{}.tiles); got != 312 {
		t.Errorf("Offsetof(drawList.tiles) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(drawList{}.hot); got != 320 {
		t.Errorf("Offsetof(drawList.hot) = %d, want 320", got)
	}
	if got := unsafe.Sizeof(drawOp{}); got != 136 {
		t.Errorf("Sizeof(drawOp) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(drawOp{}.k); got != 0 {
		t.Errorf("Offsetof(drawOp.k) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drawOp{}.r); got != 1 {
		t.Errorf("Offsetof(drawOp.r) = %d, want 1", got)
	}
	if got := unsafe.Offsetof(drawOp{}.c0); got != 4 {
		t.Errorf("Offsetof(drawOp.c0) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(drawOp{}.c1); got != 8 {
		t.Errorf("Offsetof(drawOp.c1) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(drawOp{}.box); got != 16 {
		t.Errorf("Offsetof(drawOp.box) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(drawOp{}.f); got != 48 {
		t.Errorf("Offsetof(drawOp.f) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(drawOp{}.s); got != 104 {
		t.Errorf("Offsetof(drawOp.s) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(drawOp{}.i0); got != 112 {
		t.Errorf("Offsetof(drawOp.i0) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(drawOp{}.i1); got != 120 {
		t.Errorf("Offsetof(drawOp.i1) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(drawOp{}.ptr); got != 128 {
		t.Errorf("Offsetof(drawOp.ptr) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(drumUI{}); got != 88 {
		t.Errorf("Sizeof(drumUI) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(drumUI{}.page); got != 0 {
		t.Errorf("Offsetof(drumUI.page) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drumUI{}.vel); got != 8 {
		t.Errorf("Offsetof(drumUI.vel) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(drumUI{}.paint); got != 9 {
		t.Errorf("Offsetof(drumUI.paint) = %d, want 9", got)
	}
	if got := unsafe.Offsetof(drumUI{}.step); got != 16 {
		t.Errorf("Offsetof(drumUI.step) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(drumUI{}.row); got != 24 {
		t.Errorf("Offsetof(drumUI.row) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(drumUI{}.from); got != 32 {
		t.Errorf("Offsetof(drumUI.from) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(drumUI{}.y); got != 40 {
		t.Errorf("Offsetof(drumUI.y) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(drumUI{}.lastAt); got != 48 {
		t.Errorf("Offsetof(drumUI.lastAt) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(drumUI{}.box); got != 56 {
		t.Errorf("Offsetof(drumUI.box) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(drv{}); got != 16192 {
		t.Errorf("Sizeof(drv) = %d, want 16192", got)
	}
	if got := unsafe.Offsetof(drv{}.pre); got != 0 {
		t.Errorf("Offsetof(drv.pre) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drv{}.pos); got != 2144 {
		t.Errorf("Offsetof(drv.pos) = %d, want 2144", got)
	}
	if got := unsafe.Offsetof(drv{}.os); got != 4288 {
		t.Errorf("Offsetof(drv.os) = %d, want 4288", got)
	}
	if got := unsafe.Offsetof(drv{}.m); got != 5824 {
		t.Errorf("Offsetof(drv.m) = %d, want 5824", got)
	}
	if got := unsafe.Offsetof(drv{}.key); got != 5832 {
		t.Errorf("Offsetof(drv.key) = %d, want 5832", got)
	}
	if got := unsafe.Offsetof(drv{}.lvl); got != 5896 {
		t.Errorf("Offsetof(drv.lvl) = %d, want 5896", got)
	}
	if got := unsafe.Offsetof(drv{}.tab); got != 5904 {
		t.Errorf("Offsetof(drv.tab) = %d, want 5904", got)
	}
	if got := unsafe.Offsetof(drv{}.tk); got != 14104 {
		t.Errorf("Offsetof(drv.tk) = %d, want 14104", got)
	}
	if got := unsafe.Offsetof(drv{}.dl); got != 14128 {
		t.Errorf("Offsetof(drv.dl) = %d, want 14128", got)
	}
	if got := unsafe.Offsetof(drv{}.dry); got != 14144 {
		t.Errorf("Offsetof(drv.dry) = %d, want 14144", got)
	}
	if got := unsafe.Sizeof(drvModel{}); got != 496 {
		t.Errorf("Sizeof(drvModel) = %d, want 496", got)
	}
	if got := unsafe.Offsetof(drvModel{}.name); got != 0 {
		t.Errorf("Offsetof(drvModel.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drvModel{}.drive); got != 16 {
		t.Errorf("Offsetof(drvModel.drive) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(drvModel{}.small); got != 40 {
		t.Errorf("Offsetof(drvModel.small) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(drvModel{}.tones); got != 64 {
		t.Errorf("Offsetof(drvModel.tones) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(drvModel{}.full); got != 88 {
		t.Errorf("Offsetof(drvModel.full) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(drvModel{}.lev); got != 240 {
		t.Errorf("Offsetof(drvModel.lev) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(drvModel{}.hard); got != 280 {
		t.Errorf("Offsetof(drvModel.hard) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(drvModel{}.neg); got != 288 {
		t.Errorf("Offsetof(drvModel.neg) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(drvModel{}.lean); got != 296 {
		t.Errorf("Offsetof(drvModel.lean) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(drvModel{}.mid); got != 304 {
		t.Errorf("Offsetof(drvModel.mid) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(drvModel{}.dry); got != 312 {
		t.Errorf("Offsetof(drvModel.dry) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(drvModel{}.before); got != 320 {
		t.Errorf("Offsetof(drvModel.before) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(drvModel{}.behind); got != 328 {
		t.Errorf("Offsetof(drvModel.behind) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(drvModel{}.mu); got != 488 {
		t.Errorf("Offsetof(drvModel.mu) = %d, want 488", got)
	}
	if got := unsafe.Sizeof(drvTone{}); got != 48 {
		t.Errorf("Sizeof(drvTone) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(drvTone{}.at); got != 0 {
		t.Errorf("Offsetof(drvTone.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(drvTone{}.c); got != 24 {
		t.Errorf("Offsetof(drvTone.c) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(duckSt{}); got != 480 {
		t.Errorf("Sizeof(duckSt) = %d, want 480", got)
	}
	if got := unsafe.Offsetof(duckSt{}.from); got != 0 {
		t.Errorf("Offsetof(duckSt.from) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(duckSt{}.lv); got != 8 {
		t.Errorf("Offsetof(duckSt.lv) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(duckSt{}.env); got != 16 {
		t.Errorf("Offsetof(duckSt.env) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(duckSt{}.g); got != 24 {
		t.Errorf("Offsetof(duckSt.g) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(duckSt{}.lo); got != 32 {
		t.Errorf("Offsetof(duckSt.lo) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(duckSt{}.hi); got != 240 {
		t.Errorf("Offsetof(duckSt.hi) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(duckSt{}.split); got != 448 {
		t.Errorf("Offsetof(duckSt.split) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(duckSt{}.k); got != 456 {
		t.Errorf("Offsetof(duckSt.k) = %d, want 456", got)
	}
	if got := unsafe.Offsetof(duckSt{}.low); got != 472 {
		t.Errorf("Offsetof(duckSt.low) = %d, want 472", got)
	}
	if got := unsafe.Sizeof(ducker{}); got != 136 {
		t.Errorf("Sizeof(ducker) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(dwRegion{}); got != 104 {
		t.Errorf("Sizeof(dwRegion) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.root); got != 0 {
		t.Errorf("Offsetof(dwRegion.root) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.loK); got != 8 {
		t.Errorf("Offsetof(dwRegion.loK) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.hiK); got != 16 {
		t.Errorf("Offsetof(dwRegion.hiK) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.loV); got != 24 {
		t.Errorf("Offsetof(dwRegion.loV) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.hiV); got != 32 {
		t.Errorf("Offsetof(dwRegion.hiV) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.gain); got != 40 {
		t.Errorf("Offsetof(dwRegion.gain) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.pan); got != 48 {
		t.Errorf("Offsetof(dwRegion.pan) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.name); got != 56 {
		t.Errorf("Offsetof(dwRegion.name) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.path); got != 72 {
		t.Errorf("Offsetof(dwRegion.path) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.la); got != 88 {
		t.Errorf("Offsetof(dwRegion.la) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(dwRegion{}.lb); got != 96 {
		t.Errorf("Offsetof(dwRegion.lb) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(ev{}); got != 16 {
		t.Errorf("Sizeof(ev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(ev{}.t); got != 0 {
		t.Errorf("Offsetof(ev.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ev{}.b); got != 8 {
		t.Errorf("Offsetof(ev.b) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(exciteX{}); got != 224 {
		t.Errorf("Sizeof(exciteX) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(exciteX{}.hp); got != 0 {
		t.Errorf("Offsetof(exciteX.hp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(exciteX{}.h2); got != 104 {
		t.Errorf("Offsetof(exciteX.h2) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(exciteX{}.env); got != 208 {
		t.Errorf("Offsetof(exciteX.env) = %d, want 208", got)
	}
	if got := unsafe.Sizeof(expSet{}); got != 56 {
		t.Errorf("Sizeof(expSet) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(expSet{}.what); got != 0 {
		t.Errorf("Offsetof(expSet.what) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(expSet{}.kind); got != 8 {
		t.Errorf("Offsetof(expSet.kind) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(expSet{}.rate); got != 16 {
		t.Errorf("Offsetof(expSet.rate) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(expSet{}.bits); got != 24 {
		t.Errorf("Offsetof(expSet.bits) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(expSet{}.kbps); got != 32 {
		t.Errorf("Offsetof(expSet.kbps) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(expSet{}.rng); got != 40 {
		t.Errorf("Offsetof(expSet.rng) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(expSet{}.zip); got != 48 {
		t.Errorf("Offsetof(expSet.zip) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(fbState{}); got != 40 {
		t.Errorf("Sizeof(fbState) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(fbState{}.cat); got != 0 {
		t.Errorf("Offsetof(fbState.cat) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fbState{}.find); got != 16 {
		t.Errorf("Offsetof(fbState.find) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fbState{}.sy); got != 32 {
		t.Errorf("Offsetof(fbState.sy) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(fbank{}); got != 32 {
		t.Errorf("Sizeof(fbank) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(fbank{}.b); got != 0 {
		t.Errorf("Offsetof(fbank.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fbank{}.w); got != 24 {
		t.Errorf("Offsetof(fbank.w) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(fdn{}); got != 424 {
		t.Errorf("Sizeof(fdn) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(fdn{}.d); got != 0 {
		t.Errorf("Offsetof(fdn.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fdn{}.lp); got != 64 {
		t.Errorf("Offsetof(fdn.lp) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(fdn{}.hp); got != 192 {
		t.Errorf("Offsetof(fdn.hp) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(fdn{}.ap); got != 320 {
		t.Errorf("Offsetof(fdn.ap) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(fdn{}.pre); got != 384 {
		t.Errorf("Offsetof(fdn.pre) = %d, want 384", got)
	}
	if got := unsafe.Offsetof(fdn{}.er); got != 400 {
		t.Errorf("Offsetof(fdn.er) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(fdn{}.ph); got != 408 {
		t.Errorf("Offsetof(fdn.ph) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(fdn{}.size); got != 416 {
		t.Errorf("Offsetof(fdn.size) = %d, want 416", got)
	}
	if got := unsafe.Sizeof(features{}); got != 48 {
		t.Errorf("Sizeof(features) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(features{}.mid); got != 0 {
		t.Errorf("Offsetof(features.mid) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(features{}.side); got != 24 {
		t.Errorf("Offsetof(features.side) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(fet{}); got != 136 {
		t.Errorf("Sizeof(fet) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(fet76{}); got != 24 {
		t.Errorf("Sizeof(fet76) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(fet76{}.env); got != 0 {
		t.Errorf("Offsetof(fet76.env) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fet76{}.gr); got != 8 {
		t.Errorf("Offsetof(fet76.gr) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(fet76{}.dc); got != 16 {
		t.Errorf("Offsetof(fet76.dc) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(file{}); got != 56 {
		t.Errorf("Sizeof(file) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(file{}.path); got != 0 {
		t.Errorf("Offsetof(file.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(file{}.key); got != 16 {
		t.Errorf("Offsetof(file.key) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(file{}.src); got != 32 {
		t.Errorf("Offsetof(file.src) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(file{}.used); got != 40 {
		t.Errorf("Offsetof(file.used) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(file{}.mid); got != 48 {
		t.Errorf("Offsetof(file.mid) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(finger{}); got != 136 {
		t.Errorf("Sizeof(finger) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(finger{}.id); got != 0 {
		t.Errorf("Offsetof(finger.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(finger{}.mode); got != 8 {
		t.Errorf("Offsetof(finger.mode) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(finger{}.x0); got != 16 {
		t.Errorf("Offsetof(finger.x0) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(finger{}.y0); got != 24 {
		t.Errorf("Offsetof(finger.y0) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(finger{}.x); got != 32 {
		t.Errorf("Offsetof(finger.x) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(finger{}.y); got != 40 {
		t.Errorf("Offsetof(finger.y) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(finger{}.ox); got != 48 {
		t.Errorf("Offsetof(finger.ox) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(finger{}.oy); got != 56 {
		t.Errorf("Offsetof(finger.oy) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(finger{}.t0); got != 64 {
		t.Errorf("Offsetof(finger.t0) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(finger{}.tm); got != 72 {
		t.Errorf("Offsetof(finger.tm) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(finger{}.vx); got != 80 {
		t.Errorf("Offsetof(finger.vx) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(finger{}.vy); got != 88 {
		t.Errorf("Offsetof(finger.vy) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(finger{}.far); got != 96 {
		t.Errorf("Offsetof(finger.far) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(finger{}.still); got != 104 {
		t.Errorf("Offsetof(finger.still) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(finger{}.key); got != 112 {
		t.Errorf("Offsetof(finger.key) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(finger{}.zone); got != 120 {
		t.Errorf("Offsetof(finger.zone) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(finger{}.held); got != 128 {
		t.Errorf("Offsetof(finger.held) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(fingerEv{}); got != 80 {
		t.Errorf("Sizeof(fingerEv) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.kind); got != 0 {
		t.Errorf("Offsetof(fingerEv.kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.id); got != 8 {
		t.Errorf("Offsetof(fingerEv.id) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.x); got != 16 {
		t.Errorf("Offsetof(fingerEv.x) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.y); got != 24 {
		t.Errorf("Offsetof(fingerEv.y) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.t); got != 32 {
		t.Errorf("Offsetof(fingerEv.t) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.mouse); got != 40 {
		t.Errorf("Offsetof(fingerEv.mouse) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.btn); got != 48 {
		t.Errorf("Offsetof(fingerEv.btn) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.first); got != 56 {
		t.Errorf("Offsetof(fingerEv.first) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(fingerEv{}.files); got != 64 {
		t.Errorf("Offsetof(fingerEv.files) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(fitter{}); got != 200 {
		t.Errorf("Sizeof(fitter) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(fitter{}.defs); got != 0 {
		t.Errorf("Offsetof(fitter.defs) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fitter{}.p); got != 24 {
		t.Errorf("Offsetof(fitter.p) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(fitter{}.on); got != 48 {
		t.Errorf("Offsetof(fitter.on) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(fitter{}.l); got != 72 {
		t.Errorf("Offsetof(fitter.l) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(fitter{}.r); got != 96 {
		t.Errorf("Offsetof(fitter.r) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(fitter{}.want); got != 120 {
		t.Errorf("Offsetof(fitter.want) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(fitter{}.pre); got != 168 {
		t.Errorf("Offsetof(fitter.pre) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(fitter{}.bpm); got != 176 {
		t.Errorf("Offsetof(fitter.bpm) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(fitter{}.key); got != 184 {
		t.Errorf("Offsetof(fitter.key) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(fitter{}.scale); got != 192 {
		t.Errorf("Offsetof(fitter.scale) = %d, want 192", got)
	}
	if got := unsafe.Sizeof(flArr{}); got != 72 {
		t.Errorf("Sizeof(flArr) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(flArr{}.name); got != 0 {
		t.Errorf("Offsetof(flArr.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flArr{}.items); got != 16 {
		t.Errorf("Offsetof(flArr.items) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(flArr{}.tracks); got != 40 {
		t.Errorf("Offsetof(flArr.tracks) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(flArr{}.marks); got != 48 {
		t.Errorf("Offsetof(flArr.marks) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(flChan{}); got != 352 {
		t.Errorf("Sizeof(flChan) = %d, want 352", got)
	}
	if got := unsafe.Offsetof(flChan{}.iid); got != 168 {
		t.Errorf("Offsetof(flChan.iid) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(flChan{}.typ); got != 176 {
		t.Errorf("Offsetof(flChan.typ) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(flChan{}.path); got != 184 {
		t.Errorf("Offsetof(flChan.path) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(flChan{}.vol); got != 200 {
		t.Errorf("Offsetof(flChan.vol) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(flChan{}.pan); got != 208 {
		t.Errorf("Offsetof(flChan.pan) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(flChan{}.cents); got != 216 {
		t.Errorf("Offsetof(flChan.cents) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(flChan{}.muted); got != 224 {
		t.Errorf("Offsetof(flChan.muted) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(flChan{}.insert); got != 232 {
		t.Errorf("Offsetof(flChan.insert) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(flChan{}.root); got != 240 {
		t.Errorf("Offsetof(flChan.root) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(flChan{}.rev); got != 248 {
		t.Errorf("Offsetof(flChan.rev) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(flChan{}.cut); got != 256 {
		t.Errorf("Offsetof(flChan.cut) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(flChan{}.from); got != 272 {
		t.Errorf("Offsetof(flChan.from) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(flChan{}.len); got != 280 {
		t.Errorf("Offsetof(flChan.len) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(flChan{}.stretch); got != 288 {
		t.Errorf("Offsetof(flChan.stretch) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(flChan{}.stMode); got != 296 {
		t.Errorf("Offsetof(flChan.stMode) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(flChan{}.stCents); got != 304 {
		t.Errorf("Offsetof(flChan.stCents) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(flChan{}.lo); got != 312 {
		t.Errorf("Offsetof(flChan.lo) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(flChan{}.hi); got != 320 {
		t.Errorf("Offsetof(flChan.hi) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(flChan{}.pts); got != 328 {
		t.Errorf("Offsetof(flChan.pts) = %d, want 328", got)
	}
	if got := unsafe.Sizeof(flEvent{}); got != 40 {
		t.Errorf("Sizeof(flEvent) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(flEvent{}.id); got != 0 {
		t.Errorf("Offsetof(flEvent.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flEvent{}.v); got != 8 {
		t.Errorf("Offsetof(flEvent.v) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(flEvent{}.b); got != 16 {
		t.Errorf("Offsetof(flEvent.b) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(flInsert{}); got != 232 {
		t.Errorf("Sizeof(flInsert) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(flInsert{}.name); got != 0 {
		t.Errorf("Offsetof(flInsert.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flInsert{}.flags); got != 16 {
		t.Errorf("Offsetof(flInsert.flags) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(flInsert{}.slots); got != 24 {
		t.Errorf("Offsetof(flInsert.slots) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flInsert{}.vol); got != 104 {
		t.Errorf("Offsetof(flInsert.vol) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(flInsert{}.pan); got != 112 {
		t.Errorf("Offsetof(flInsert.pan) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(flInsert{}.sep); got != 120 {
		t.Errorf("Offsetof(flInsert.sep) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(flInsert{}.eq); got != 128 {
		t.Errorf("Offsetof(flInsert.eq) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(flInsert{}.routes); got != 200 {
		t.Errorf("Offsetof(flInsert.routes) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(flInsert{}.sends); got != 224 {
		t.Errorf("Offsetof(flInsert.sends) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(flItem{}); got != 72 {
		t.Errorf("Sizeof(flItem) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(flItem{}.at); got != 0 {
		t.Errorf("Offsetof(flItem.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flItem{}.len); got != 8 {
		t.Errorf("Offsetof(flItem.len) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(flItem{}.pat); got != 16 {
		t.Errorf("Offsetof(flItem.pat) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(flItem{}.ch); got != 24 {
		t.Errorf("Offsetof(flItem.ch) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flItem{}.track); got != 32 {
		t.Errorf("Offsetof(flItem.track) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(flItem{}.mute); got != 40 {
		t.Errorf("Offsetof(flItem.mute) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(flItem{}.a); got != 48 {
		t.Errorf("Offsetof(flItem.a) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(flItem{}.b); got != 56 {
		t.Errorf("Offsetof(flItem.b) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(flItem{}.unsliced); got != 64 {
		t.Errorf("Offsetof(flItem.unsliced) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(flLink{}); got != 24 {
		t.Errorf("Sizeof(flLink) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flLink{}.ch); got != 0 {
		t.Errorf("Offsetof(flLink.ch) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flLink{}.param); got != 8 {
		t.Errorf("Offsetof(flLink.param) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(flLink{}.dest); got != 16 {
		t.Errorf("Offsetof(flLink.dest) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(flMissing{}); got != 176 {
		t.Errorf("Sizeof(flMissing) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(flMissing{}.off); got != 0 {
		t.Errorf("Offsetof(flMissing.off) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flMissing{}.near); got != 24 {
		t.Errorf("Offsetof(flMissing.near) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flMissing{}.plug); got != 48 {
		t.Errorf("Offsetof(flMissing.plug) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(flMissing{}.stand); got != 72 {
		t.Errorf("Offsetof(flMissing.stand) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(flMissing{}.files); got != 96 {
		t.Errorf("Offsetof(flMissing.files) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(flMissing{}.silent); got != 120 {
		t.Errorf("Offsetof(flMissing.silent) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(flMissing{}.mine); got != 144 {
		t.Errorf("Offsetof(flMissing.mine) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(flMissing{}.seen); got != 168 {
		t.Errorf("Offsetof(flMissing.seen) = %d, want 168", got)
	}
	if got := unsafe.Sizeof(flNote{}); got != 48 {
		t.Errorf("Sizeof(flNote) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(flNote{}.at); got != 0 {
		t.Errorf("Offsetof(flNote.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flNote{}.dur); got != 8 {
		t.Errorf("Offsetof(flNote.dur) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(flNote{}.ch); got != 16 {
		t.Errorf("Offsetof(flNote.ch) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(flNote{}.key); got != 24 {
		t.Errorf("Offsetof(flNote.key) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flNote{}.vel); got != 32 {
		t.Errorf("Offsetof(flNote.vel) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(flNote{}.slide); got != 40 {
		t.Errorf("Offsetof(flNote.slide) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(flPat{}); got != 40 {
		t.Errorf("Sizeof(flPat) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(flPat{}.name); got != 0 {
		t.Errorf("Offsetof(flPat.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flPat{}.notes); got != 16 {
		t.Errorf("Offsetof(flPat.notes) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(flPlug{}); got != 168 {
		t.Errorf("Sizeof(flPlug) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(flPlug{}.name); got != 0 {
		t.Errorf("Offsetof(flPlug.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flPlug{}.kind); got != 16 {
		t.Errorf("Offsetof(flPlug.kind) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(flPlug{}.data); got != 32 {
		t.Errorf("Offsetof(flPlug.data) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(flPlug{}.vst); got != 56 {
		t.Errorf("Offsetof(flPlug.vst) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(flPlug{}.maker); got != 72 {
		t.Errorf("Offsetof(flPlug.maker) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(flPlug{}.file); got != 88 {
		t.Errorf("Offsetof(flPlug.file) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(flPlug{}.guid); got != 104 {
		t.Errorf("Offsetof(flPlug.guid) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(flPlug{}.state); got != 128 {
		t.Errorf("Offsetof(flPlug.state) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(flPlug{}.mix); got != 152 {
		t.Errorf("Offsetof(flPlug.mix) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(flPlug{}.off); got != 160 {
		t.Errorf("Offsetof(flPlug.off) = %d, want 160", got)
	}
	if got := unsafe.Sizeof(flPoint{}); got != 24 {
		t.Errorf("Sizeof(flPoint) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flPoint{}.t); got != 0 {
		t.Errorf("Offsetof(flPoint.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flPoint{}.v); got != 8 {
		t.Errorf("Offsetof(flPoint.v) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(flPoint{}.bend); got != 16 {
		t.Errorf("Offsetof(flPoint.bend) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(flSong{}); got != 240 {
		t.Errorf("Sizeof(flSong) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(flSong{}.ver); got != 0 {
		t.Errorf("Offsetof(flSong.ver) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flSong{}.title); got != 24 {
		t.Errorf("Offsetof(flSong.title) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flSong{}.form); got != 40 {
		t.Errorf("Offsetof(flSong.form) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(flSong{}.ppq); got != 48 {
		t.Errorf("Offsetof(flSong.ppq) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(flSong{}.bpm); got != 56 {
		t.Errorf("Offsetof(flSong.bpm) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(flSong{}.noBPM); got != 64 {
		t.Errorf("Offsetof(flSong.noBPM) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(flSong{}.sig); got != 72 {
		t.Errorf("Offsetof(flSong.sig) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(flSong{}.cur); got != 80 {
		t.Errorf("Offsetof(flSong.cur) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(flSong{}.swing); got != 88 {
		t.Errorf("Offsetof(flSong.swing) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(flSong{}.chans); got != 96 {
		t.Errorf("Offsetof(flSong.chans) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(flSong{}.pats); got != 120 {
		t.Errorf("Offsetof(flSong.pats) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(flSong{}.arrs); got != 128 {
		t.Errorf("Offsetof(flSong.arrs) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(flSong{}.ins); got != 152 {
		t.Errorf("Offsetof(flSong.ins) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(flSong{}.links); got != 176 {
		t.Errorf("Offsetof(flSong.links) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(flSong{}.loose); got != 200 {
		t.Errorf("Offsetof(flSong.loose) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(flSong{}.pitch); got != 224 {
		t.Errorf("Offsetof(flSong.pitch) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(flSong{}.readable); got != 232 {
		t.Errorf("Offsetof(flSong.readable) = %d, want 232", got)
	}
	if got := unsafe.Sizeof(flTrack{}); got != 24 {
		t.Errorf("Sizeof(flTrack) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(flTrack{}.name); got != 0 {
		t.Errorf("Offsetof(flTrack.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(flTrack{}.off); got != 16 {
		t.Errorf("Offsetof(flTrack.off) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(float6{}); got != 1864 {
		t.Errorf("Sizeof(float6) = %d, want 1864", got)
	}
	if got := unsafe.Offsetof(float6{}.b); got != 8 {
		t.Errorf("Offsetof(float6.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(float6{}.hp); got != 1448 {
		t.Errorf("Offsetof(float6.hp) = %d, want 1448", got)
	}
	if got := unsafe.Offsetof(float6{}.lp); got != 1656 {
		t.Errorf("Offsetof(float6.lp) = %d, want 1656", got)
	}
	if got := unsafe.Sizeof(floatBand{}); got != 240 {
		t.Errorf("Sizeof(floatBand) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(floatBand{}.ear); got != 0 {
		t.Errorf("Offsetof(floatBand.ear) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(floatBand{}.eq); got != 104 {
		t.Errorf("Offsetof(floatBand.eq) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(floatBand{}.e); got != 208 {
		t.Errorf("Offsetof(floatBand.e) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(floatBand{}.w); got != 216 {
		t.Errorf("Offsetof(floatBand.w) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(floatBand{}.s); got != 224 {
		t.Errorf("Offsetof(floatBand.s) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(floatBand{}.on); got != 232 {
		t.Errorf("Offsetof(floatBand.on) = %d, want 232", got)
	}
	if got := unsafe.Sizeof(fpcPad{}); got != 64 {
		t.Errorf("Sizeof(fpcPad) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.name); got != 0 {
		t.Errorf("Offsetof(fpcPad.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.path); got != 16 {
		t.Errorf("Offsetof(fpcPad.path) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.note); got != 32 {
		t.Errorf("Offsetof(fpcPad.note) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.vol); got != 40 {
		t.Errorf("Offsetof(fpcPad.vol) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.pan); got != 48 {
		t.Errorf("Offsetof(fpcPad.pan) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(fpcPad{}.cut); got != 56 {
		t.Errorf("Offsetof(fpcPad.cut) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(fpt{}); got != 24 {
		t.Errorf("Sizeof(fpt) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(fpt{}.x); got != 0 {
		t.Errorf("Offsetof(fpt.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fpt{}.y); got != 8 {
		t.Errorf("Offsetof(fpt.y) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(fpt{}.on); got != 16 {
		t.Errorf("Offsetof(fpt.on) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(fxItem{}); got != 48 {
		t.Errorf("Sizeof(fxItem) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(fxItem{}.look); got != 8 {
		t.Errorf("Offsetof(fxItem.look) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(fxItem{}.name); got != 16 {
		t.Errorf("Offsetof(fxItem.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fxItem{}.desc); got != 32 {
		t.Errorf("Offsetof(fxItem.desc) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(gap{}); got != 48 {
		t.Errorf("Sizeof(gap) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(gap{}.kind); got != 0 {
		t.Errorf("Offsetof(gap.kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(gap{}.what); got != 8 {
		t.Errorf("Offsetof(gap.what) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(gap{}.on); got != 24 {
		t.Errorf("Offsetof(gap.on) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(gapText{}); got != 32 {
		t.Errorf("Sizeof(gapText) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(gapText{}.head); got != 0 {
		t.Errorf("Offsetof(gapText.head) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(gapText{}.body); got != 16 {
		t.Errorf("Offsetof(gapText.body) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(gate{}); got != 160 {
		t.Errorf("Sizeof(gate) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(gate{}.hold); got != 136 {
		t.Errorf("Offsetof(gate.hold) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(gate{}.open); got != 144 {
		t.Errorf("Offsetof(gate.open) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(gate{}.showGR); got != 152 {
		t.Errorf("Offsetof(gate.showGR) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(gateX{}); got != 600 {
		t.Errorf("Sizeof(gateX) = %d, want 600", got)
	}
	if got := unsafe.Offsetof(gateX{}.env); got != 0 {
		t.Errorf("Offsetof(gateX.env) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(gateX{}.g); got != 8 {
		t.Errorf("Offsetof(gateX.g) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(gateX{}.gr); got != 16 {
		t.Errorf("Offsetof(gateX.gr) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(gateX{}.hold); got != 24 {
		t.Errorf("Offsetof(gateX.hold) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(gateX{}.pk); got != 32 {
		t.Errorf("Offsetof(gateX.pk) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(gateX{}.at); got != 304 {
		t.Errorf("Offsetof(gateX.at) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(gateX{}.a); got != 576 {
		t.Errorf("Offsetof(gateX.a) = %d, want 576", got)
	}
	if got := unsafe.Offsetof(gateX{}.n); got != 584 {
		t.Errorf("Offsetof(gateX.n) = %d, want 584", got)
	}
	if got := unsafe.Offsetof(gateX{}.now); got != 592 {
		t.Errorf("Offsetof(gateX.now) = %d, want 592", got)
	}
	if got := unsafe.Sizeof(glide{}); got != 396176 {
		t.Errorf("Sizeof(glide) = %d, want 396176", got)
	}
	if got := unsafe.Offsetof(glide{}.in); got != 0 {
		t.Errorf("Offsetof(glide.in) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(glide{}.out); got != 131200 {
		t.Errorf("Offsetof(glide.out) = %d, want 131200", got)
	}
	if got := unsafe.Offsetof(glide{}.n); got != 393344 {
		t.Errorf("Offsetof(glide.n) = %d, want 393344", got)
	}
	if got := unsafe.Offsetof(glide{}.next); got != 393352 {
		t.Errorf("Offsetof(glide.next) = %d, want 393352", got)
	}
	if got := unsafe.Offsetof(glide{}.hop); got != 393360 {
		t.Errorf("Offsetof(glide.hop) = %d, want 393360", got)
	}
	if got := unsafe.Offsetof(glide{}.f); got != 393368 {
		t.Errorf("Offsetof(glide.f) = %d, want 393368", got)
	}
	if got := unsafe.Offsetof(glide{}.re); got != 393376 {
		t.Errorf("Offsetof(glide.re) = %d, want 393376", got)
	}
	if got := unsafe.Offsetof(glide{}.im); got != 393400 {
		t.Errorf("Offsetof(glide.im) = %d, want 393400", got)
	}
	if got := unsafe.Offsetof(glide{}.dr); got != 393424 {
		t.Errorf("Offsetof(glide.dr) = %d, want 393424", got)
	}
	if got := unsafe.Offsetof(glide{}.di); got != 393448 {
		t.Errorf("Offsetof(glide.di) = %d, want 393448", got)
	}
	if got := unsafe.Offsetof(glide{}.mag); got != 393472 {
		t.Errorf("Offsetof(glide.mag) = %d, want 393472", got)
	}
	if got := unsafe.Offsetof(glide{}.ph); got != 393520 {
		t.Errorf("Offsetof(glide.ph) = %d, want 393520", got)
	}
	if got := unsafe.Offsetof(glide{}.sum); got != 393568 {
		t.Errorf("Offsetof(glide.sum) = %d, want 393568", got)
	}
	if got := unsafe.Offsetof(glide{}.sum0); got != 393592 {
		t.Errorf("Offsetof(glide.sum0) = %d, want 393592", got)
	}
	if got := unsafe.Offsetof(glide{}.dt); got != 393616 {
		t.Errorf("Offsetof(glide.dt) = %d, want 393616", got)
	}
	if got := unsafe.Offsetof(glide{}.dt0); got != 393664 {
		t.Errorf("Offsetof(glide.dt0) = %d, want 393664", got)
	}
	if got := unsafe.Offsetof(glide{}.syn); got != 393712 {
		t.Errorf("Offsetof(glide.syn) = %d, want 393712", got)
	}
	if got := unsafe.Offsetof(glide{}.syn0); got != 393760 {
		t.Errorf("Offsetof(glide.syn0) = %d, want 393760", got)
	}
	if got := unsafe.Offsetof(glide{}.heap); got != 393808 {
		t.Errorf("Offsetof(glide.heap) = %d, want 393808", got)
	}
	if got := unsafe.Offsetof(glide{}.done); got != 394000 {
		t.Errorf("Offsetof(glide.done) = %d, want 394000", got)
	}
	if got := unsafe.Offsetof(glide{}.s0); got != 394024 {
		t.Errorf("Offsetof(glide.s0) = %d, want 394024", got)
	}
	if got := unsafe.Offsetof(glide{}.top0); got != 394032 {
		t.Errorf("Offsetof(glide.top0) = %d, want 394032", got)
	}
	if got := unsafe.Offsetof(glide{}.qs); got != 394040 {
		t.Errorf("Offsetof(glide.qs) = %d, want 394040", got)
	}
	if got := unsafe.Offsetof(glide{}.rnd); got != 396088 {
		t.Errorf("Offsetof(glide.rnd) = %d, want 396088", got)
	}
	if got := unsafe.Offsetof(glide{}.env); got != 396096 {
		t.Errorf("Offsetof(glide.env) = %d, want 396096", got)
	}
	if got := unsafe.Offsetof(glide{}.per); got != 396144 {
		t.Errorf("Offsetof(glide.per) = %d, want 396144", got)
	}
	if got := unsafe.Offsetof(glide{}.que); got != 396152 {
		t.Errorf("Offsetof(glide.que) = %d, want 396152", got)
	}
	if got := unsafe.Sizeof(glideFX{}); got != 2072 {
		t.Errorf("Sizeof(glideFX) = %d, want 2072", got)
	}
	if got := unsafe.Offsetof(glideFX{}.dl); got != 0 {
		t.Errorf("Offsetof(glideFX.dl) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(glideFX{}.a); got != 16 {
		t.Errorf("Offsetof(glideFX.a) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(glideFX{}.b); got != 1040 {
		t.Errorf("Offsetof(glideFX.b) = %d, want 1040", got)
	}
	if got := unsafe.Offsetof(glideFX{}.f); got != 2064 {
		t.Errorf("Offsetof(glideFX.f) = %d, want 2064", got)
	}
	if got := unsafe.Sizeof(glyph{}); got != 64 {
		t.Errorf("Sizeof(glyph) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(glyph{}.id); got != 0 {
		t.Errorf("Offsetof(glyph.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(glyph{}.w); got != 8 {
		t.Errorf("Offsetof(glyph.w) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(glyph{}.h); got != 16 {
		t.Errorf("Offsetof(glyph.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(glyph{}.ox); got != 24 {
		t.Errorf("Offsetof(glyph.ox) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(glyph{}.oy); got != 32 {
		t.Errorf("Offsetof(glyph.oy) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(glyph{}.m); got != 40 {
		t.Errorf("Offsetof(glyph.m) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(glyphAt{}); got != 24 {
		t.Errorf("Sizeof(glyphAt) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(glyphAt{}.g); got != 0 {
		t.Errorf("Offsetof(glyphAt.g) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(glyphAt{}.gx); got != 8 {
		t.Errorf("Offsetof(glyphAt.gx) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(glyphAt{}.gy); got != 16 {
		t.Errorf("Offsetof(glyphAt.gy) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(got{}); got != 24 {
		t.Errorf("Sizeof(got) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(got{}.first); got != 0 {
		t.Errorf("Offsetof(got.first) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(got{}.n); got != 8 {
		t.Errorf("Offsetof(got.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(got{}.frames); got != 16 {
		t.Errorf("Offsetof(got.frames) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(gotFile{}); got != 72 {
		t.Errorf("Sizeof(gotFile) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(gotFile{}.path); got != 0 {
		t.Errorf("Offsetof(gotFile.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(gotFile{}.name); got != 16 {
		t.Errorf("Offsetof(gotFile.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(gotFile{}.size); got != 32 {
		t.Errorf("Offsetof(gotFile.size) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(gotFile{}.mod); got != 40 {
		t.Errorf("Offsetof(gotFile.mod) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(gotFile{}.on); got != 64 {
		t.Errorf("Offsetof(gotFile.on) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(gotFile{}.ready); got != 65 {
		t.Errorf("Offsetof(gotFile.ready) = %d, want 65", got)
	}
	if got := unsafe.Offsetof(gotFile{}.fresh); got != 66 {
		t.Errorf("Offsetof(gotFile.fresh) = %d, want 66", got)
	}
	if got := unsafe.Sizeof(grFn{}); got != 16 {
		t.Errorf("Sizeof(grFn) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(grFn{}.f); got != 0 {
		t.Errorf("Offsetof(grFn.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(grFn{}.g); got != 8 {
		t.Errorf("Offsetof(grFn.g) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(graphEQ{}); got != 728 {
		t.Errorf("Sizeof(graphEQ) = %d, want 728", got)
	}
	if got := unsafe.Offsetof(graphEQ{}.b); got != 0 {
		t.Errorf("Offsetof(graphEQ.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(gshift{}); got != 24 {
		t.Errorf("Sizeof(gshift) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(gshift{}.d); got != 0 {
		t.Errorf("Offsetof(gshift.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(gshift{}.ph); got != 16 {
		t.Errorf("Offsetof(gshift.ph) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(hall{}); got != 147632 {
		t.Errorf("Sizeof(hall) = %d, want 147632", got)
	}
	if got := unsafe.Offsetof(hall{}.d); got != 0 {
		t.Errorf("Offsetof(hall.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(hall{}.n); got != 131072 {
		t.Errorf("Offsetof(hall.n) = %d, want 131072", got)
	}
	if got := unsafe.Offsetof(hall{}.lp); got != 131080 {
		t.Errorf("Offsetof(hall.lp) = %d, want 131080", got)
	}
	if got := unsafe.Offsetof(hall{}.hp); got != 131112 {
		t.Errorf("Offsetof(hall.hp) = %d, want 131112", got)
	}
	if got := unsafe.Offsetof(hall{}.ap); got != 131144 {
		t.Errorf("Offsetof(hall.ap) = %d, want 131144", got)
	}
	if got := unsafe.Offsetof(hall{}.ln); got != 147528 {
		t.Errorf("Offsetof(hall.ln) = %d, want 147528", got)
	}
	if got := unsafe.Offsetof(hall{}.g); got != 147592 {
		t.Errorf("Offsetof(hall.g) = %d, want 147592", got)
	}
	if got := unsafe.Offsetof(hall{}.damp); got != 147624 {
		t.Errorf("Offsetof(hall.damp) = %d, want 147624", got)
	}
	if got := unsafe.Sizeof(harmUI{}); got != 40 {
		t.Errorf("Sizeof(harmUI) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(harmUI{}.pick); got != 0 {
		t.Errorf("Offsetof(harmUI.pick) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(harmUI{}.whole); got != 6 {
		t.Errorf("Offsetof(harmUI.whole) = %d, want 6", got)
	}
	if got := unsafe.Offsetof(harmUI{}.lead); got != 8 {
		t.Errorf("Offsetof(harmUI.lead) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(harmUI{}.timing); got != 16 {
		t.Errorf("Offsetof(harmUI.timing) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(harmUI{}.notes); got != 17 {
		t.Errorf("Offsetof(harmUI.notes) = %d, want 17", got)
	}
	if got := unsafe.Offsetof(harmUI{}.tight); got != 24 {
		t.Errorf("Offsetof(harmUI.tight) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(harmUI{}.been); got != 32 {
		t.Errorf("Offsetof(harmUI.been) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(harmV{}); got != 80 {
		t.Errorf("Sizeof(harmV) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(harmV{}.n); got != 0 {
		t.Errorf("Offsetof(harmV.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(harmV{}.d); got != 16 {
		t.Errorf("Offsetof(harmV.d) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(harmV{}.deg); got != 32 {
		t.Errorf("Offsetof(harmV.deg) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(harmV{}.oct); got != 40 {
		t.Errorf("Offsetof(harmV.oct) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(harmV{}.vol); got != 48 {
		t.Errorf("Offsetof(harmV.vol) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(harmV{}.pan); got != 56 {
		t.Errorf("Offsetof(harmV.pan) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(harmV{}.throat); got != 64 {
		t.Errorf("Offsetof(harmV.throat) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(harmV{}.late); got != 72 {
		t.Errorf("Offsetof(harmV.late) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(heldMix{}); got != 24 {
		t.Errorf("Sizeof(heldMix) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(heldMix{}.key); got != 0 {
		t.Errorf("Offsetof(heldMix.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(heldMix{}.m); got != 16 {
		t.Errorf("Offsetof(heldMix.m) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(history{}); got != 48 {
		t.Errorf("Sizeof(history) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(history{}.vs); got != 0 {
		t.Errorf("Offsetof(history.vs) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(history{}.from); got != 24 {
		t.Errorf("Offsetof(history.from) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(history{}.extra); got != 40 {
		t.Errorf("Offsetof(history.extra) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(hit{}); got != 16 {
		t.Errorf("Sizeof(hit) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(hit{}.at); got != 0 {
		t.Errorf("Offsetof(hit.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(hit{}.v); got != 8 {
		t.Errorf("Offsetof(hit.v) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(holder{}); got != 40 {
		t.Errorf("Sizeof(holder) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(holder{}.f); got != 8 {
		t.Errorf("Offsetof(holder.f) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(holder{}.N); got != 16 {
		t.Errorf("Offsetof(holder.N) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(holder{}.A); got != 24 {
		t.Errorf("Offsetof(holder.A) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(holder{}.k); got != 32 {
		t.Errorf("Offsetof(holder.k) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(homeUI{}); got != 208 {
		t.Errorf("Sizeof(homeUI) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(homeUI{}.on); got != 0 {
		t.Errorf("Offsetof(homeUI.on) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(homeUI{}.list); got != 8 {
		t.Errorf("Offsetof(homeUI.list) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(homeUI{}.by); got != 16 {
		t.Errorf("Offsetof(homeUI.by) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(homeUI{}.find); got != 24 {
		t.Errorf("Offsetof(homeUI.find) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(homeUI{}.album); got != 40 {
		t.Errorf("Offsetof(homeUI.album) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(homeUI{}.fs); got != 56 {
		t.Errorf("Offsetof(homeUI.fs) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(homeUI{}.seen); got != 80 {
		t.Errorf("Offsetof(homeUI.seen) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(homeUI{}.busy); got != 81 {
		t.Errorf("Offsetof(homeUI.busy) = %d, want 81", got)
	}
	if got := unsafe.Offsetof(homeUI{}.again); got != 82 {
		t.Errorf("Offsetof(homeUI.again) = %d, want 82", got)
	}
	if got := unsafe.Offsetof(homeUI{}.scanT); got != 88 {
		t.Errorf("Offsetof(homeUI.scanT) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(homeUI{}.lays); got != 96 {
		t.Errorf("Offsetof(homeUI.lays) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(homeUI{}.sel); got != 104 {
		t.Errorf("Offsetof(homeUI.sel) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(homeUI{}.page); got != 120 {
		t.Errorf("Offsetof(homeUI.page) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(homeUI{}.sy); got != 128 {
		t.Errorf("Offsetof(homeUI.sy) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(homeUI{}.arts); got != 136 {
		t.Errorf("Offsetof(homeUI.arts) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(homeUI{}.drag); got != 144 {
		t.Errorf("Offsetof(homeUI.drag) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(homeUI{}.row); got != 152 {
		t.Errorf("Offsetof(homeUI.row) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(homeUI{}.rowOf); got != 184 {
		t.Errorf("Offsetof(homeUI.rowOf) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(homeUI{}.reveal); got != 200 {
		t.Errorf("Offsetof(homeUI.reveal) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(homeUI{}.loud); got != 201 {
		t.Errorf("Offsetof(homeUI.loud) = %d, want 201", got)
	}
	if got := unsafe.Sizeof(hop{}); got != 24 {
		t.Errorf("Sizeof(hop) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(hop{}.t); got != 0 {
		t.Errorf("Offsetof(hop.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(hop{}.was); got != 8 {
		t.Errorf("Offsetof(hop.was) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(hop{}.k); got != 16 {
		t.Errorf("Offsetof(hop.k) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(hyDelay{}); got != 232 {
		t.Errorf("Sizeof(hyDelay) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.d); got != 0 {
		t.Errorf("Offsetof(hyDelay.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.at); got != 16 {
		t.Errorf("Offsetof(hyDelay.at) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.lp); got != 64 {
		t.Errorf("Offsetof(hyDelay.lp) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.hp); got != 96 {
		t.Errorf("Offsetof(hyDelay.hp) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.lp2); got != 128 {
		t.Errorf("Offsetof(hyDelay.lp2) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.hp2); got != 160 {
		t.Errorf("Offsetof(hyDelay.hp2) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.ph); got != 192 {
		t.Errorf("Offsetof(hyDelay.ph) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.hold); got != 200 {
		t.Errorf("Offsetof(hyDelay.hold) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.cnt); got != 216 {
		t.Errorf("Offsetof(hyDelay.cnt) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(hyDelay{}.noise); got != 224 {
		t.Errorf("Offsetof(hyDelay.noise) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(hyVerb{}); got != 240 {
		t.Errorf("Sizeof(hyVerb) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.c); got != 0 {
		t.Errorf("Offsetof(hyVerb.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.want); got != 8 {
		t.Errorf("Offsetof(hyVerb.want) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.next); got != 96 {
		t.Errorf("Offsetof(hyVerb.next) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.busy); got != 104 {
		t.Errorf("Offsetof(hyVerb.busy) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.have); got != 108 {
		t.Errorf("Offsetof(hyVerb.have) = %d, want 108", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.fade); got != 112 {
		t.Errorf("Offsetof(hyVerb.fade) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.pre); got != 120 {
		t.Errorf("Offsetof(hyVerb.pre) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(hyVerb{}.hi); got != 136 {
		t.Errorf("Offsetof(hyVerb.hi) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(instRT{}); got != 424 {
		t.Errorf("Sizeof(instRT) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(instRT{}.v); got != 0 {
		t.Errorf("Offsetof(instRT.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(instRT{}.extra); got != 24 {
		t.Errorf("Offsetof(instRT.extra) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(instRT{}.next); got != 48 {
		t.Errorf("Offsetof(instRT.next) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(instRT{}.mu); got != 56 {
		t.Errorf("Offsetof(instRT.mu) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(instRT{}.q); got != 64 {
		t.Errorf("Offsetof(instRT.q) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(instRT{}.ring); got != 88 {
		t.Errorf("Offsetof(instRT.ring) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(instRT{}.down); got != 96 {
		t.Errorf("Offsetof(instRT.down) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(instRT{}.amb); got != 112 {
		t.Errorf("Offsetof(instRT.amb) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(instRT{}.ambOf); got != 120 {
		t.Errorf("Offsetof(instRT.ambOf) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(instRT{}.still); got != 128 {
		t.Errorf("Offsetof(instRT.still) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(instRT{}.arp); got != 136 {
		t.Errorf("Offsetof(instRT.arp) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(instRT{}.late); got != 176 {
		t.Errorf("Offsetof(instRT.late) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(instRT{}.clock); got != 200 {
		t.Errorf("Offsetof(instRT.clock) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(instRT{}.padAt); got != 208 {
		t.Errorf("Offsetof(instRT.padAt) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(instRT{}.padN); got != 216 {
		t.Errorf("Offsetof(instRT.padN) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(instRT{}.pn); got != 224 {
		t.Errorf("Offsetof(instRT.pn) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(instRT{}.rest); got != 248 {
		t.Errorf("Offsetof(instRT.rest) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(instRT{}.ilat); got != 256 {
		t.Errorf("Offsetof(instRT.ilat) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(instRT{}.jam); got != 264 {
		t.Errorf("Offsetof(instRT.jam) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(instRT{}.jamAt); got != 272 {
		t.Errorf("Offsetof(instRT.jamAt) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(instRT{}.hold); got != 280 {
		t.Errorf("Offsetof(instRT.hold) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(instRT{}.held); got != 288 {
		t.Errorf("Offsetof(instRT.held) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(instRT{}.age); got != 296 {
		t.Errorf("Offsetof(instRT.age) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(instRT{}.revs); got != 304 {
		t.Errorf("Offsetof(instRT.revs) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(instRT{}.bend); got != 312 {
		t.Errorf("Offsetof(instRT.bend) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(instRT{}.bendT); got != 320 {
		t.Errorf("Offsetof(instRT.bendT) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(instRT{}.two); got != 328 {
		t.Errorf("Offsetof(instRT.two) = %d, want 328", got)
	}
	if got := unsafe.Sizeof(irKey{}); got != 40 {
		t.Errorf("Sizeof(irKey) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(irKey{}.room); got != 0 {
		t.Errorf("Offsetof(irKey.room) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(irKey{}.src); got != 8 {
		t.Errorf("Offsetof(irKey.src) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(irKey{}.size); got != 16 {
		t.Errorf("Offsetof(irKey.size) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(irKey{}.decay); got != 24 {
		t.Errorf("Offsetof(irKey.decay) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(irKey{}.dark); got != 32 {
		t.Errorf("Offsetof(irKey.dark) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(irect{}); got != 32 {
		t.Errorf("Sizeof(irect) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(irect{}.x0); got != 0 {
		t.Errorf("Offsetof(irect.x0) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(irect{}.y0); got != 8 {
		t.Errorf("Offsetof(irect.y0) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(irect{}.x1); got != 16 {
		t.Errorf("Offsetof(irect.x1) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(irect{}.y1); got != 24 {
		t.Errorf("Offsetof(irect.y1) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(jamBody{}); got != 40 {
		t.Errorf("Sizeof(jamBody) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(jamBody{}.Proj); got != 0 {
		t.Errorf("Offsetof(jamBody.Proj) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamBody{}.Files); got != 16 {
		t.Errorf("Offsetof(jamBody.Files) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(jamBox{}); got != 160 {
		t.Errorf("Sizeof(jamBox) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(jamBox{}.st); got != 0 {
		t.Errorf("Offsetof(jamBox.st) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamBox{}.id); got != 8 {
		t.Errorf("Offsetof(jamBox.id) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(jamBox{}.asked); got != 24 {
		t.Errorf("Offsetof(jamBox.asked) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(jamBox{}.busy); got != 32 {
		t.Errorf("Offsetof(jamBox.busy) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(jamBox{}.base); got != 40 {
		t.Errorf("Offsetof(jamBox.base) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(jamBox{}.baseAt); got != 64 {
		t.Errorf("Offsetof(jamBox.baseAt) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(jamBox{}.name); got != 80 {
		t.Errorf("Offsetof(jamBox.name) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(jamBox{}.note); got != 96 {
		t.Errorf("Offsetof(jamBox.note) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(jamBox{}.link); got != 112 {
		t.Errorf("Offsetof(jamBox.link) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(jamBox{}.told); got != 128 {
		t.Errorf("Offsetof(jamBox.told) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(jamBox{}.err); got != 136 {
		t.Errorf("Offsetof(jamBox.err) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(jamBox{}.sending); got != 152 {
		t.Errorf("Offsetof(jamBox.sending) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(jamBox{}.unsent); got != 153 {
		t.Errorf("Offsetof(jamBox.unsent) = %d, want 153", got)
	}
	if got := unsafe.Sizeof(jamDoc{}); got != 40 {
		t.Errorf("Sizeof(jamDoc) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(jamDoc{}.P); got != 0 {
		t.Errorf("Offsetof(jamDoc.P) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamDoc{}.Plug); got != 24 {
		t.Errorf("Offsetof(jamDoc.Plug) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(jamDoc{}.By); got != 32 {
		t.Errorf("Offsetof(jamDoc.By) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(jamRef{}); got != 48 {
		t.Errorf("Sizeof(jamRef) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(jamRef{}.ID); got != 0 {
		t.Errorf("Offsetof(jamRef.ID) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamRef{}.Rev); got != 16 {
		t.Errorf("Offsetof(jamRef.Rev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(jamRef{}.Told); got != 24 {
		t.Errorf("Offsetof(jamRef.Told) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(jamRev{}); got != 48 {
		t.Errorf("Sizeof(jamRev) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(jamRev{}.Rev); got != 0 {
		t.Errorf("Offsetof(jamRev.Rev) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamRev{}.Who); got != 8 {
		t.Errorf("Offsetof(jamRev.Who) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(jamRev{}.Note); got != 24 {
		t.Errorf("Offsetof(jamRev.Note) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(jamRev{}.At); got != 40 {
		t.Errorf("Offsetof(jamRev.At) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(jamState{}); got != 88 {
		t.Errorf("Sizeof(jamState) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(jamState{}.Name); got != 0 {
		t.Errorf("Offsetof(jamState.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jamState{}.Rev); got != 16 {
		t.Errorf("Offsetof(jamState.Rev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(jamState{}.Here); got != 24 {
		t.Errorf("Offsetof(jamState.Here) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(jamState{}.Revs); got != 48 {
		t.Errorf("Offsetof(jamState.Revs) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(jamState{}.Size); got != 72 {
		t.Errorf("Offsetof(jamState.Size) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(jamState{}.Now); got != 80 {
		t.Errorf("Offsetof(jamState.Now) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(job{}); got != 40 {
		t.Errorf("Sizeof(job) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(job{}.id); got != 0 {
		t.Errorf("Offsetof(job.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(job{}.url); got != 16 {
		t.Errorf("Offsetof(job.url) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(job{}.midi); got != 32 {
		t.Errorf("Offsetof(job.midi) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(jobLine{}); got != 40 {
		t.Errorf("Sizeof(jobLine) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(jobLine{}.mu); got != 0 {
		t.Errorf("Offsetof(jobLine.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(jobLine{}.q); got != 8 {
		t.Errorf("Offsetof(jobLine.q) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(jobLine{}.busy); got != 32 {
		t.Errorf("Offsetof(jobLine.busy) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(kernel{}); got != 1120 {
		t.Errorf("Sizeof(kernel) = %d, want 1120", got)
	}
	if got := unsafe.Offsetof(kernel{}.head); got != 0 {
		t.Errorf("Offsetof(kernel.head) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(kernel{}.a); got != 1024 {
		t.Errorf("Offsetof(kernel.a) = %d, want 1024", got)
	}
	if got := unsafe.Offsetof(kernel{}.b); got != 1072 {
		t.Errorf("Offsetof(kernel.b) = %d, want 1072", got)
	}
	if got := unsafe.Sizeof(key{}); got != 16 {
		t.Errorf("Sizeof(key) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(key{}.ch); got != 0 {
		t.Errorf("Offsetof(key.ch) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(key{}.k); got != 8 {
		t.Errorf("Offsetof(key.k) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(keyZone{}); got != 56 {
		t.Errorf("Sizeof(keyZone) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(keyZone{}.x); got != 0 {
		t.Errorf("Offsetof(keyZone.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(keyZone{}.y); got != 8 {
		t.Errorf("Offsetof(keyZone.y) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(keyZone{}.w); got != 16 {
		t.Errorf("Offsetof(keyZone.w) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(keyZone{}.h); got != 24 {
		t.Errorf("Offsetof(keyZone.h) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(keyZone{}.at); got != 32 {
		t.Errorf("Offsetof(keyZone.at) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(keyZone{}.slide); got != 40 {
		t.Errorf("Offsetof(keyZone.slide) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(keyZone{}.hit); got != 48 {
		t.Errorf("Offsetof(keyZone.hit) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(killX{}); got != 416 {
		t.Errorf("Sizeof(killX) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(killX{}.b); got != 0 {
		t.Errorf("Offsetof(killX.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(kindFX{}); got != 48 {
		t.Errorf("Sizeof(kindFX) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(kindFX{}.old); got != 0 {
		t.Errorf("Offsetof(kindFX.old) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(kindFX{}.nu); got != 16 {
		t.Errorf("Offsetof(kindFX.nu) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(kindFX{}.k); got != 32 {
		t.Errorf("Offsetof(kindFX.k) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(kindFX{}.mk); got != 40 {
		t.Errorf("Offsetof(kindFX.mk) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(kindGR{}); got != 64 {
		t.Errorf("Sizeof(kindGR) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(kindGR{}.last); got != 48 {
		t.Errorf("Offsetof(kindGR.last) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(kitItem{}); got != 48 {
		t.Errorf("Sizeof(kitItem) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(kitItem{}.name); got != 0 {
		t.Errorf("Offsetof(kitItem.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(kitItem{}.file); got != 16 {
		t.Errorf("Offsetof(kitItem.file) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(kitItem{}.kind); got != 32 {
		t.Errorf("Offsetof(kitItem.kind) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(kneader{}); got != 48 {
		t.Errorf("Sizeof(kneader) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(kneader{}.mu); got != 0 {
		t.Errorf("Offsetof(kneader.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(kneader{}.b); got != 8 {
		t.Errorf("Offsetof(kneader.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(kneader{}.keys); got != 16 {
		t.Errorf("Offsetof(kneader.keys) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(kneader{}.run); got != 40 {
		t.Errorf("Offsetof(kneader.run) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(knobMove{}); got != 24 {
		t.Errorf("Sizeof(knobMove) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(knobMove{}.p); got != 0 {
		t.Errorf("Offsetof(knobMove.p) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(knobMove{}.a); got != 8 {
		t.Errorf("Offsetof(knobMove.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(knobMove{}.b); got != 16 {
		t.Errorf("Offsetof(knobMove.b) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(lane{}); got != 48 {
		t.Errorf("Sizeof(lane) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(lane{}.t); got != 0 {
		t.Errorf("Offsetof(lane.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lane{}.busy); got != 8 {
		t.Errorf("Offsetof(lane.busy) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(lane{}.rows); got != 32 {
		t.Errorf("Offsetof(lane.rows) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(lane{}.names); got != 40 {
		t.Errorf("Offsetof(lane.names) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(latFn{}); got != 16 {
		t.Errorf("Sizeof(latFn) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(latFn{}.f); got != 0 {
		t.Errorf("Offsetof(latFn.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(latFn{}.n); got != 8 {
		t.Errorf("Offsetof(latFn.n) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(lateFX{}); got != 24 {
		t.Errorf("Sizeof(lateFX) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(lateFX{}.n); got != 16 {
		t.Errorf("Offsetof(lateFX.n) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(lateGain{}); got != 72 {
		t.Errorf("Sizeof(lateGain) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(lateGain{}.l); got != 0 {
		t.Errorf("Offsetof(lateGain.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lateGain{}.r); got != 24 {
		t.Errorf("Offsetof(lateGain.r) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(lateGain{}.up); got != 48 {
		t.Errorf("Offsetof(lateGain.up) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(lateKey{}); got != 32 {
		t.Errorf("Sizeof(lateKey) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(lateKey{}.key); got != 0 {
		t.Errorf("Offsetof(lateKey.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lateKey{}.vel); got != 8 {
		t.Errorf("Offsetof(lateKey.vel) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(lateKey{}.until); got != 16 {
		t.Errorf("Offsetof(lateKey.until) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(lateKey{}.at); got != 24 {
		t.Errorf("Offsetof(lateKey.at) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(lateProbe{}); got != 80 {
		t.Errorf("Sizeof(lateProbe) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.mu); got != 0 {
		t.Errorf("Offsetof(lateProbe.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.pos); got != 8 {
		t.Errorf("Offsetof(lateProbe.pos) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.in); got != 16 {
		t.Errorf("Offsetof(lateProbe.in) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.maps); got != 40 {
		t.Errorf("Offsetof(lateProbe.maps) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.wait); got != 64 {
		t.Errorf("Offsetof(lateProbe.wait) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.step); got != 72 {
		t.Errorf("Offsetof(lateProbe.step) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(lateProbe{}.done); got != 76 {
		t.Errorf("Offsetof(lateProbe.done) = %d, want 76", got)
	}
	if got := unsafe.Sizeof(lateTest{}); got != 56 {
		t.Errorf("Sizeof(lateTest) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(lateTest{}.q); got != 0 {
		t.Errorf("Offsetof(lateTest.q) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lateTest{}.since); got != 8 {
		t.Errorf("Offsetof(lateTest.since) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(lateTest{}.said); got != 32 {
		t.Errorf("Offsetof(lateTest.said) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(lateTest{}.bad); got != 48 {
		t.Errorf("Offsetof(lateTest.bad) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(latest{}); got != 80 {
		t.Errorf("Sizeof(latest) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(latest{}.N); got != 0 {
		t.Errorf("Offsetof(latest.N) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(latest{}.New); got != 8 {
		t.Errorf("Offsetof(latest.New) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(latest{}.Win); got != 32 {
		t.Errorf("Offsetof(latest.Win) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(latest{}.Mac); got != 48 {
		t.Errorf("Offsetof(latest.Mac) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(latest{}.Lin); got != 64 {
		t.Errorf("Offsetof(latest.Lin) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(layer{}); got != 80 {
		t.Errorf("Sizeof(layer) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(layer{}.id); got != 0 {
		t.Errorf("Offsetof(layer.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(layer{}.fn); got != 16 {
		t.Errorf("Offsetof(layer.fn) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(layer{}.menu); got != 24 {
		t.Errorf("Offsetof(layer.menu) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(layer{}.close); got != 32 {
		t.Errorf("Offsetof(layer.close) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(layer{}.pop); got != 40 {
		t.Errorf("Offsetof(layer.pop) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(layer{}.stay); got != 48 {
		t.Errorf("Offsetof(layer.stay) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(layer{}.w); got != 56 {
		t.Errorf("Offsetof(layer.w) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(layer{}.h); got != 64 {
		t.Errorf("Offsetof(layer.h) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(layer{}.seen); got != 72 {
		t.Errorf("Offsetof(layer.seen) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(libInfo{}); got != 120 {
		t.Errorf("Sizeof(libInfo) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Name); got != 0 {
		t.Errorf("Offsetof(libInfo.Name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(libInfo{}.BPM); got != 16 {
		t.Errorf("Offsetof(libInfo.BPM) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Key); got != 24 {
		t.Errorf("Offsetof(libInfo.Key) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Scale); got != 32 {
		t.Errorf("Offsetof(libInfo.Scale) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Thumb); got != 40 {
		t.Errorf("Offsetof(libInfo.Thumb) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Dur); got != 64 {
		t.Errorf("Offsetof(libInfo.Dur) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Tracks); got != 72 {
		t.Errorf("Offsetof(libInfo.Tracks) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(libInfo{}.Jam); got != 96 {
		t.Errorf("Offsetof(libInfo.Jam) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(libInfo{}.bad); got != 104 {
		t.Errorf("Offsetof(libInfo.bad) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(libInfo{}.cover); got != 105 {
		t.Errorf("Offsetof(libInfo.cover) = %d, want 105", got)
	}
	if got := unsafe.Offsetof(libInfo{}.vers); got != 112 {
		t.Errorf("Offsetof(libInfo.vers) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(libItem{}); got != 72 {
		t.Errorf("Sizeof(libItem) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(libItem{}.path); got != 0 {
		t.Errorf("Offsetof(libItem.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(libItem{}.name); got != 16 {
		t.Errorf("Offsetof(libItem.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(libItem{}.t); got != 32 {
		t.Errorf("Offsetof(libItem.t) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(libItem{}.mb); got != 56 {
		t.Errorf("Offsetof(libItem.mb) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(libItem{}.info); got != 64 {
		t.Errorf("Offsetof(libItem.info) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(lift{}); got != 40 {
		t.Errorf("Sizeof(lift) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(lift{}.r); got != 0 {
		t.Errorf("Offsetof(lift.r) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lift{}.start); got != 32 {
		t.Errorf("Offsetof(lift.start) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(limiter{}); got != 56 {
		t.Errorf("Sizeof(limiter) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(limiter{}.d); got != 0 {
		t.Errorf("Offsetof(limiter.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(limiter{}.pk); got != 16 {
		t.Errorf("Offsetof(limiter.pk) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(limiter{}.env); got != 24 {
		t.Errorf("Offsetof(limiter.env) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(limiter{}.gr); got != 32 {
		t.Errorf("Offsetof(limiter.gr) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(limiter{}.hold); got != 40 {
		t.Errorf("Offsetof(limiter.hold) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(limiter{}.min); got != 48 {
		t.Errorf("Offsetof(limiter.min) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(liveEv{}); got != 40 {
		t.Errorf("Sizeof(liveEv) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(liveEv{}.key); got != 0 {
		t.Errorf("Offsetof(liveEv.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(liveEv{}.vel); got != 8 {
		t.Errorf("Offsetof(liveEv.vel) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(liveEv{}.on); got != 16 {
		t.Errorf("Offsetof(liveEv.on) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(liveEv{}.chn); got != 24 {
		t.Errorf("Offsetof(liveEv.chn) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(liveEv{}.wait); got != 32 {
		t.Errorf("Offsetof(liveEv.wait) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(liveTake{}); got != 48 {
		t.Errorf("Sizeof(liveTake) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(liveTake{}.pk); got != 0 {
		t.Errorf("Offsetof(liveTake.pk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(liveTake{}.done); got != 24 {
		t.Errorf("Offsetof(liveTake.done) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(liveTake{}.base); got != 32 {
		t.Errorf("Offsetof(liveTake.base) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(liveTake{}.wide); got != 40 {
		t.Errorf("Offsetof(liveTake.wide) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(look{}); got != 72 {
		t.Errorf("Sizeof(look) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(look{}.id); got != 0 {
		t.Errorf("Offsetof(look.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(look{}.def); got != 16 {
		t.Errorf("Offsetof(look.def) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(look{}.name); got != 32 {
		t.Errorf("Offsetof(look.name) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(look{}.desc); got != 48 {
		t.Errorf("Offsetof(look.desc) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(look{}.set); got != 64 {
		t.Errorf("Offsetof(look.set) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(loopDef{}); got != 128 {
		t.Errorf("Sizeof(loopDef) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(loopDef{}.name); got != 0 {
		t.Errorf("Offsetof(loopDef.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(loopDef{}.cat); got != 16 {
		t.Errorf("Offsetof(loopDef.cat) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(loopDef{}.snd); got != 32 {
		t.Errorf("Offsetof(loopDef.snd) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(loopDef{}.bars); got != 48 {
		t.Errorf("Offsetof(loopDef.bars) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(loopDef{}.beat); got != 56 {
		t.Errorf("Offsetof(loopDef.beat) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(loopDef{}.n); got != 64 {
		t.Errorf("Offsetof(loopDef.n) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(loopDef{}.oct); got != 80 {
		t.Errorf("Offsetof(loopDef.oct) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(loopDef{}.chain); got != 88 {
		t.Errorf("Offsetof(loopDef.chain) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(loopDef{}.vol); got != 104 {
		t.Errorf("Offsetof(loopDef.vol) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(loopDef{}.aka); got != 112 {
		t.Errorf("Offsetof(loopDef.aka) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(loopUI{}); got != 88 {
		t.Errorf("Sizeof(loopUI) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(loopUI{}.cat); got != 0 {
		t.Errorf("Offsetof(loopUI.cat) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(loopUI{}.find); got != 16 {
		t.Errorf("Offsetof(loopUI.find) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(loopUI{}.sy); got != 32 {
		t.Errorf("Offsetof(loopUI.sy) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(loopUI{}.playing); got != 40 {
		t.Errorf("Offsetof(loopUI.playing) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(loopUI{}.until); got != 56 {
		t.Errorf("Offsetof(loopUI.until) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(loopUI{}.drag); got != 64 {
		t.Errorf("Offsetof(loopUI.drag) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(loopUI{}.dx); got != 72 {
		t.Errorf("Offsetof(loopUI.dx) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(loopUI{}.dy); got != 80 {
		t.Errorf("Offsetof(loopUI.dy) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(loopcomp{}); got != 136 {
		t.Errorf("Sizeof(loopcomp) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(lp1{}); got != 16 {
		t.Errorf("Sizeof(lp1) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(lp1{}.y); got != 0 {
		t.Errorf("Offsetof(lp1.y) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lp1{}.a); got != 8 {
		t.Errorf("Offsetof(lp1.a) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(lr4{}); got != 416 {
		t.Errorf("Sizeof(lr4) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(lr4{}.l1); got != 0 {
		t.Errorf("Offsetof(lr4.l1) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lr4{}.l2); got != 104 {
		t.Errorf("Offsetof(lr4.l2) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(lr4{}.h1); got != 208 {
		t.Errorf("Offsetof(lr4.h1) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(lr4{}.h2); got != 312 {
		t.Errorf("Offsetof(lr4.h2) = %d, want 312", got)
	}
	if got := unsafe.Sizeof(lufs{}); got != 296 {
		t.Errorf("Sizeof(lufs) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(lufs{}.a); got != 0 {
		t.Errorf("Offsetof(lufs.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(lufs{}.b); got != 104 {
		t.Errorf("Offsetof(lufs.b) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(lufs{}.acc); got != 208 {
		t.Errorf("Offsetof(lufs.acc) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(lufs{}.n); got != 216 {
		t.Errorf("Offsetof(lufs.n) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(lufs{}.blk); got != 224 {
		t.Errorf("Offsetof(lufs.blk) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(lufs{}.cnt); got != 248 {
		t.Errorf("Offsetof(lufs.cnt) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(lufs{}.intg); got != 256 {
		t.Errorf("Offsetof(lufs.intg) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(lufs{}.gated); got != 264 {
		t.Errorf("Offsetof(lufs.gated) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(lufs{}.peak); got != 288 {
		t.Errorf("Offsetof(lufs.peak) = %d, want 288", got)
	}
	if got := unsafe.Sizeof(mDim{}); got != 24 {
		t.Errorf("Sizeof(mDim) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(mDim{}.slot); got != 0 {
		t.Errorf("Offsetof(mDim.slot) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mDim{}.p); got != 8 {
		t.Errorf("Offsetof(mDim.p) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(mDim{}.step); got != 16 {
		t.Errorf("Offsetof(mDim.step) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(manyAmps{}); got != 8 {
		t.Errorf("Sizeof(manyAmps) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(manyAmps{}.d); got != 0 {
		t.Errorf("Offsetof(manyAmps.d) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(manyCabs{}); got != 20520 {
		t.Errorf("Sizeof(manyCabs) = %d, want 20520", got)
	}
	if got := unsafe.Offsetof(manyCabs{}.c); got != 0 {
		t.Errorf("Offsetof(manyCabs.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(manyCabs{}.table); got != 20504 {
		t.Errorf("Offsetof(manyCabs.table) = %d, want 20504", got)
	}
	if got := unsafe.Offsetof(manyCabs{}.step); got != 20512 {
		t.Errorf("Offsetof(manyCabs.step) = %d, want 20512", got)
	}
	if got := unsafe.Sizeof(mastering{}); got != 1464 {
		t.Errorf("Sizeof(mastering) = %d, want 1464", got)
	}
	if got := unsafe.Offsetof(mastering{}.eq); got != 0 {
		t.Errorf("Offsetof(mastering.eq) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mastering{}.mt); got != 312 {
		t.Errorf("Offsetof(mastering.mt) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(mastering{}.mb); got != 1352 {
		t.Errorf("Offsetof(mastering.mb) = %d, want 1352", got)
	}
	if got := unsafe.Offsetof(mastering{}.sat); got != 1360 {
		t.Errorf("Offsetof(mastering.sat) = %d, want 1360", got)
	}
	if got := unsafe.Offsetof(mastering{}.w); got != 1368 {
		t.Errorf("Offsetof(mastering.w) = %d, want 1368", got)
	}
	if got := unsafe.Offsetof(mastering{}.lim); got != 1384 {
		t.Errorf("Offsetof(mastering.lim) = %d, want 1384", got)
	}
	if got := unsafe.Offsetof(mastering{}.pre); got != 1392 {
		t.Errorf("Offsetof(mastering.pre) = %d, want 1392", got)
	}
	if got := unsafe.Offsetof(mastering{}.sl); got != 1400 {
		t.Errorf("Offsetof(mastering.sl) = %d, want 1400", got)
	}
	if got := unsafe.Offsetof(mastering{}.g); got != 1408 {
		t.Errorf("Offsetof(mastering.g) = %d, want 1408", got)
	}
	if got := unsafe.Offsetof(mastering{}.up); got != 1416 {
		t.Errorf("Offsetof(mastering.up) = %d, want 1416", got)
	}
	if got := unsafe.Offsetof(mastering{}.tone); got != 1424 {
		t.Errorf("Offsetof(mastering.tone) = %d, want 1424", got)
	}
	if got := unsafe.Offsetof(mastering{}.toned); got != 1448 {
		t.Errorf("Offsetof(mastering.toned) = %d, want 1448", got)
	}
	if got := unsafe.Offsetof(mastering{}.n); got != 1456 {
		t.Errorf("Offsetof(mastering.n) = %d, want 1456", got)
	}
	if got := unsafe.Sizeof(matchResult{}); got != 120 {
		t.Errorf("Sizeof(matchResult) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(matchResult{}.Room); got != 0 {
		t.Errorf("Offsetof(matchResult.Room) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(matchResult{}.Chain); got != 48 {
		t.Errorf("Offsetof(matchResult.Chain) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(matchResult{}.Before); got != 72 {
		t.Errorf("Offsetof(matchResult.Before) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(matchResult{}.After); got != 80 {
		t.Errorf("Offsetof(matchResult.After) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(matchResult{}.Notes); got != 88 {
		t.Errorf("Offsetof(matchResult.Notes) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(matchResult{}.Lag); got != 112 {
		t.Errorf("Offsetof(matchResult.Lag) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(mband{}); got != 1296 {
		t.Errorf("Sizeof(mband) = %d, want 1296", got)
	}
	if got := unsafe.Offsetof(mband{}.a); got != 0 {
		t.Errorf("Offsetof(mband.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mband{}.b); got != 416 {
		t.Errorf("Offsetof(mband.b) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(mband{}.ap); got != 832 {
		t.Errorf("Offsetof(mband.ap) = %d, want 832", got)
	}
	if got := unsafe.Offsetof(mband{}.env); got != 1248 {
		t.Errorf("Offsetof(mband.env) = %d, want 1248", got)
	}
	if got := unsafe.Offsetof(mband{}.gr); got != 1272 {
		t.Errorf("Offsetof(mband.gr) = %d, want 1272", got)
	}
	if got := unsafe.Sizeof(mender{}); got != 416 {
		t.Errorf("Sizeof(mender) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(mender{}.s); got != 0 {
		t.Errorf("Offsetof(mender.s) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mender{}.pw); got != 8 {
		t.Errorf("Offsetof(mender.pw) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(mender{}.g); got != 32 {
		t.Errorf("Offsetof(mender.g) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(mender{}.xi); got != 56 {
		t.Errorf("Offsetof(mender.xi) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(mender{}.nf); got != 80 {
		t.Errorf("Offsetof(mender.nf) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(mender{}.top); got != 104 {
		t.Errorf("Offsetof(mender.top) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(mender{}.sl); got != 128 {
		t.Errorf("Offsetof(mender.sl) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(mender{}.min); got != 152 {
		t.Errorf("Offsetof(mender.min) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(mender{}.k); got != 392 {
		t.Errorf("Offsetof(mender.k) = %d, want 392", got)
	}
	if got := unsafe.Offsetof(mender{}.mi); got != 400 {
		t.Errorf("Offsetof(mender.mi) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(mender{}.run4); got != 408 {
		t.Errorf("Offsetof(mender.run4) = %d, want 408", got)
	}
	if got := unsafe.Sizeof(midiSong{}); got != 40 {
		t.Errorf("Sizeof(midiSong) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(midiSong{}.bpm); got != 0 {
		t.Errorf("Offsetof(midiSong.bpm) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(midiSong{}.sig); got != 8 {
		t.Errorf("Offsetof(midiSong.sig) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(midiSong{}.tr); got != 16 {
		t.Errorf("Offsetof(midiSong.tr) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(midiTrack{}); got != 56 {
		t.Errorf("Sizeof(midiTrack) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(midiTrack{}.name); got != 0 {
		t.Errorf("Offsetof(midiTrack.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(midiTrack{}.ch); got != 16 {
		t.Errorf("Offsetof(midiTrack.ch) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(midiTrack{}.prog); got != 24 {
		t.Errorf("Offsetof(midiTrack.prog) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(midiTrack{}.notes); got != 32 {
		t.Errorf("Offsetof(midiTrack.notes) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(mixT{}); got != 72 {
		t.Errorf("Sizeof(mixT) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(mixT{}.pcm); got != 0 {
		t.Errorf("Offsetof(mixT.pcm) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mixT{}.n); got != 24 {
		t.Errorf("Offsetof(mixT.n) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(mixT{}.end); got != 32 {
		t.Errorf("Offsetof(mixT.end) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(mixT{}.done); got != 40 {
		t.Errorf("Offsetof(mixT.done) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(mixT{}.halt); got != 44 {
		t.Errorf("Offsetof(mixT.halt) = %d, want 44", got)
	}
	if got := unsafe.Offsetof(mixT{}.peak); got != 48 {
		t.Errorf("Offsetof(mixT.peak) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(modDly{}); got != 40 {
		t.Errorf("Sizeof(modDly) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(modDly{}.d); got != 0 {
		t.Errorf("Offsetof(modDly.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(modDly{}.ph); got != 16 {
		t.Errorf("Offsetof(modDly.ph) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(modDly{}.fb); got != 24 {
		t.Errorf("Offsetof(modDly.fb) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(morph{}); got != 8528 {
		t.Errorf("Sizeof(morph) = %d, want 8528", got)
	}
	if got := unsafe.Offsetof(morph{}.g); got != 0 {
		t.Errorf("Offsetof(morph.g) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(morph{}.yin); got != 8 {
		t.Errorf("Offsetof(morph.yin) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(morph{}.v); got != 8488 {
		t.Errorf("Offsetof(morph.v) = %d, want 8488", got)
	}
	if got := unsafe.Offsetof(morph{}.dl); got != 8496 {
		t.Errorf("Offsetof(morph.dl) = %d, want 8496", got)
	}
	if got := unsafe.Offsetof(morph{}.dm); got != 8512 {
		t.Errorf("Offsetof(morph.dm) = %d, want 8512", got)
	}
	if got := unsafe.Sizeof(mpTrack{}); got != 120 {
		t.Errorf("Sizeof(mpTrack) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.scale); got != 0 {
		t.Errorf("Offsetof(mpTrack.scale) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.step); got != 8 {
		t.Errorf("Offsetof(mpTrack.step) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.bits); got != 16 {
		t.Errorf("Offsetof(mpTrack.bits) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.keys); got != 40 {
		t.Errorf("Offsetof(mpTrack.keys) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.entry); got != 64 {
		t.Errorf("Offsetof(mpTrack.entry) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.w); got != 88 {
		t.Errorf("Offsetof(mpTrack.w) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.h); got != 96 {
		t.Errorf("Offsetof(mpTrack.h) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.skip); got != 104 {
		t.Errorf("Offsetof(mpTrack.skip) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(mpTrack{}.raw); got != 112 {
		t.Errorf("Offsetof(mpTrack.raw) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(newKind{}); got != 48 {
		t.Errorf("Sizeof(newKind) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(newKind{}.n); got != 0 {
		t.Errorf("Offsetof(newKind.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(newKind{}.d); got != 16 {
		t.Errorf("Offsetof(newKind.d) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(newKind{}.ic); got != 32 {
		t.Errorf("Offsetof(newKind.ic) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(notch{}); got != 448 {
		t.Errorf("Sizeof(notch) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(notch{}.q); got != 0 {
		t.Errorf("Offsetof(notch.q) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(notch{}.f); got != 416 {
		t.Errorf("Offsetof(notch.f) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(notch{}.g); got != 424 {
		t.Errorf("Offsetof(notch.g) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(notch{}.seen); got != 432 {
		t.Errorf("Offsetof(notch.seen) = %d, want 432", got)
	}
	if got := unsafe.Offsetof(notch{}.k); got != 440 {
		t.Errorf("Offsetof(notch.k) = %d, want 440", got)
	}
	if got := unsafe.Sizeof(note{}); got != 16 {
		t.Errorf("Sizeof(note) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(note{}.hz); got != 0 {
		t.Errorf("Offsetof(note.hz) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(note{}.m); got != 8 {
		t.Errorf("Offsetof(note.m) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(noteAct{}); got != 40 {
		t.Errorf("Sizeof(noteAct) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(noteAct{}.n); got != 0 {
		t.Errorf("Offsetof(noteAct.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(noteAct{}.tip); got != 16 {
		t.Errorf("Offsetof(noteAct.tip) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(noteAct{}.f); got != 32 {
		t.Errorf("Offsetof(noteAct.f) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(numHit{}); got != 32 {
		t.Errorf("Sizeof(numHit) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(numHit{}.id); got != 0 {
		t.Errorf("Offsetof(numHit.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(numHit{}.x); got != 16 {
		t.Errorf("Offsetof(numHit.x) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(numHit{}.y); got != 24 {
		t.Errorf("Offsetof(numHit.y) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(octX{}); got != 648 {
		t.Errorf("Sizeof(octX) = %d, want 648", got)
	}
	if got := unsafe.Offsetof(octX{}.hp); got != 0 {
		t.Errorf("Offsetof(octX.hp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(octX{}.trk); got != 104 {
		t.Errorf("Offsetof(octX.trk) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(octX{}.lp); got != 208 {
		t.Errorf("Offsetof(octX.lp) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(octX{}.tn); got != 416 {
		t.Errorf("Offsetof(octX.tn) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(octX{}.up); got != 624 {
		t.Errorf("Offsetof(octX.up) = %d, want 624", got)
	}
	if got := unsafe.Offsetof(octX{}.n); got != 632 {
		t.Errorf("Offsetof(octX.n) = %d, want 632", got)
	}
	if got := unsafe.Offsetof(octX{}.s); got != 640 {
		t.Errorf("Offsetof(octX.s) = %d, want 640", got)
	}
	if got := unsafe.Sizeof(old{}); got != 48 {
		t.Errorf("Sizeof(old) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(old{}.f); got != 0 {
		t.Errorf("Offsetof(old.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(old{}.t); got != 16 {
		t.Errorf("Offsetof(old.t) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(old{}.n); got != 40 {
		t.Errorf("Offsetof(old.n) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(on{}); got != 16 {
		t.Errorf("Sizeof(on) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(on{}.t); got != 0 {
		t.Errorf("Offsetof(on.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(on{}.v); got != 8 {
		t.Errorf("Offsetof(on.v) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(one{}); got != 16 {
		t.Errorf("Sizeof(one) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(one{}.c); got != 0 {
		t.Errorf("Offsetof(one.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(one{}.l); got != 8 {
		t.Errorf("Offsetof(one.l) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(oneAmp{}); got != 20512 {
		t.Errorf("Sizeof(oneAmp) = %d, want 20512", got)
	}
	if got := unsafe.Offsetof(oneAmp{}.d); got != 0 {
		t.Errorf("Offsetof(oneAmp.d) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(oneAmp{}.c); got != 8 {
		t.Errorf("Offsetof(oneAmp.c) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(opto{}); got != 144 {
		t.Errorf("Sizeof(opto) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(opto{}.slow); got != 136 {
		t.Errorf("Offsetof(opto.slow) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(optoX{}); got != 2104 {
		t.Errorf("Sizeof(optoX) = %d, want 2104", got)
	}
	if got := unsafe.Offsetof(optoX{}.fbk); got != 0 {
		t.Errorf("Offsetof(optoX.fbk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(optoX{}.hp); got != 8 {
		t.Errorf("Offsetof(optoX.hp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(optoX{}.pk); got != 24 {
		t.Errorf("Offsetof(optoX.pk) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(optoX{}.env); got != 32 {
		t.Errorf("Offsetof(optoX.env) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(optoX{}.gr); got != 40 {
		t.Errorf("Offsetof(optoX.gr) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(optoX{}.tab); got != 48 {
		t.Errorf("Offsetof(optoX.tab) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(optoX{}.key); got != 2096 {
		t.Errorf("Offsetof(optoX.key) = %d, want 2096", got)
	}
	if got := unsafe.Sizeof(os2{}); got != 1536 {
		t.Errorf("Sizeof(os2) = %d, want 1536", got)
	}
	if got := unsafe.Offsetof(os2{}.x); got != 0 {
		t.Errorf("Offsetof(os2.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(os2{}.d); got != 128 {
		t.Errorf("Offsetof(os2.d) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(os2{}.at); got != 1392 {
		t.Errorf("Offsetof(os2.at) = %d, want 1392", got)
	}
	if got := unsafe.Offsetof(os2{}.dry); got != 1408 {
		t.Errorf("Offsetof(os2.dry) = %d, want 1408", got)
	}
	if got := unsafe.Offsetof(os2{}.p); got != 1520 {
		t.Errorf("Offsetof(os2.p) = %d, want 1520", got)
	}
	if got := unsafe.Sizeof(osc{}); got != 40 {
		t.Errorf("Sizeof(osc) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(osc{}.ph); got != 0 {
		t.Errorf("Offsetof(osc.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(osc{}.inc); got != 8 {
		t.Errorf("Offsetof(osc.inc) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(osc{}.vr); got != 16 {
		t.Errorf("Offsetof(osc.vr) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(osc{}.vd); got != 24 {
		t.Errorf("Offsetof(osc.vd) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(osc{}.vph); got != 32 {
		t.Errorf("Offsetof(osc.vph) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(outTop{}); got != 4 {
		t.Errorf("Sizeof(outTop) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(outTop{}.m); got != 0 {
		t.Errorf("Offsetof(outTop.m) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(ov2{}); got != 3888 {
		t.Errorf("Sizeof(ov2) = %d, want 3888", got)
	}
	if got := unsafe.Offsetof(ov2{}.x); got != 0 {
		t.Errorf("Offsetof(ov2.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ov2{}.d); got != 1280 {
		t.Errorf("Offsetof(ov2.d) = %d, want 1280", got)
	}
	if got := unsafe.Offsetof(ov2{}.xa); got != 3824 {
		t.Errorf("Offsetof(ov2.xa) = %d, want 3824", got)
	}
	if got := unsafe.Offsetof(ov2{}.da); got != 3840 {
		t.Errorf("Offsetof(ov2.da) = %d, want 3840", got)
	}
	if got := unsafe.Offsetof(ov2{}.z); got != 3856 {
		t.Errorf("Offsetof(ov2.z) = %d, want 3856", got)
	}
	if got := unsafe.Sizeof(padUI{}); got != 120 {
		t.Errorf("Sizeof(padUI) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(padUI{}.rec); got != 0 {
		t.Errorf("Offsetof(padUI.rec) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(padUI{}.recTrk); got != 8 {
		t.Errorf("Offsetof(padUI.recTrk) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(padUI{}.a); got != 16 {
		t.Errorf("Offsetof(padUI.a) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(padUI{}.b); got != 24 {
		t.Errorf("Offsetof(padUI.b) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(padUI{}.of); got != 32 {
		t.Errorf("Offsetof(padUI.of) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(padUI{}.drag); got != 40 {
		t.Errorf("Offsetof(padUI.drag) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(padUI{}.x); got != 56 {
		t.Errorf("Offsetof(padUI.x) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(padUI{}.browse); got != 64 {
		t.Errorf("Offsetof(padUI.browse) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(padUI{}.flash); got != 72 {
		t.Errorf("Offsetof(padUI.flash) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(padUI{}.recPeak); got != 80 {
		t.Errorf("Offsetof(padUI.recPeak) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(padUI{}.box); got != 88 {
		t.Errorf("Offsetof(padUI.box) = %d, want 88", got)
	}
	if got := unsafe.Sizeof(pan{}); got != 72 {
		t.Errorf("Sizeof(pan) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(pan{}.a); got != 0 {
		t.Errorf("Offsetof(pan.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pan{}.t); got != 8 {
		t.Errorf("Offsetof(pan.t) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pan{}.s); got != 16 {
		t.Errorf("Offsetof(pan.s) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pan{}.d); got != 24 {
		t.Errorf("Offsetof(pan.d) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pan{}.x); got != 32 {
		t.Errorf("Offsetof(pan.x) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(pan{}.y); got != 40 {
		t.Errorf("Offsetof(pan.y) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(pan{}.w); got != 48 {
		t.Errorf("Offsetof(pan.w) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(pan{}.h); got != 56 {
		t.Errorf("Offsetof(pan.h) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(pan{}.set); got != 64 {
		t.Errorf("Offsetof(pan.set) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(panX{}); got != 8 {
		t.Errorf("Sizeof(panX) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(panX{}.ph); got != 0 {
		t.Errorf("Offsetof(panX.ph) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(patch{}); got != 472 {
		t.Errorf("Sizeof(patch) = %d, want 472", got)
	}
	if got := unsafe.Offsetof(patch{}.name); got != 0 {
		t.Errorf("Offsetof(patch.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(patch{}.v); got != 16 {
		t.Errorf("Offsetof(patch.v) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(patch{}.draw); got != 376 {
		t.Errorf("Offsetof(patch.draw) = %d, want 376", got)
	}
	if got := unsafe.Sizeof(pbState{}); got != 48 {
		t.Errorf("Sizeof(pbState) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(pbState{}.cat); got != 0 {
		t.Errorf("Offsetof(pbState.cat) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pbState{}.find); got != 16 {
		t.Errorf("Offsetof(pbState.find) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pbState{}.sy); got != 32 {
		t.Errorf("Offsetof(pbState.sy) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(pbState{}.pick); got != 40 {
		t.Errorf("Offsetof(pbState.pick) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(peaks{}); got != 752 {
		t.Errorf("Sizeof(peaks) = %d, want 752", got)
	}
	if got := unsafe.Offsetof(peaks{}.ch); got != 0 {
		t.Errorf("Offsetof(peaks.ch) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(peaks{}.two); got != 736 {
		t.Errorf("Offsetof(peaks.two) = %d, want 736", got)
	}
	if got := unsafe.Offsetof(peaks{}.n); got != 744 {
		t.Errorf("Offsetof(peaks.n) = %d, want 744", got)
	}
	if got := unsafe.Sizeof(pedal{}); got != 4856 {
		t.Errorf("Sizeof(pedal) = %d, want 4856", got)
	}
	if got := unsafe.Offsetof(pedal{}.kind); got != 4848 {
		t.Errorf("Offsetof(pedal.kind) = %d, want 4848", got)
	}
	if got := unsafe.Sizeof(pedalcomp{}); got != 240 {
		t.Errorf("Sizeof(pedalcomp) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(pedalcomp{}.lp); got != 136 {
		t.Errorf("Offsetof(pedalcomp.lp) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(ph72X{}); got != 560 {
		t.Errorf("Sizeof(ph72X) = %d, want 560", got)
	}
	if got := unsafe.Sizeof(phRow{}); got != 64 {
		t.Errorf("Sizeof(phRow) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(phRow{}.n); got != 0 {
		t.Errorf("Offsetof(phRow.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(phRow{}.d); got != 16 {
		t.Errorf("Offsetof(phRow.d) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(phRow{}.ic); got != 32 {
		t.Errorf("Offsetof(phRow.ic) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(phRow{}.col); got != 48 {
		t.Errorf("Offsetof(phRow.col) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(phRow{}.on); got != 52 {
		t.Errorf("Offsetof(phRow.on) = %d, want 52", got)
	}
	if got := unsafe.Offsetof(phRow{}.off); got != 53 {
		t.Errorf("Offsetof(phRow.off) = %d, want 53", got)
	}
	if got := unsafe.Offsetof(phRow{}.f); got != 56 {
		t.Errorf("Offsetof(phRow.f) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(phase45{}); got != 136 {
		t.Errorf("Sizeof(phase45) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(phase45{}.ph); got != 0 {
		t.Errorf("Offsetof(phase45.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(phase45{}.z); got != 8 {
		t.Errorf("Offsetof(phase45.z) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(phaseCh{}); got != 264 {
		t.Errorf("Sizeof(phaseCh) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(phaseCh{}.s); got != 0 {
		t.Errorf("Offsetof(phaseCh.s) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(phaseCh{}.hp); got != 32 {
		t.Errorf("Offsetof(phaseCh.hp) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(phaseCh{}.lp); got != 136 {
		t.Errorf("Offsetof(phaseCh.lp) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(phaseCh{}.hs); got != 240 {
		t.Errorf("Offsetof(phaseCh.hs) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(phaseCh{}.f); got != 256 {
		t.Errorf("Offsetof(phaseCh.f) = %d, want 256", got)
	}
	if got := unsafe.Sizeof(phaserX{}); got != 560 {
		t.Errorf("Sizeof(phaserX) = %d, want 560", got)
	}
	if got := unsafe.Offsetof(phaserX{}.ph); got != 0 {
		t.Errorf("Offsetof(phaserX.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(phaserX{}.ch); got != 8 {
		t.Errorf("Offsetof(phaserX.ch) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(phaserX{}.c); got != 536 {
		t.Errorf("Offsetof(phaserX.c) = %d, want 536", got)
	}
	if got := unsafe.Offsetof(phaserX{}.run); got != 552 {
		t.Errorf("Offsetof(phaserX.run) = %d, want 552", got)
	}
	if got := unsafe.Sizeof(phoneUI{}); got != 504 {
		t.Errorf("Sizeof(phoneUI) = %d, want 504", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.on); got != 296 {
		t.Errorf("Offsetof(phoneUI.on) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.view); got != 304 {
		t.Errorf("Offsetof(phoneUI.view) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.was); got != 312 {
		t.Errorf("Offsetof(phoneUI.was) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.part); got != 320 {
		t.Errorf("Offsetof(phoneUI.part) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.bpm); got != 328 {
		t.Errorf("Offsetof(phoneUI.bpm) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.bpmAt); got != 336 {
		t.Errorf("Offsetof(phoneUI.bpmAt) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.in); got != 344 {
		t.Errorf("Offsetof(phoneUI.in) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.ev); got != 376 {
		t.Errorf("Offsetof(phoneUI.ev) = %d, want 376", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.big); got != 400 {
		t.Errorf("Offsetof(phoneUI.big) = %d, want 400", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.again); got != 408 {
		t.Errorf("Offsetof(phoneUI.again) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.songY); got != 416 {
		t.Errorf("Offsetof(phoneUI.songY) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.mic); got != 424 {
		t.Errorf("Offsetof(phoneUI.mic) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.micOff); got != 432 {
		t.Errorf("Offsetof(phoneUI.micOff) = %d, want 432", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.small); got != 440 {
		t.Errorf("Offsetof(phoneUI.small) = %d, want 440", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.sx); got != 448 {
		t.Errorf("Offsetof(phoneUI.sx) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.sy); got != 456 {
		t.Errorf("Offsetof(phoneUI.sy) = %d, want 456", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.keptT); got != 464 {
		t.Errorf("Offsetof(phoneUI.keptT) = %d, want 464", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.felt); got != 472 {
		t.Errorf("Offsetof(phoneUI.felt) = %d, want 472", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.keep); got != 480 {
		t.Errorf("Offsetof(phoneUI.keep) = %d, want 480", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.noted); got != 481 {
		t.Errorf("Offsetof(phoneUI.noted) = %d, want 481", got)
	}
	if got := unsafe.Offsetof(phoneUI{}.picked); got != 488 {
		t.Errorf("Offsetof(phoneUI.picked) = %d, want 488", got)
	}
	if got := unsafe.Sizeof(pic{}); got != 40 {
		t.Errorf("Sizeof(pic) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(pic{}.c); got != 0 {
		t.Errorf("Offsetof(pic.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pic{}.x); got != 8 {
		t.Errorf("Offsetof(pic.x) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pic{}.y); got != 16 {
		t.Errorf("Offsetof(pic.y) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pic{}.q); got != 24 {
		t.Errorf("Offsetof(pic.q) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pic{}.a); got != 32 {
		t.Errorf("Offsetof(pic.a) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(piece{}); got != 56 {
		t.Errorf("Sizeof(piece) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(piece{}.at); got != 0 {
		t.Errorf("Offsetof(piece.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(piece{}.l); got != 8 {
		t.Errorf("Offsetof(piece.l) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(piece{}.r); got != 32 {
		t.Errorf("Offsetof(piece.r) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(pipe{}); got != 16 {
		t.Errorf("Sizeof(pipe) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pipe{}.a); got != 0 {
		t.Errorf("Offsetof(pipe.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pipe{}.b); got != 8 {
		t.Errorf("Offsetof(pipe.b) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(pitchBend{}); got != 256 {
		t.Errorf("Sizeof(pitchBend) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.pv); got != 0 {
		t.Errorf("Offsetof(pitchBend.pv) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.in); got != 8 {
		t.Errorf("Offsetof(pitchBend.in) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.st); got != 56 {
		t.Errorf("Offsetof(pitchBend.st) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.n); got != 80 {
		t.Errorf("Offsetof(pitchBend.n) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.out); got != 88 {
		t.Errorf("Offsetof(pitchBend.out) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.sum); got != 136 {
		t.Errorf("Offsetof(pitchBend.sum) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.o0); got != 160 {
		t.Errorf("Offsetof(pitchBend.o0) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.awake); got != 168 {
		t.Errorf("Offsetof(pitchBend.awake) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.a); got != 176 {
		t.Errorf("Offsetof(pitchBend.a) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.b); got != 184 {
		t.Errorf("Offsetof(pitchBend.b) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.c); got != 192 {
		t.Errorf("Offsetof(pitchBend.c) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.sb); got != 200 {
		t.Errorf("Offsetof(pitchBend.sb) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.sc); got != 208 {
		t.Errorf("Offsetof(pitchBend.sc) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.q); got != 216 {
		t.Errorf("Offsetof(pitchBend.q) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.calm); got != 224 {
		t.Errorf("Offsetof(pitchBend.calm) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.g); got != 232 {
		t.Errorf("Offsetof(pitchBend.g) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.was); got != 240 {
		t.Errorf("Offsetof(pitchBend.was) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(pitchBend{}.hasWas); got != 248 {
		t.Errorf("Offsetof(pitchBend.hasWas) = %d, want 248", got)
	}
	if got := unsafe.Sizeof(pitchPt{}); got != 24 {
		t.Errorf("Sizeof(pitchPt) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pitchPt{}.t); got != 0 {
		t.Errorf("Offsetof(pitchPt.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pitchPt{}.in); got != 8 {
		t.Errorf("Offsetof(pitchPt.in) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pitchPt{}.out); got != 16 {
		t.Errorf("Offsetof(pitchPt.out) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(pitchX{}); got != 40 {
		t.Errorf("Sizeof(pitchX) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(pitchX{}.v); got != 0 {
		t.Errorf("Offsetof(pitchX.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pitchX{}.n); got != 16 {
		t.Errorf("Offsetof(pitchX.n) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pitchX{}.dl); got != 24 {
		t.Errorf("Offsetof(pitchX.dl) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(pk{}); got != 16 {
		t.Errorf("Sizeof(pk) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pk{}.m); got != 0 {
		t.Errorf("Offsetof(pk.m) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pk{}.a); got != 8 {
		t.Errorf("Offsetof(pk.a) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(pkCh{}); got != 368 {
		t.Errorf("Sizeof(pkCh) = %d, want 368", got)
	}
	if got := unsafe.Offsetof(pkCh{}.mn); got != 0 {
		t.Errorf("Offsetof(pkCh.mn) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pkCh{}.mx); got != 96 {
		t.Errorf("Offsetof(pkCh.mx) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(pkCh{}.sq); got != 192 {
		t.Errorf("Offsetof(pkCh.sq) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(pkCh{}.a); got != 288 {
		t.Errorf("Offsetof(pkCh.a) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(pkCh{}.b); got != 304 {
		t.Errorf("Offsetof(pkCh.b) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(pkCh{}.s); got != 320 {
		t.Errorf("Offsetof(pkCh.s) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(pkCh{}.n); got != 336 {
		t.Errorf("Offsetof(pkCh.n) = %d, want 336", got)
	}
	if got := unsafe.Sizeof(playUI{}); got != 120 {
		t.Errorf("Sizeof(playUI) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(playUI{}.typing); got != 0 {
		t.Errorf("Offsetof(playUI.typing) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(playUI{}.held); got != 8 {
		t.Errorf("Offsetof(playUI.held) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(playUI{}.mouse); got != 16 {
		t.Errorf("Offsetof(playUI.mouse) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(playUI{}.vel); got != 24 {
		t.Errorf("Offsetof(playUI.vel) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(playUI{}.sus); got != 32 {
		t.Errorf("Offsetof(playUI.sus) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(playUI{}.back); got != 33 {
		t.Errorf("Offsetof(playUI.back) = %d, want 33", got)
	}
	if got := unsafe.Offsetof(playUI{}.find); got != 40 {
		t.Errorf("Offsetof(playUI.find) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(playUI{}.cat); got != 56 {
		t.Errorf("Offsetof(playUI.cat) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(playUI{}.sy); got != 72 {
		t.Errorf("Offsetof(playUI.sy) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(playUI{}.hear); got != 80 {
		t.Errorf("Offsetof(playUI.hear) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(playUI{}.hearT); got != 104 {
		t.Errorf("Offsetof(playUI.hearT) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(playUI{}.hearTrk); got != 112 {
		t.Errorf("Offsetof(playUI.hearTrk) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(player{}); got != 160 {
		t.Errorf("Sizeof(player) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(player{}.e); got != 0 {
		t.Errorf("Offsetof(player.e) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(player{}.mu); got != 8 {
		t.Errorf("Offsetof(player.mu) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(player{}.rm); got != 16 {
		t.Errorf("Offsetof(player.rm) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(player{}.ring); got != 24 {
		t.Errorf("Offsetof(player.ring) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(player{}.r); got != 48 {
		t.Errorf("Offsetof(player.r) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(player{}.w); got != 56 {
		t.Errorf("Offsetof(player.w) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(player{}.marks); got != 64 {
		t.Errorf("Offsetof(player.marks) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(player{}.target); got != 88 {
		t.Errorf("Offsetof(player.target) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(player{}.fresh); got != 96 {
		t.Errorf("Offsetof(player.fresh) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(player{}.gen); got != 104 {
		t.Errorf("Offsetof(player.gen) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(player{}.wake); got != 112 {
		t.Errorf("Offsetof(player.wake) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(player{}.short); got != 120 {
		t.Errorf("Offsetof(player.short) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(player{}.beat); got != 128 {
		t.Errorf("Offsetof(player.beat) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(player{}.hands); got != 136 {
		t.Errorf("Offsetof(player.hands) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(player{}.was); got != 144 {
		t.Errorf("Offsetof(player.was) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(player{}.away); got != 148 {
		t.Errorf("Offsetof(player.away) = %d, want 148", got)
	}
	if got := unsafe.Offsetof(player{}.over); got != 152 {
		t.Errorf("Offsetof(player.over) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(pluck{}); got != 32 {
		t.Errorf("Sizeof(pluck) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(pluck{}.t60); got != 0 {
		t.Errorf("Offsetof(pluck.t60) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pluck{}.dark); got != 8 {
		t.Errorf("Offsetof(pluck.dark) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pluck{}.pick); got != 16 {
		t.Errorf("Offsetof(pluck.pick) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pluck{}.soft); got != 24 {
		t.Errorf("Offsetof(pluck.soft) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(plugCmd{}); got != 104 {
		t.Errorf("Sizeof(plugCmd) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.Do); got != 0 {
		t.Errorf("Offsetof(plugCmd.Do) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.File); got != 16 {
		t.Errorf("Offsetof(plugCmd.File) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.Class); got != 32 {
		t.Errorf("Offsetof(plugCmd.Class) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.Title); got != 48 {
		t.Errorf("Offsetof(plugCmd.Title) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.State); got != 64 {
		t.Errorf("Offsetof(plugCmd.State) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.Param); got != 88 {
		t.Errorf("Offsetof(plugCmd.Param) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(plugCmd{}.V); got != 96 {
		t.Errorf("Offsetof(plugCmd.V) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(plugFX{}); got != 168 {
		t.Errorf("Sizeof(plugFX) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(plugFX{}.ref); got != 0 {
		t.Errorf("Offsetof(plugFX.ref) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugFX{}.q); got != 120 {
		t.Errorf("Offsetof(plugFX.q) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(plugFX{}.mu); got != 128 {
		t.Errorf("Offsetof(plugFX.mu) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(plugFX{}.begun); got != 136 {
		t.Errorf("Offsetof(plugFX.begun) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(plugFX{}.fail); got != 144 {
		t.Errorf("Offsetof(plugFX.fail) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(plugFX{}.used); got != 160 {
		t.Errorf("Offsetof(plugFX.used) = %d, want 160", got)
	}
	if got := unsafe.Sizeof(plugFile{}); got != 56 {
		t.Errorf("Sizeof(plugFile) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(plugFile{}.Size); got != 0 {
		t.Errorf("Offsetof(plugFile.Size) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugFile{}.Time); got != 8 {
		t.Errorf("Offsetof(plugFile.Time) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(plugFile{}.Bad); got != 16 {
		t.Errorf("Offsetof(plugFile.Bad) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(plugFile{}.In); got != 32 {
		t.Errorf("Offsetof(plugFile.In) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(plugProc{}); got != 240 {
		t.Errorf("Sizeof(plugProc) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(plugProc{}.w); got != 0 {
		t.Errorf("Offsetof(plugProc.w) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(plugProc{}.ask); got != 24 {
		t.Errorf("Offsetof(plugProc.ask) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(plugProc{}.did); got != 40 {
		t.Errorf("Offsetof(plugProc.did) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(plugProc{}.out); got != 56 {
		t.Errorf("Offsetof(plugProc.out) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(plugProc{}.outMu); got != 72 {
		t.Errorf("Offsetof(plugProc.outMu) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(plugProc{}.kill); got != 80 {
		t.Errorf("Offsetof(plugProc.kill) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(plugProc{}.ready); got != 88 {
		t.Errorf("Offsetof(plugProc.ready) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(plugProc{}.dead); got != 92 {
		t.Errorf("Offsetof(plugProc.dead) = %d, want 92", got)
	}
	if got := unsafe.Offsetof(plugProc{}.shown); got != 96 {
		t.Errorf("Offsetof(plugProc.shown) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(plugProc{}.why); got != 104 {
		t.Errorf("Offsetof(plugProc.why) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(plugProc{}.lat); got != 120 {
		t.Errorf("Offsetof(plugProc.lat) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(plugProc{}.seq); got != 124 {
		t.Errorf("Offsetof(plugProc.seq) = %d, want 124", got)
	}
	if got := unsafe.Offsetof(plugProc{}.behind); got != 128 {
		t.Errorf("Offsetof(plugProc.behind) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(plugProc{}.missed); got != 136 {
		t.Errorf("Offsetof(plugProc.missed) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(plugProc{}.used); got != 144 {
		t.Errorf("Offsetof(plugProc.used) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(plugProc{}.mu); got != 152 {
		t.Errorf("Offsetof(plugProc.mu) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(plugProc{}.state); got != 160 {
		t.Errorf("Offsetof(plugProc.state) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(plugProc{}.news); got != 184 {
		t.Errorf("Offsetof(plugProc.news) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(plugProc{}.asked); got != 192 {
		t.Errorf("Offsetof(plugProc.asked) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(plugProc{}.touched); got != 200 {
		t.Errorf("Offsetof(plugProc.touched) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(plugProc{}.params); got != 208 {
		t.Errorf("Offsetof(plugProc.params) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(plugProc{}.readyOnce); got != 232 {
		t.Errorf("Offsetof(plugProc.readyOnce) = %d, want 232", got)
	}
	if got := unsafe.Sizeof(plugWire{}); got != 24 {
		t.Errorf("Sizeof(plugWire) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(plugWire{}.b); got != 0 {
		t.Errorf("Offsetof(plugWire.b) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(pt{}); got != 40 {
		t.Errorf("Sizeof(pt) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(pt{}.o); got != 0 {
		t.Errorf("Offsetof(pt.o) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pt{}.a); got != 8 {
		t.Errorf("Offsetof(pt.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pt{}.m); got != 16 {
		t.Errorf("Offsetof(pt.m) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pt{}.mp); got != 24 {
		t.Errorf("Offsetof(pt.mp) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pt{}.pan); got != 32 {
		t.Errorf("Offsetof(pt.pan) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(pumpX{}); got != 32 {
		t.Errorf("Sizeof(pumpX) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(pumpX{}.pos); got != 0 {
		t.Errorf("Offsetof(pumpX.pos) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pumpX{}.g); got != 8 {
		t.Errorf("Offsetof(pumpX.g) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pumpX{}.gr); got != 16 {
		t.Errorf("Offsetof(pumpX.gr) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pumpX{}.on); got != 24 {
		t.Errorf("Offsetof(pumpX.on) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(pushPull{}); got != 1440 {
		t.Errorf("Sizeof(pushPull) = %d, want 1440", got)
	}
	if got := unsafe.Offsetof(pushPull{}.a); got != 0 {
		t.Errorf("Offsetof(pushPull.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pushPull{}.b); got != 416 {
		t.Errorf("Offsetof(pushPull.b) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(pushPull{}.ap); got != 832 {
		t.Errorf("Offsetof(pushPull.ap) = %d, want 832", got)
	}
	if got := unsafe.Offsetof(pushPull{}.pk); got != 1248 {
		t.Errorf("Offsetof(pushPull.pk) = %d, want 1248", got)
	}
	if got := unsafe.Offsetof(pushPull{}.env); got != 1272 {
		t.Errorf("Offsetof(pushPull.env) = %d, want 1272", got)
	}
	if got := unsafe.Offsetof(pushPull{}.g); got != 1296 {
		t.Errorf("Offsetof(pushPull.g) = %d, want 1296", got)
	}
	if got := unsafe.Offsetof(pushPull{}.n); got != 1320 {
		t.Errorf("Offsetof(pushPull.n) = %d, want 1320", got)
	}
	if got := unsafe.Offsetof(pushPull{}.on); got != 1328 {
		t.Errorf("Offsetof(pushPull.on) = %d, want 1328", got)
	}
	if got := unsafe.Offsetof(pushPull{}.depth); got != 1336 {
		t.Errorf("Offsetof(pushPull.depth) = %d, want 1336", got)
	}
	if got := unsafe.Offsetof(pushPull{}.mk); got != 1344 {
		t.Errorf("Offsetof(pushPull.mk) = %d, want 1344", got)
	}
	if got := unsafe.Offsetof(pushPull{}.by); got != 1368 {
		t.Errorf("Offsetof(pushPull.by) = %d, want 1368", got)
	}
	if got := unsafe.Offsetof(pushPull{}.in); got != 1392 {
		t.Errorf("Offsetof(pushPull.in) = %d, want 1392", got)
	}
	if got := unsafe.Offsetof(pushPull{}.out); got != 1416 {
		t.Errorf("Offsetof(pushPull.out) = %d, want 1416", got)
	}
	if got := unsafe.Sizeof(pvFrame{}); got != 216 {
		t.Errorf("Sizeof(pvFrame) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.at); got != 0 {
		t.Errorf("Offsetof(pvFrame.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.mag); got != 8 {
		t.Errorf("Offsetof(pvFrame.mag) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.ph); got != 56 {
		t.Errorf("Offsetof(pvFrame.ph) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.sum); got != 104 {
		t.Errorf("Offsetof(pvFrame.sum) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.top); got != 128 {
		t.Errorf("Offsetof(pvFrame.top) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.dt); got != 136 {
		t.Errorf("Offsetof(pvFrame.dt) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.rot); got != 184 {
		t.Errorf("Offsetof(pvFrame.rot) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(pvFrame{}.two); got != 208 {
		t.Errorf("Offsetof(pvFrame.two) = %d, want 208", got)
	}
	if got := unsafe.Sizeof(pvNode{}); got != 16 {
		t.Errorf("Sizeof(pvNode) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pvNode{}.m); got != 0 {
		t.Errorf("Offsetof(pvNode.m) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pvNode{}.k); got != 8 {
		t.Errorf("Offsetof(pvNode.k) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(pvWork{}); got != 56 {
		t.Errorf("Sizeof(pvWork) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(pvWork{}.f); got != 0 {
		t.Errorf("Offsetof(pvWork.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pvWork{}.re); got != 8 {
		t.Errorf("Offsetof(pvWork.re) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pvWork{}.im); got != 32 {
		t.Errorf("Offsetof(pvWork.im) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(pvoc{}); got != 192 {
		t.Errorf("Sizeof(pvoc) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(pvoc{}.easy); got != 0 {
		t.Errorf("Offsetof(pvoc.easy) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(pvoc{}.n); got != 8 {
		t.Errorf("Offsetof(pvoc.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(pvoc{}.hs); got != 16 {
		t.Errorf("Offsetof(pvoc.hs) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(pvoc{}.h); got != 24 {
		t.Errorf("Offsetof(pvoc.h) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(pvoc{}.win); got != 32 {
		t.Errorf("Offsetof(pvoc.win) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(pvoc{}.syn); got != 56 {
		t.Errorf("Offsetof(pvoc.syn) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(pvoc{}.w); got != 80 {
		t.Errorf("Offsetof(pvoc.w) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(pvoc{}.fr); got != 104 {
		t.Errorf("Offsetof(pvoc.fr) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(pvoc{}.heap); got != 128 {
		t.Errorf("Offsetof(pvoc.heap) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(pvoc{}.done); got != 152 {
		t.Errorf("Offsetof(pvoc.done) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(pvoc{}.seen); got != 176 {
		t.Errorf("Offsetof(pvoc.seen) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(pvoc{}.rnd); got != 184 {
		t.Errorf("Offsetof(pvoc.rnd) = %d, want 184", got)
	}
	if got := unsafe.Sizeof(rack{}); got != 176 {
		t.Errorf("Sizeof(rack) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(rack{}.c); got != 0 {
		t.Errorf("Offsetof(rack.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rack{}.fx); got != 8 {
		t.Errorf("Offsetof(rack.fx) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rack{}.def); got != 32 {
		t.Errorf("Offsetof(rack.def) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(rack{}.p); got != 56 {
		t.Errorf("Offsetof(rack.p) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(rack{}.mix); got != 80 {
		t.Errorf("Offsetof(rack.mix) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(rack{}.tl); got != 104 {
		t.Errorf("Offsetof(rack.tl) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(rack{}.tr); got != 128 {
		t.Errorf("Offsetof(rack.tr) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(rack{}.dl); got != 152 {
		t.Errorf("Offsetof(rack.dl) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(rawP{}); got != 8 {
		t.Errorf("Sizeof(rawP) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rawP{}.m); got != 0 {
		t.Errorf("Offsetof(rawP.m) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(recNote{}); got != 64 {
		t.Errorf("Sizeof(recNote) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(recNote{}.trk); got != 0 {
		t.Errorf("Offsetof(recNote.trk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(recNote{}.lap); got != 8 {
		t.Errorf("Offsetof(recNote.lap) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(recNote{}.ev); got != 16 {
		t.Errorf("Offsetof(recNote.ev) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(recNote{}.at); got != 56 {
		t.Errorf("Offsetof(recNote.at) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(revFit{}); got != 72 {
		t.Errorf("Sizeof(revFit) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(revFit{}.T); got != 0 {
		t.Errorf("Offsetof(revFit.T) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(revFit{}.damp); got != 8 {
		t.Errorf("Offsetof(revFit.damp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(revFit{}.low); got != 16 {
		t.Errorf("Offsetof(revFit.low) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(revFit{}.size); got != 24 {
		t.Errorf("Offsetof(revFit.size) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(revFit{}.hp); got != 32 {
		t.Errorf("Offsetof(revFit.hp) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(revFit{}.hsG); got != 40 {
		t.Errorf("Offsetof(revFit.hsG) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(revFit{}.hs2); got != 48 {
		t.Errorf("Offsetof(revFit.hs2) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(revFit{}.gain); got != 56 {
		t.Errorf("Offsetof(revFit.gain) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(revFit{}.early); got != 64 {
		t.Errorf("Offsetof(revFit.early) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(rider{}); got != 16 {
		t.Errorf("Sizeof(rider) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(rider{}.lv); got != 0 {
		t.Errorf("Offsetof(rider.lv) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rider{}.g); got != 8 {
		t.Errorf("Offsetof(rider.g) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(ringMax{}); got != 72 {
		t.Errorf("Sizeof(ringMax) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(ringMax{}.v); got != 0 {
		t.Errorf("Offsetof(ringMax.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ringMax{}.at); got != 24 {
		t.Errorf("Offsetof(ringMax.at) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(ringMax{}.h); got != 48 {
		t.Errorf("Offsetof(ringMax.h) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(ringMax{}.n); got != 56 {
		t.Errorf("Offsetof(ringMax.n) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(ringMax{}.t); got != 64 {
		t.Errorf("Offsetof(ringMax.t) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(rockX{}); got != 560 {
		t.Errorf("Sizeof(rockX) = %d, want 560", got)
	}
	if got := unsafe.Sizeof(rollUI{}); got != 384 {
		t.Errorf("Sizeof(rollUI) = %d, want 384", got)
	}
	if got := unsafe.Offsetof(rollUI{}.trk); got != 0 {
		t.Errorf("Offsetof(rollUI.trk) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rollUI{}.t0); got != 8 {
		t.Errorf("Offsetof(rollUI.t0) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ppb); got != 16 {
		t.Errorf("Offsetof(rollUI.ppb) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(rollUI{}.sy); got != 24 {
		t.Errorf("Offsetof(rollUI.sy) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(rollUI{}.rh); got != 32 {
		t.Errorf("Offsetof(rollUI.rh) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(rollUI{}.shown); got != 40 {
		t.Errorf("Offsetof(rollUI.shown) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(rollUI{}.midP); got != 48 {
		t.Errorf("Offsetof(rollUI.midP) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(rollUI{}.stay); got != 56 {
		t.Errorf("Offsetof(rollUI.stay) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(rollUI{}.tool); got != 64 {
		t.Errorf("Offsetof(rollUI.tool) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ourType); got != 72 {
		t.Errorf("Offsetof(rollUI.ourType) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ourTool); got != 80 {
		t.Errorf("Offsetof(rollUI.ourTool) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(rollUI{}.mute); got != 88 {
		t.Errorf("Offsetof(rollUI.mute) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(rollUI{}.fold); got != 89 {
		t.Errorf("Offsetof(rollUI.fold) = %d, want 89", got)
	}
	if got := unsafe.Offsetof(rollUI{}.focus); got != 90 {
		t.Errorf("Offsetof(rollUI.focus) = %d, want 90", got)
	}
	if got := unsafe.Offsetof(rollUI{}.grid); got != 96 {
		t.Errorf("Offsetof(rollUI.grid) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(rollUI{}.long); got != 104 {
		t.Errorf("Offsetof(rollUI.long) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(rollUI{}.held); got != 112 {
		t.Errorf("Offsetof(rollUI.held) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(rollUI{}.cb); got != 120 {
		t.Errorf("Offsetof(rollUI.cb) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ping); got != 144 {
		t.Errorf("Offsetof(rollUI.ping) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(rollUI{}.pingT); got != 152 {
		t.Errorf("Offsetof(rollUI.pingT) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ring); got != 160 {
		t.Errorf("Offsetof(rollUI.ring) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ringTrk); got != 184 {
		t.Errorf("Offsetof(rollUI.ringTrk) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ringT); got != 192 {
		t.Errorf("Offsetof(rollUI.ringT) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(rollUI{}.drag); got != 200 {
		t.Errorf("Offsetof(rollUI.drag) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(rollUI{}.x); got != 216 {
		t.Errorf("Offsetof(rollUI.x) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(rollUI{}.y); got != 224 {
		t.Errorf("Offsetof(rollUI.y) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(rollUI{}.at); got != 232 {
		t.Errorf("Offsetof(rollUI.at) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(rollUI{}.c); got != 240 {
		t.Errorf("Offsetof(rollUI.c) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(rollUI{}.i); got != 248 {
		t.Errorf("Offsetof(rollUI.i) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(rollUI{}.row); got != 256 {
		t.Errorf("Offsetof(rollUI.row) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(rollUI{}.moved); got != 264 {
		t.Errorf("Offsetof(rollUI.moved) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(rollUI{}.tog); got != 265 {
		t.Errorf("Offsetof(rollUI.tog) = %d, want 265", got)
	}
	if got := unsafe.Offsetof(rollUI{}.auto); got != 266 {
		t.Errorf("Offsetof(rollUI.auto) = %d, want 266", got)
	}
	if got := unsafe.Offsetof(rollUI{}.was); got != 272 {
		t.Errorf("Offsetof(rollUI.was) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(rollUI{}.rowsTrk); got != 280 {
		t.Errorf("Offsetof(rollUI.rowsTrk) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(rollUI{}.rhNow); got != 288 {
		t.Errorf("Offsetof(rollUI.rhNow) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(rollUI{}.rowsAt); got != 296 {
		t.Errorf("Offsetof(rollUI.rowsAt) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(rollUI{}.view); got != 320 {
		t.Errorf("Offsetof(rollUI.view) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(rollUI{}.ran); got != 352 {
		t.Errorf("Offsetof(rollUI.ran) = %d, want 352", got)
	}
	if got := unsafe.Offsetof(rollUI{}.from); got != 360 {
		t.Errorf("Offsetof(rollUI.from) = %d, want 360", got)
	}
	if got := unsafe.Offsetof(rollUI{}.headWas); got != 368 {
		t.Errorf("Offsetof(rollUI.headWas) = %d, want 368", got)
	}
	if got := unsafe.Offsetof(rollUI{}.find); got != 376 {
		t.Errorf("Offsetof(rollUI.find) = %d, want 376", got)
	}
	if got := unsafe.Sizeof(roomMap{}); got != 208 {
		t.Errorf("Sizeof(roomMap) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(roomMap{}.name); got != 0 {
		t.Errorf("Offsetof(roomMap.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(roomMap{}.space); got != 16 {
		t.Errorf("Offsetof(roomMap.space) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(roomMap{}.same); got != 24 {
		t.Errorf("Offsetof(roomMap.same) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(roomMap{}.e); got != 32 {
		t.Errorf("Offsetof(roomMap.e) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(rot{}); got != 448 {
		t.Errorf("Sizeof(rot) = %d, want 448", got)
	}
	if got := unsafe.Offsetof(rot{}.x); got != 0 {
		t.Errorf("Offsetof(rot.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rot{}.m); got != 416 {
		t.Errorf("Offsetof(rot.m) = %d, want 416", got)
	}
	if got := unsafe.Offsetof(rot{}.h); got != 424 {
		t.Errorf("Offsetof(rot.h) = %d, want 424", got)
	}
	if got := unsafe.Offsetof(rot{}.b); got != 432 {
		t.Errorf("Offsetof(rot.b) = %d, want 432", got)
	}
	if got := unsafe.Offsetof(rot{}.sh); got != 440 {
		t.Errorf("Offsetof(rot.sh) = %d, want 440", got)
	}
	if got := unsafe.Sizeof(row{}); got != 16 {
		t.Errorf("Sizeof(row) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(row{}.ins); got != 0 {
		t.Errorf("Offsetof(row.ins) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(row{}.tr); got != 8 {
		t.Errorf("Offsetof(row.tr) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(rowDrag{}); got != 80 {
		t.Errorf("Sizeof(rowDrag) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.id); got != 0 {
		t.Errorf("Offsetof(rowDrag.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.y0); got != 8 {
		t.Errorf("Offsetof(rowDrag.y0) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.grab); got != 16 {
		t.Errorf("Offsetof(rowDrag.grab) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.on); got != 24 {
		t.Errorf("Offsetof(rowDrag.on) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.until); got != 32 {
		t.Errorf("Offsetof(rowDrag.until) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.at); got != 40 {
		t.Errorf("Offsetof(rowDrag.at) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.frame); got != 64 {
		t.Errorf("Offsetof(rowDrag.frame) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(rowDrag{}.placed); got != 72 {
		t.Errorf("Offsetof(rowDrag.placed) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(run{}); got != 24 {
		t.Errorf("Sizeof(run) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(run{}.i); got != 0 {
		t.Errorf("Offsetof(run.i) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(run{}.j); got != 8 {
		t.Errorf("Offsetof(run.j) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(run{}.k); got != 16 {
		t.Errorf("Offsetof(run.k) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(rv{}); got != 72 {
		t.Errorf("Sizeof(rv) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(rv{}.f); got != 0 {
		t.Errorf("Offsetof(rv.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rv{}.a); got != 8 {
		t.Errorf("Offsetof(rv.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rv{}.b); got != 32 {
		t.Errorf("Offsetof(rv.b) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(rv{}.env); got != 56 {
		t.Errorf("Offsetof(rv.env) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(rv{}.e2); got != 64 {
		t.Errorf("Offsetof(rv.e2) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(saturator{}); got != 4848 {
		t.Errorf("Sizeof(saturator) = %d, want 4848", got)
	}
	if got := unsafe.Sizeof(scaled{}); got != 48 {
		t.Errorf("Sizeof(scaled) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(scaled{}.id); got != 0 {
		t.Errorf("Offsetof(scaled.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(scaled{}.w); got != 8 {
		t.Errorf("Offsetof(scaled.w) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(scaled{}.h); got != 16 {
		t.Errorf("Offsetof(scaled.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(scaled{}.px); got != 24 {
		t.Errorf("Offsetof(scaled.px) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(scratchUI{}); got != 40 {
		t.Errorf("Sizeof(scratchUI) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(scratchUI{}.kind); got != 0 {
		t.Errorf("Offsetof(scratchUI.kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(scratchUI{}.speed); got != 8 {
		t.Errorf("Offsetof(scratchUI.speed) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(scratchUI{}.bars); got != 16 {
		t.Errorf("Offsetof(scratchUI.bars) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(scratchUI{}.depth); got != 24 {
		t.Errorf("Offsetof(scratchUI.depth) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(scratchUI{}.been); got != 32 {
		t.Errorf("Offsetof(scratchUI.been) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(seg{}); got != 24 {
		t.Errorf("Sizeof(seg) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(seg{}.a); got != 0 {
		t.Errorf("Offsetof(seg.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(seg{}.b); got != 8 {
		t.Errorf("Offsetof(seg.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(seg{}.m); got != 16 {
		t.Errorf("Offsetof(seg.m) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(sfGen{}); got != 4 {
		t.Errorf("Sizeof(sfGen) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(sfGen{}.op); got != 0 {
		t.Errorf("Offsetof(sfGen.op) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sfGen{}.val); got != 2 {
		t.Errorf("Offsetof(sfGen.val) = %d, want 2", got)
	}
	if got := unsafe.Sizeof(sfHead{}); got != 56 {
		t.Errorf("Sizeof(sfHead) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sfHead{}.start); got != 0 {
		t.Errorf("Offsetof(sfHead.start) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sfHead{}.end); got != 8 {
		t.Errorf("Offsetof(sfHead.end) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sfHead{}.la); got != 16 {
		t.Errorf("Offsetof(sfHead.la) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sfHead{}.lb); got != 24 {
		t.Errorf("Offsetof(sfHead.lb) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sfHead{}.rate); got != 32 {
		t.Errorf("Offsetof(sfHead.rate) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sfHead{}.root); got != 40 {
		t.Errorf("Offsetof(sfHead.root) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(sfHead{}.cents); got != 48 {
		t.Errorf("Offsetof(sfHead.cents) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(sfPreset{}); got != 56 {
		t.Errorf("Sizeof(sfPreset) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sfPreset{}.name); got != 0 {
		t.Errorf("Offsetof(sfPreset.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sfPreset{}.bank); got != 16 {
		t.Errorf("Offsetof(sfPreset.bank) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sfPreset{}.prog); got != 24 {
		t.Errorf("Offsetof(sfPreset.prog) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sfPreset{}.zones); got != 32 {
		t.Errorf("Offsetof(sfPreset.zones) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(sfSample{}); got != 24 {
		t.Errorf("Sizeof(sfSample) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sfSample{}.x); got != 0 {
		t.Errorf("Offsetof(sfSample.x) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(sfZone{}); got != 168 {
		t.Errorf("Sizeof(sfZone) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(sfZone{}.loK); got != 0 {
		t.Errorf("Offsetof(sfZone.loK) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sfZone{}.hiK); got != 8 {
		t.Errorf("Offsetof(sfZone.hiK) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sfZone{}.loV); got != 16 {
		t.Errorf("Offsetof(sfZone.loV) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sfZone{}.hiV); got != 24 {
		t.Errorf("Offsetof(sfZone.hiV) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sfZone{}.smp); got != 32 {
		t.Errorf("Offsetof(sfZone.smp) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sfZone{}.root); got != 40 {
		t.Errorf("Offsetof(sfZone.root) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(sfZone{}.scale); got != 48 {
		t.Errorf("Offsetof(sfZone.scale) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(sfZone{}.from); got != 56 {
		t.Errorf("Offsetof(sfZone.from) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sfZone{}.to); got != 64 {
		t.Errorf("Offsetof(sfZone.to) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(sfZone{}.la); got != 72 {
		t.Errorf("Offsetof(sfZone.la) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(sfZone{}.lb); got != 80 {
		t.Errorf("Offsetof(sfZone.lb) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(sfZone{}.mode); got != 88 {
		t.Errorf("Offsetof(sfZone.mode) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(sfZone{}.gain); got != 96 {
		t.Errorf("Offsetof(sfZone.gain) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(sfZone{}.pan); got != 104 {
		t.Errorf("Offsetof(sfZone.pan) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(sfZone{}.att); got != 112 {
		t.Errorf("Offsetof(sfZone.att) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(sfZone{}.hold); got != 120 {
		t.Errorf("Offsetof(sfZone.hold) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(sfZone{}.dec); got != 128 {
		t.Errorf("Offsetof(sfZone.dec) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(sfZone{}.sus); got != 136 {
		t.Errorf("Offsetof(sfZone.sus) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(sfZone{}.rel); got != 144 {
		t.Errorf("Offsetof(sfZone.rel) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(sfZone{}.fc); got != 152 {
		t.Errorf("Offsetof(sfZone.fc) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(sfZone{}.group); got != 160 {
		t.Errorf("Offsetof(sfZone.group) = %d, want 160", got)
	}
	if got := unsafe.Sizeof(shaper{}); got != 4848 {
		t.Errorf("Sizeof(shaper) = %d, want 4848", got)
	}
	if got := unsafe.Offsetof(shaper{}.os); got != 0 {
		t.Errorf("Offsetof(shaper.os) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(shaper{}.pre); got != 3888 {
		t.Errorf("Offsetof(shaper.pre) = %d, want 3888", got)
	}
	if got := unsafe.Offsetof(shaper{}.pos); got != 4200 {
		t.Errorf("Offsetof(shaper.pos) = %d, want 4200", got)
	}
	if got := unsafe.Offsetof(shaper{}.dc); got != 4512 {
		t.Errorf("Offsetof(shaper.dc) = %d, want 4512", got)
	}
	if got := unsafe.Offsetof(shaper{}.mode); got != 4544 {
		t.Errorf("Offsetof(shaper.mode) = %d, want 4544", got)
	}
	if got := unsafe.Offsetof(shaper{}.dly); got != 4552 {
		t.Errorf("Offsetof(shaper.dly) = %d, want 4552", got)
	}
	if got := unsafe.Offsetof(shaper{}.dp); got != 4824 {
		t.Errorf("Offsetof(shaper.dp) = %d, want 4824", got)
	}
	if got := unsafe.Offsetof(shaper{}.px); got != 4832 {
		t.Errorf("Offsetof(shaper.px) = %d, want 4832", got)
	}
	if got := unsafe.Sizeof(shaper2{}); got != 32 {
		t.Errorf("Sizeof(shaper2) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(shaper2{}.now); got != 0 {
		t.Errorf("Offsetof(shaper2.now) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(shaper2{}.was); got != 8 {
		t.Errorf("Offsetof(shaper2.was) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(shaper2{}.long); got != 16 {
		t.Errorf("Offsetof(shaper2.long) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(shaper2{}.h); got != 24 {
		t.Errorf("Offsetof(shaper2.h) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(shelf1{}); got != 40 {
		t.Errorf("Sizeof(shelf1) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(shelf1{}.b0); got != 0 {
		t.Errorf("Offsetof(shelf1.b0) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(shelf1{}.b1); got != 8 {
		t.Errorf("Offsetof(shelf1.b1) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(shelf1{}.a1); got != 16 {
		t.Errorf("Offsetof(shelf1.a1) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(shelf1{}.x); got != 24 {
		t.Errorf("Offsetof(shelf1.x) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(shelf1{}.y); got != 32 {
		t.Errorf("Offsetof(shelf1.y) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(shelfItem{}); got != 120 {
		t.Errorf("Sizeof(shelfItem) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.id); got != 0 {
		t.Errorf("Offsetof(shelfItem.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.name); got != 16 {
		t.Errorf("Offsetof(shelfItem.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.info); got != 32 {
		t.Errorf("Offsetof(shelfItem.info) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.cat); got != 48 {
		t.Errorf("Offsetof(shelfItem.cat) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.aka); got != 64 {
		t.Errorf("Offsetof(shelfItem.aka) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.loop); got != 80 {
		t.Errorf("Offsetof(shelfItem.loop) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.snd); got != 88 {
		t.Errorf("Offsetof(shelfItem.snd) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.key); got != 96 {
		t.Errorf("Offsetof(shelfItem.key) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(shelfItem{}.file); got != 104 {
		t.Errorf("Offsetof(shelfItem.file) = %d, want 104", got)
	}
	if got := unsafe.Sizeof(sight{}); got != 136 {
		t.Errorf("Sizeof(sight) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(sight{}.kind); got != 0 {
		t.Errorf("Offsetof(sight.kind) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sight{}.a); got != 8 {
		t.Errorf("Offsetof(sight.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sight{}.b); got != 32 {
		t.Errorf("Offsetof(sight.b) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sight{}.more); got != 56 {
		t.Errorf("Offsetof(sight.more) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sight{}.c); got != 80 {
		t.Errorf("Offsetof(sight.c) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(sight{}.w); got != 104 {
		t.Errorf("Offsetof(sight.w) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(sight{}.h); got != 112 {
		t.Errorf("Offsetof(sight.h) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(sight{}.span); got != 120 {
		t.Errorf("Offsetof(sight.span) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(sight{}.key); got != 128 {
		t.Errorf("Offsetof(sight.key) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(sightBox{}); got != 48 {
		t.Errorf("Sizeof(sightBox) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(sightBox{}.mu); got != 0 {
		t.Errorf("Offsetof(sightBox.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sightBox{}.now); got != 8 {
		t.Errorf("Offsetof(sightBox.now) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sightBox{}.goal); got != 16 {
		t.Errorf("Offsetof(sightBox.goal) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sightBox{}.want); got != 24 {
		t.Errorf("Offsetof(sightBox.want) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sightBox{}.busy); got != 32 {
		t.Errorf("Offsetof(sightBox.busy) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sightBox{}.seen); got != 40 {
		t.Errorf("Offsetof(sightBox.seen) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(singers{}); got != 136 {
		t.Errorf("Sizeof(singers) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(singers{}.v); got != 0 {
		t.Errorf("Offsetof(singers.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(singers{}.g); got != 8 {
		t.Errorf("Offsetof(singers.g) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(singers{}.dl); got != 40 {
		t.Errorf("Offsetof(singers.dl) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(singers{}.late); got != 56 {
		t.Errorf("Offsetof(singers.late) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(singers{}.rt); got != 88 {
		t.Errorf("Offsetof(singers.rt) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(singers{}.per); got != 120 {
		t.Errorf("Offsetof(singers.per) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(singers{}.held); got != 128 {
		t.Errorf("Offsetof(singers.held) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(smallPic{}); got != 40 {
		t.Errorf("Sizeof(smallPic) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(smallPic{}.w); got != 0 {
		t.Errorf("Offsetof(smallPic.w) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(smallPic{}.h); got != 8 {
		t.Errorf("Offsetof(smallPic.h) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(smallPic{}.px); got != 16 {
		t.Errorf("Offsetof(smallPic.px) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(smoothUI{}); got != 40 {
		t.Errorf("Sizeof(smoothUI) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(smoothUI{}.tune); got != 0 {
		t.Errorf("Offsetof(smoothUI.tune) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(smoothUI{}.calm); got != 8 {
		t.Errorf("Offsetof(smoothUI.calm) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(smoothUI{}.even); got != 16 {
		t.Errorf("Offsetof(smoothUI.even) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(smoothUI{}.kind); got != 24 {
		t.Errorf("Offsetof(smoothUI.kind) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(smoothUI{}.whole); got != 32 {
		t.Errorf("Offsetof(smoothUI.whole) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(solidG{}); got != 144 {
		t.Errorf("Sizeof(solidG) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(solidG{}.c); got != 8 {
		t.Errorf("Offsetof(solidG.c) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(solidG{}.hp); got != 40 {
		t.Errorf("Offsetof(solidG.hp) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(songGroup{}); got != 104 {
		t.Errorf("Sizeof(songGroup) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(songGroup{}.key); got != 0 {
		t.Errorf("Offsetof(songGroup.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(songGroup{}.name); got != 16 {
		t.Errorf("Offsetof(songGroup.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(songGroup{}.files); got != 32 {
		t.Errorf("Offsetof(songGroup.files) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(songGroup{}.busy); got != 56 {
		t.Errorf("Offsetof(songGroup.busy) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(songGroup{}.fresh); got != 57 {
		t.Errorf("Offsetof(songGroup.fresh) = %d, want 57", got)
	}
	if got := unsafe.Offsetof(songGroup{}.js); got != 58 {
		t.Errorf("Offsetof(songGroup.js) = %d, want 58", got)
	}
	if got := unsafe.Offsetof(songGroup{}.mb); got != 64 {
		t.Errorf("Offsetof(songGroup.mb) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(songGroup{}.last); got != 72 {
		t.Errorf("Offsetof(songGroup.last) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(songGroup{}.typed); got != 96 {
		t.Errorf("Offsetof(songGroup.typed) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(songGroup{}.saving); got != 97 {
		t.Errorf("Offsetof(songGroup.saving) = %d, want 97", got)
	}
	if got := unsafe.Sizeof(songPlay{}); got != 152 {
		t.Errorf("Sizeof(songPlay) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(songPlay{}.path); got != 0 {
		t.Errorf("Offsetof(songPlay.path) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(songPlay{}.name); got != 16 {
		t.Errorf("Offsetof(songPlay.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(songPlay{}.song); got != 32 {
		t.Errorf("Offsetof(songPlay.song) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(songPlay{}.ver); got != 40 {
		t.Errorf("Offsetof(songPlay.ver) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(songPlay{}.mix); got != 48 {
		t.Errorf("Offsetof(songPlay.mix) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(songPlay{}.on); got != 56 {
		t.Errorf("Offsetof(songPlay.on) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(songPlay{}.wait); got != 60 {
		t.Errorf("Offsetof(songPlay.wait) = %d, want 60", got)
	}
	if got := unsafe.Offsetof(songPlay{}.pos); got != 64 {
		t.Errorf("Offsetof(songPlay.pos) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(songPlay{}.vol); got != 72 {
		t.Errorf("Offsetof(songPlay.vol) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(songPlay{}.err); got != 80 {
		t.Errorf("Offsetof(songPlay.err) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(songPlay{}.ended); got != 96 {
		t.Errorf("Offsetof(songPlay.ended) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(songPlay{}.have); got != 104 {
		t.Errorf("Offsetof(songPlay.have) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(songPlay{}.g); got != 128 {
		t.Errorf("Offsetof(songPlay.g) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(songPlay{}.was); got != 136 {
		t.Errorf("Offsetof(songPlay.was) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(songPlay{}.at); got != 144 {
		t.Errorf("Offsetof(songPlay.at) = %d, want 144", got)
	}
	if got := unsafe.Sizeof(sound{}); got != 144 {
		t.Errorf("Sizeof(sound) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(sound{}.id); got != 0 {
		t.Errorf("Offsetof(sound.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sound{}.name); got != 16 {
		t.Errorf("Offsetof(sound.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sound{}.cat); got != 32 {
		t.Errorf("Offsetof(sound.cat) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sound{}.step); got != 48 {
		t.Errorf("Offsetof(sound.step) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(sound{}.rel); got != 56 {
		t.Errorf("Offsetof(sound.rel) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sound{}.vel); got != 64 {
		t.Errorf("Offsetof(sound.vel) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(sound{}.gain); got != 72 {
		t.Errorf("Offsetof(sound.gain) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(sound{}.wet); got != 80 {
		t.Errorf("Offsetof(sound.wet) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(sound{}.tail); got != 88 {
		t.Errorf("Offsetof(sound.tail) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(sound{}.mono); got != 96 {
		t.Errorf("Offsetof(sound.mono) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(sound{}.once); got != 97 {
		t.Errorf("Offsetof(sound.once) = %d, want 97", got)
	}
	if got := unsafe.Offsetof(sound{}.kit); got != 104 {
		t.Errorf("Offsetof(sound.kit) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(sound{}.make); got != 112 {
		t.Errorf("Offsetof(sound.make) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(sound{}.sf); got != 120 {
		t.Errorf("Offsetof(sound.sf) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(sound{}.font); got != 128 {
		t.Errorf("Offsetof(sound.font) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(sound{}.my); got != 136 {
		t.Errorf("Offsetof(sound.my) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(soundFont{}); got != 104 {
		t.Errorf("Sizeof(soundFont) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(soundFont{}.name); got != 0 {
		t.Errorf("Offsetof(soundFont.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(soundFont{}.raw); got != 16 {
		t.Errorf("Offsetof(soundFont.raw) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(soundFont{}.size); got != 32 {
		t.Errorf("Offsetof(soundFont.size) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(soundFont{}.pre); got != 40 {
		t.Errorf("Offsetof(soundFont.pre) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(soundFont{}.mu); got != 64 {
		t.Errorf("Offsetof(soundFont.mu) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(soundFont{}.got); got != 72 {
		t.Errorf("Offsetof(soundFont.got) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(soundFont{}.head); got != 80 {
		t.Errorf("Offsetof(soundFont.head) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(spectral{}); got != 160 {
		t.Errorf("Sizeof(spectral) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(spectral{}.s); got != 0 {
		t.Errorf("Offsetof(spectral.s) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(spectral{}.nf); got != 8 {
		t.Errorf("Offsetof(spectral.nf) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(spectral{}.g); got != 32 {
		t.Errorf("Offsetof(spectral.g) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(spectral{}.pw); got != 56 {
		t.Errorf("Offsetof(spectral.pw) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(spectral{}.tail); got != 80 {
		t.Errorf("Offsetof(spectral.tail) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(spectral{}.min); got != 104 {
		t.Errorf("Offsetof(spectral.min) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(spectral{}.k); got != 128 {
		t.Errorf("Offsetof(spectral.k) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(spectral{}.mi); got != 136 {
		t.Errorf("Offsetof(spectral.mi) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(spectral{}.mode); got != 144 {
		t.Errorf("Offsetof(spectral.mode) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(spectral{}.first); got != 152 {
		t.Errorf("Offsetof(spectral.first) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(spliceX{}); got != 131104 {
		t.Errorf("Sizeof(spliceX) = %d, want 131104", got)
	}
	if got := unsafe.Offsetof(spliceX{}.x); got != 0 {
		t.Errorf("Offsetof(spliceX.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(spliceX{}.n); got != 131072 {
		t.Errorf("Offsetof(spliceX.n) = %d, want 131072", got)
	}
	if got := unsafe.Offsetof(spliceX{}.a); got != 131080 {
		t.Errorf("Offsetof(spliceX.a) = %d, want 131080", got)
	}
	if got := unsafe.Offsetof(spliceX{}.b); got != 131088 {
		t.Errorf("Offsetof(spliceX.b) = %d, want 131088", got)
	}
	if got := unsafe.Offsetof(spliceX{}.fade); got != 131096 {
		t.Errorf("Offsetof(spliceX.fade) = %d, want 131096", got)
	}
	if got := unsafe.Sizeof(springFit{}); got != 72 {
		t.Errorf("Sizeof(springFit) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(springFit{}.T); got != 0 {
		t.Errorf("Offsetof(springFit.T) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(springFit{}.damp); got != 8 {
		t.Errorf("Offsetof(springFit.damp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(springFit{}.hp); got != 16 {
		t.Errorf("Offsetof(springFit.hp) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(springFit{}.hpQ); got != 24 {
		t.Errorf("Offsetof(springFit.hpQ) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(springFit{}.lp); got != 32 {
		t.Errorf("Offsetof(springFit.lp) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(springFit{}.lpQ); got != 40 {
		t.Errorf("Offsetof(springFit.lpQ) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(springFit{}.gain); got != 48 {
		t.Errorf("Offsetof(springFit.gain) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(springFit{}.pkF); got != 56 {
		t.Errorf("Offsetof(springFit.pkF) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(springFit{}.pkG); got != 64 {
		t.Errorf("Offsetof(springFit.pkG) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(springX{}); got != 864 {
		t.Errorf("Sizeof(springX) = %d, want 864", got)
	}
	if got := unsafe.Offsetof(springX{}.f); got != 0 {
		t.Errorf("Offsetof(springX.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(springX{}.a); got != 8 {
		t.Errorf("Offsetof(springX.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(springX{}.b); got != 32 {
		t.Errorf("Offsetof(springX.b) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(springX{}.z); got != 56 {
		t.Errorf("Offsetof(springX.z) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(springX{}.d); got != 536 {
		t.Errorf("Offsetof(springX.d) = %d, want 536", got)
	}
	if got := unsafe.Offsetof(springX{}.hp); got != 544 {
		t.Errorf("Offsetof(springX.hp) = %d, want 544", got)
	}
	if got := unsafe.Offsetof(springX{}.lp); got != 648 {
		t.Errorf("Offsetof(springX.lp) = %d, want 648", got)
	}
	if got := unsafe.Offsetof(springX{}.hs); got != 752 {
		t.Errorf("Offsetof(springX.hs) = %d, want 752", got)
	}
	if got := unsafe.Offsetof(springX{}.fit); got != 856 {
		t.Errorf("Offsetof(springX.fit) = %d, want 856", got)
	}
	if got := unsafe.Sizeof(sprite{}); got != 48 {
		t.Errorf("Sizeof(sprite) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(sprite{}.w); got != 0 {
		t.Errorf("Offsetof(sprite.w) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sprite{}.h); got != 8 {
		t.Errorf("Offsetof(sprite.h) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sprite{}.px); got != 16 {
		t.Errorf("Offsetof(sprite.px) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sprite{}.mem); got != 40 {
		t.Errorf("Offsetof(sprite.mem) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(squeezeX{}); got != 232 {
		t.Errorf("Sizeof(squeezeX) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(squeezeX{}.hp); got != 0 {
		t.Errorf("Offsetof(squeezeX.hp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(squeezeX{}.lp); got != 104 {
		t.Errorf("Offsetof(squeezeX.lp) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(squeezeX{}.g); got != 208 {
		t.Errorf("Offsetof(squeezeX.g) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(squeezeX{}.gr); got != 216 {
		t.Errorf("Offsetof(squeezeX.gr) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(squeezeX{}.on); got != 224 {
		t.Errorf("Offsetof(squeezeX.on) = %d, want 224", got)
	}
	if got := unsafe.Sizeof(stackX{}); got != 128 {
		t.Errorf("Sizeof(stackX) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(stackX{}.v); got != 0 {
		t.Errorf("Offsetof(stackX.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stackX{}.mk); got != 96 {
		t.Errorf("Offsetof(stackX.mk) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(stackX{}.n); got != 104 {
		t.Errorf("Offsetof(stackX.n) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(stackX{}.dl); got != 112 {
		t.Errorf("Offsetof(stackX.dl) = %d, want 112", got)
	}
	if got := unsafe.Sizeof(starter{}); got != 192 {
		t.Errorf("Sizeof(starter) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(starter{}.name); got != 0 {
		t.Errorf("Offsetof(starter.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(starter{}.kit); got != 16 {
		t.Errorf("Offsetof(starter.kit) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(starter{}.bpm); got != 32 {
		t.Errorf("Offsetof(starter.bpm) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(starter{}.swing); got != 40 {
		t.Errorf("Offsetof(starter.swing) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(starter{}.bars); got != 48 {
		t.Errorf("Offsetof(starter.bars) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(starter{}.rows); got != 56 {
		t.Errorf("Offsetof(starter.rows) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(starter{}.vol); got != 184 {
		t.Errorf("Offsetof(starter.vol) = %d, want 184", got)
	}
	if got := unsafe.Sizeof(stft{}); got != 256 {
		t.Errorf("Sizeof(stft) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(stft{}.n); got != 0 {
		t.Errorf("Offsetof(stft.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stft{}.hop); got != 8 {
		t.Errorf("Offsetof(stft.hop) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(stft{}.pos); got != 16 {
		t.Errorf("Offsetof(stft.pos) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(stft{}.fill); got != 24 {
		t.Errorf("Offsetof(stft.fill) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(stft{}.f); got != 32 {
		t.Errorf("Offsetof(stft.f) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(stft{}.win); got != 40 {
		t.Errorf("Offsetof(stft.win) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(stft{}.in); got != 64 {
		t.Errorf("Offsetof(stft.in) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(stft{}.out); got != 112 {
		t.Errorf("Offsetof(stft.out) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(stft{}.re); got != 160 {
		t.Errorf("Offsetof(stft.re) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(stft{}.im); got != 208 {
		t.Errorf("Offsetof(stft.im) = %d, want 208", got)
	}
	if got := unsafe.Sizeof(stompX{}); got != 8 {
		t.Errorf("Sizeof(stompX) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(stompX{}.d); got != 0 {
		t.Errorf("Offsetof(stompX.d) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(studioX{}); got != 392 {
		t.Errorf("Sizeof(studioX) = %d, want 392", got)
	}
	if got := unsafe.Offsetof(studioX{}.f); got != 0 {
		t.Errorf("Offsetof(studioX.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(studioX{}.a); got != 8 {
		t.Errorf("Offsetof(studioX.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(studioX{}.b); got != 32 {
		t.Errorf("Offsetof(studioX.b) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(studioX{}.hp); got != 56 {
		t.Errorf("Offsetof(studioX.hp) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(studioX{}.hs); got != 88 {
		t.Errorf("Offsetof(studioX.hs) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(studioX{}.fit); got != 296 {
		t.Errorf("Offsetof(studioX.fit) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(studioX{}.was); got != 304 {
		t.Errorf("Offsetof(studioX.was) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(studioX{}.q); got != 320 {
		t.Errorf("Offsetof(studioX.q) = %d, want 320", got)
	}
	if got := unsafe.Sizeof(stutFX{}); got != 320 {
		t.Errorf("Sizeof(stutFX) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(stutFX{}.m); got != 0 {
		t.Errorf("Offsetof(stutFX.m) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stutFX{}.n); got != 16 {
		t.Errorf("Offsetof(stutFX.n) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(stutFX{}.on); got != 24 {
		t.Errorf("Offsetof(stutFX.on) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(stutFX{}.piece); got != 32 {
		t.Errorf("Offsetof(stutFX.piece) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(stutFX{}.have); got != 80 {
		t.Errorf("Offsetof(stutFX.have) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(stutFX{}.at); got != 88 {
		t.Errorf("Offsetof(stutFX.at) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(stutFX{}.long); got != 96 {
		t.Errorf("Offsetof(stutFX.long) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(stutFX{}.many); got != 104 {
		t.Errorf("Offsetof(stutFX.many) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(stutFX{}.env); got != 112 {
		t.Errorf("Offsetof(stutFX.env) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(stutFX{}.top); got != 120 {
		t.Errorf("Offsetof(stutFX.top) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(stutFX{}.quiet); got != 128 {
		t.Errorf("Offsetof(stutFX.quiet) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(stutFX{}.armed); got != 136 {
		t.Errorf("Offsetof(stutFX.armed) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(stutFX{}.soft); got != 144 {
		t.Errorf("Offsetof(stutFX.soft) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(stutFX{}.step); got != 152 {
		t.Errorf("Offsetof(stutFX.step) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(stutFX{}.pk); got != 156 {
		t.Errorf("Offsetof(stutFX.pk) = %d, want 156", got)
	}
	if got := unsafe.Sizeof(stutUI{}); got != 32 {
		t.Errorf("Sizeof(stutUI) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(stutUI{}.n); got != 0 {
		t.Errorf("Offsetof(stutUI.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stutUI{}.step); got != 8 {
		t.Errorf("Offsetof(stutUI.step) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(stutUI{}.at); got != 16 {
		t.Errorf("Offsetof(stutUI.at) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(stutUI{}.loud); got != 24 {
		t.Errorf("Offsetof(stutUI.loud) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(stutUI{}.rise); got != 25 {
		t.Errorf("Offsetof(stutUI.rise) = %d, want 25", got)
	}
	if got := unsafe.Sizeof(sub808{}); got != 112 {
		t.Errorf("Sizeof(sub808) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(sub808{}.hold); got != 0 {
		t.Errorf("Offsetof(sub808.hold) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sub808{}.t60); got != 8 {
		t.Errorf("Offsetof(sub808.t60) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sub808{}.drop); got != 16 {
		t.Errorf("Offsetof(sub808.drop) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sub808{}.drive); got != 48 {
		t.Errorf("Offsetof(sub808.drive) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(sub808{}.lean); got != 56 {
		t.Errorf("Offsetof(sub808.lean) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(sub808{}.hard); got != 64 {
		t.Errorf("Offsetof(sub808.hard) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(sub808{}.top); got != 72 {
		t.Errorf("Offsetof(sub808.top) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(sub808{}.knock); got != 80 {
		t.Errorf("Offsetof(sub808.knock) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(sub808{}.tick); got != 88 {
		t.Errorf("Offsetof(sub808.tick) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(sub808{}.rattle); got != 96 {
		t.Errorf("Offsetof(sub808.rattle) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(sub808{}.crush); got != 104 {
		t.Errorf("Offsetof(sub808.crush) = %d, want 104", got)
	}
	if got := unsafe.Sizeof(sung{}); got != 24 {
		t.Errorf("Sizeof(sung) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(sung{}.a); got != 0 {
		t.Errorf("Offsetof(sung.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sung{}.b); got != 8 {
		t.Errorf("Offsetof(sung.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(sung{}.m); got != 16 {
		t.Errorf("Offsetof(sung.m) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(sw{}); got != 32 {
		t.Errorf("Sizeof(sw) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(sw{}.n); got != 0 {
		t.Errorf("Offsetof(sw.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sw{}.on); got != 16 {
		t.Errorf("Offsetof(sw.on) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(sw{}.f); got != 24 {
		t.Errorf("Offsetof(sw.f) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(swing{}); got != 8 {
		t.Errorf("Sizeof(swing) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(swing{}.m); got != 0 {
		t.Errorf("Offsetof(swing.m) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(synP{}); got != 104 {
		t.Errorf("Sizeof(synP) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(synP{}.k); got != 0 {
		t.Errorf("Offsetof(synP.k) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(synUI{}); got != 88 {
		t.Errorf("Sizeof(synUI) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(synUI{}.on); got != 0 {
		t.Errorf("Offsetof(synUI.on) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(synUI{}.card); got != 8 {
		t.Errorf("Offsetof(synUI.card) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(synUI{}.env); got != 16 {
		t.Errorf("Offsetof(synUI.env) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(synUI{}.hear); got != 24 {
		t.Errorf("Offsetof(synUI.hear) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(synUI{}.trk); got != 48 {
		t.Errorf("Offsetof(synUI.trk) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(synUI{}.hearT); got != 56 {
		t.Errorf("Offsetof(synUI.hearT) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(synUI{}.last); got != 64 {
		t.Errorf("Offsetof(synUI.last) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(synUI{}.lastV); got != 72 {
		t.Errorf("Offsetof(synUI.lastV) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(synUI{}.key); got != 80 {
		t.Errorf("Offsetof(synUI.key) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(synVoice{}); got != 64 {
		t.Errorf("Sizeof(synVoice) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(synVoice{}.tab); got != 0 {
		t.Errorf("Offsetof(synVoice.tab) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(synVoice{}.ph); got != 24 {
		t.Errorf("Offsetof(synVoice.ph) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(synVoice{}.inc); got != 32 {
		t.Errorf("Offsetof(synVoice.inc) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(synVoice{}.l); got != 40 {
		t.Errorf("Offsetof(synVoice.l) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(synVoice{}.r); got != 48 {
		t.Errorf("Offsetof(synVoice.r) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(synVoice{}.fm); got != 56 {
		t.Errorf("Offsetof(synVoice.fm) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(synVoice{}.first); got != 57 {
		t.Errorf("Offsetof(synVoice.first) = %d, want 57", got)
	}
	if got := unsafe.Sizeof(synth{}); got != 136 {
		t.Errorf("Sizeof(synth) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(synth{}.v); got != 0 {
		t.Errorf("Offsetof(synth.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(synth{}.det); got != 8 {
		t.Errorf("Offsetof(synth.det) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(synth{}.wide); got != 16 {
		t.Errorf("Offsetof(synth.wide) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(synth{}.att); got != 24 {
		t.Errorf("Offsetof(synth.att) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(synth{}.rel); got != 32 {
		t.Errorf("Offsetof(synth.rel) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(synth{}.lo); got != 40 {
		t.Errorf("Offsetof(synth.lo) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(synth{}.hi); got != 48 {
		t.Errorf("Offsetof(synth.hi) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(synth{}.dec); got != 56 {
		t.Errorf("Offsetof(synth.dec) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(synth{}.q); got != 64 {
		t.Errorf("Offsetof(synth.q) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(synth{}.pw); got != 72 {
		t.Errorf("Offsetof(synth.pw) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(synth{}.oct); got != 80 {
		t.Errorf("Offsetof(synth.oct) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(synth{}.sub); got != 88 {
		t.Errorf("Offsetof(synth.sub) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(synth{}.vib); got != 96 {
		t.Errorf("Offsetof(synth.vib) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(synth{}.sway); got != 104 {
		t.Errorf("Offsetof(synth.sway) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(synth{}.thin); got != 112 {
		t.Errorf("Offsetof(synth.thin) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(synth{}.wet); got != 120 {
		t.Errorf("Offsetof(synth.wet) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(synth{}.tail); got != 128 {
		t.Errorf("Offsetof(synth.tail) = %d, want 128", got)
	}
	if got := unsafe.Sizeof(t4max{}); got != 24 {
		t.Errorf("Sizeof(t4max) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(t4max{}.a); got != 8 {
		t.Errorf("Offsetof(t4max.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(t4max{}.e); got != 16 {
		t.Errorf("Offsetof(t4max.e) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(take{}); got != 48 {
		t.Errorf("Sizeof(take) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(take{}.ns); got != 0 {
		t.Errorf("Offsetof(take.ns) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(take{}.cs); got != 24 {
		t.Errorf("Offsetof(take.cs) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(takeHead{}); got != 64 {
		t.Errorf("Sizeof(takeHead) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(takeHead{}.Song); got != 0 {
		t.Errorf("Offsetof(takeHead.Song) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(takeHead{}.Path); got != 16 {
		t.Errorf("Offsetof(takeHead.Path) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(takeHead{}.Track); got != 32 {
		t.Errorf("Offsetof(takeHead.Track) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(takeHead{}.At); got != 48 {
		t.Errorf("Offsetof(takeHead.At) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(takeHead{}.BPM); got != 56 {
		t.Errorf("Offsetof(takeHead.BPM) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(takeKeep{}); got != 48 {
		t.Errorf("Sizeof(takeKeep) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.f); got != 0 {
		t.Errorf("Offsetof(takeKeep.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.c); got != 8 {
		t.Errorf("Offsetof(takeKeep.c) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.st); got != 16 {
		t.Errorf("Offsetof(takeKeep.st) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.n); got != 24 {
		t.Errorf("Offsetof(takeKeep.n) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.at); got != 32 {
		t.Errorf("Offsetof(takeKeep.at) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(takeKeep{}.stale); got != 40 {
		t.Errorf("Offsetof(takeKeep.stale) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(tapeX{}); got != 1808 {
		t.Errorf("Sizeof(tapeX) = %d, want 1808", got)
	}
	if got := unsafe.Offsetof(tapeX{}.os); got != 0 {
		t.Errorf("Offsetof(tapeX.os) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(tapeX{}.pre); got != 1536 {
		t.Errorf("Offsetof(tapeX.pre) = %d, want 1536", got)
	}
	if got := unsafe.Offsetof(tapeX{}.pos); got != 1616 {
		t.Errorf("Offsetof(tapeX.pos) = %d, want 1616", got)
	}
	if got := unsafe.Offsetof(tapeX{}.ph); got != 1696 {
		t.Errorf("Offsetof(tapeX.ph) = %d, want 1696", got)
	}
	if got := unsafe.Offsetof(tapeX{}.top); got != 1704 {
		t.Errorf("Offsetof(tapeX.top) = %d, want 1704", got)
	}
	if got := unsafe.Sizeof(target{}); got != 32 {
		t.Errorf("Sizeof(target) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(target{}.id); got != 0 {
		t.Errorf("Offsetof(target.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(target{}.name); got != 16 {
		t.Errorf("Offsetof(target.name) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(theme{}); got != 72 {
		t.Errorf("Sizeof(theme) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(theme{}.id); got != 0 {
		t.Errorf("Offsetof(theme.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(theme{}.name); got != 16 {
		t.Errorf("Offsetof(theme.name) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(theme{}.light); got != 32 {
		t.Errorf("Offsetof(theme.light) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(theme{}.hue); got != 40 {
		t.Errorf("Offsetof(theme.hue) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(theme{}.sat); got != 48 {
		t.Errorf("Offsetof(theme.sat) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(theme{}.deep); got != 56 {
		t.Errorf("Offsetof(theme.deep) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(theme{}.acc); got != 64 {
		t.Errorf("Offsetof(theme.acc) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(tide{}); got != 296 {
		t.Errorf("Sizeof(tide) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(tide{}.mid); got != 256 {
		t.Errorf("Offsetof(tide.mid) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(tide{}.away); got != 264 {
		t.Errorf("Offsetof(tide.away) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(tide{}.since); got != 272 {
		t.Errorf("Offsetof(tide.since) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(tide{}.low); got != 280 {
		t.Errorf("Offsetof(tide.low) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(tide{}.high); got != 288 {
		t.Errorf("Offsetof(tide.high) = %d, want 288", got)
	}
	if got := unsafe.Sizeof(touchUI{}); got != 296 {
		t.Errorf("Sizeof(touchUI) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(touchUI{}.pickTold); got != 0 {
		t.Errorf("Offsetof(touchUI.pickTold) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(touchUI{}.fs); got != 8 {
		t.Errorf("Offsetof(touchUI.fs) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(touchUI{}.steps); got != 32 {
		t.Errorf("Offsetof(touchUI.steps) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(touchUI{}.zones); got != 56 {
		t.Errorf("Offsetof(touchUI.zones) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(touchUI{}.lifts); got != 80 {
		t.Errorf("Offsetof(touchUI.lifts) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(touchUI{}.car); got != 104 {
		t.Errorf("Offsetof(touchUI.car) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(touchUI{}.flX); got != 184 {
		t.Errorf("Offsetof(touchUI.flX) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(touchUI{}.flY); got != 192 {
		t.Errorf("Offsetof(touchUI.flY) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(touchUI{}.vx); got != 200 {
		t.Errorf("Offsetof(touchUI.vx) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(touchUI{}.vy); got != 208 {
		t.Errorf("Offsetof(touchUI.vy) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(touchUI{}.tapT); got != 216 {
		t.Errorf("Offsetof(touchUI.tapT) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(touchUI{}.tapX); got != 224 {
		t.Errorf("Offsetof(touchUI.tapX) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(touchUI{}.tapY); got != 232 {
		t.Errorf("Offsetof(touchUI.tapY) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(touchUI{}.gap); got != 240 {
		t.Errorf("Offsetof(touchUI.gap) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(touchUI{}.cx); got != 248 {
		t.Errorf("Offsetof(touchUI.cx) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(touchUI{}.wide); got != 256 {
		t.Errorf("Offsetof(touchUI.wide) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(touchUI{}.high); got != 264 {
		t.Errorf("Offsetof(touchUI.high) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(touchUI{}.buzz); got != 272 {
		t.Errorf("Offsetof(touchUI.buzz) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(touchUI{}.seen); got != 280 {
		t.Errorf("Offsetof(touchUI.seen) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(touchUI{}.later); got != 288 {
		t.Errorf("Offsetof(touchUI.later) = %d, want 288", got)
	}
	if got := unsafe.Sizeof(trackJob{}); got != 160 {
		t.Errorf("Sizeof(trackJob) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(trackJob{}.e); got != 0 {
		t.Errorf("Offsetof(trackJob.e) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(trackJob{}.n); got != 8 {
		t.Errorf("Offsetof(trackJob.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(trackJob{}.maxT); got != 16 {
		t.Errorf("Offsetof(trackJob.maxT) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(trackJob{}.tm); got != 24 {
		t.Errorf("Offsetof(trackJob.tm) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(trackJob{}.run); got != 32 {
		t.Errorf("Offsetof(trackJob.run) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(trackJob{}.solo); got != 33 {
		t.Errorf("Offsetof(trackJob.solo) = %d, want 33", got)
	}
	if got := unsafe.Offsetof(trackJob{}.bsolo); got != 34 {
		t.Errorf("Offsetof(trackJob.bsolo) = %d, want 34", got)
	}
	if got := unsafe.Offsetof(trackJob{}.c); got != 40 {
		t.Errorf("Offsetof(trackJob.c) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(trackJob{}.mon); got != 152 {
		t.Errorf("Offsetof(trackJob.mon) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(trackRT{}); got != 8384 {
		t.Errorf("Sizeof(trackRT) = %d, want 8384", got)
	}
	if got := unsafe.Offsetof(trackRT{}.idle); got != 0 {
		t.Errorf("Offsetof(trackRT.idle) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(trackRT{}.bentBy); got != 8 {
		t.Errorf("Offsetof(trackRT.bentBy) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(trackRT{}.hand); got != 16 {
		t.Errorf("Offsetof(trackRT.hand) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(trackRT{}.quick); got != 24 {
		t.Errorf("Offsetof(trackRT.quick) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(trackRT{}.heard); got != 32 {
		t.Errorf("Offsetof(trackRT.heard) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(trackRT{}.lev); got != 40 {
		t.Errorf("Offsetof(trackRT.lev) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(trackRT{}.moves); got != 48 {
		t.Errorf("Offsetof(trackRT.moves) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(trackRT{}.mixWas); got != 72 {
		t.Errorf("Offsetof(trackRT.mixWas) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(trackRT{}.mixOn); got != 80 {
		t.Errorf("Offsetof(trackRT.mixOn) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(trackRT{}.l); got != 88 {
		t.Errorf("Offsetof(trackRT.l) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(trackRT{}.r); got != 112 {
		t.Errorf("Offsetof(trackRT.r) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(trackRT{}.sl); got != 136 {
		t.Errorf("Offsetof(trackRT.sl) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(trackRT{}.sr); got != 160 {
		t.Errorf("Offsetof(trackRT.sr) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(trackRT{}.kl); got != 184 {
		t.Errorf("Offsetof(trackRT.kl) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(trackRT{}.kr); got != 208 {
		t.Errorf("Offsetof(trackRT.kr) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(trackRT{}.kd); got != 232 {
		t.Errorf("Offsetof(trackRT.kd) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(trackRT{}.key); got != 248 {
		t.Errorf("Offsetof(trackRT.key) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(trackRT{}.duck); got != 256 {
		t.Errorf("Offsetof(trackRT.duck) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(trackRT{}.tl); got != 7936 {
		t.Errorf("Offsetof(trackRT.tl) = %d, want 7936", got)
	}
	if got := unsafe.Offsetof(trackRT{}.tr); got != 7960 {
		t.Errorf("Offsetof(trackRT.tr) = %d, want 7960", got)
	}
	if got := unsafe.Offsetof(trackRT{}.dl); got != 7984 {
		t.Errorf("Offsetof(trackRT.dl) = %d, want 7984", got)
	}
	if got := unsafe.Offsetof(trackRT{}.dr); got != 8008 {
		t.Errorf("Offsetof(trackRT.dr) = %d, want 8008", got)
	}
	if got := unsafe.Offsetof(trackRT{}.pl); got != 8032 {
		t.Errorf("Offsetof(trackRT.pl) = %d, want 8032", got)
	}
	if got := unsafe.Offsetof(trackRT{}.pr); got != 8056 {
		t.Errorf("Offsetof(trackRT.pr) = %d, want 8056", got)
	}
	if got := unsafe.Offsetof(trackRT{}.ol); got != 8080 {
		t.Errorf("Offsetof(trackRT.ol) = %d, want 8080", got)
	}
	if got := unsafe.Offsetof(trackRT{}.or); got != 8104 {
		t.Errorf("Offsetof(trackRT.or) = %d, want 8104", got)
	}
	if got := unsafe.Offsetof(trackRT{}.bend); got != 8128 {
		t.Errorf("Offsetof(trackRT.bend) = %d, want 8128", got)
	}
	if got := unsafe.Offsetof(trackRT{}.side); got != 8136 {
		t.Errorf("Offsetof(trackRT.side) = %d, want 8136", got)
	}
	if got := unsafe.Offsetof(trackRT{}.ab); got != 8144 {
		t.Errorf("Offsetof(trackRT.ab) = %d, want 8144", got)
	}
	if got := unsafe.Offsetof(trackRT{}.abOn); got != 8152 {
		t.Errorf("Offsetof(trackRT.abOn) = %d, want 8152", got)
	}
	if got := unsafe.Offsetof(trackRT{}.abA); got != 8160 {
		t.Errorf("Offsetof(trackRT.abA) = %d, want 8160", got)
	}
	if got := unsafe.Offsetof(trackRT{}.abB); got != 8176 {
		t.Errorf("Offsetof(trackRT.abB) = %d, want 8176", got)
	}
	if got := unsafe.Offsetof(trackRT{}.pd); got != 8192 {
		t.Errorf("Offsetof(trackRT.pd) = %d, want 8192", got)
	}
	if got := unsafe.Offsetof(trackRT{}.nd); got != 8208 {
		t.Errorf("Offsetof(trackRT.nd) = %d, want 8208", got)
	}
	if got := unsafe.Offsetof(trackRT{}.to); got != 8224 {
		t.Errorf("Offsetof(trackRT.to) = %d, want 8224", got)
	}
	if got := unsafe.Offsetof(trackRT{}.in); got != 8232 {
		t.Errorf("Offsetof(trackRT.in) = %d, want 8232", got)
	}
	if got := unsafe.Offsetof(trackRT{}.inWas); got != 8240 {
		t.Errorf("Offsetof(trackRT.inWas) = %d, want 8240", got)
	}
	if got := unsafe.Offsetof(trackRT{}.dry); got != 8248 {
		t.Errorf("Offsetof(trackRT.dry) = %d, want 8248", got)
	}
	if got := unsafe.Offsetof(trackRT{}.d); got != 8256 {
		t.Errorf("Offsetof(trackRT.d) = %d, want 8256", got)
	}
	if got := unsafe.Offsetof(trackRT{}.gl); got != 8272 {
		t.Errorf("Offsetof(trackRT.gl) = %d, want 8272", got)
	}
	if got := unsafe.Offsetof(trackRT{}.gr); got != 8280 {
		t.Errorf("Offsetof(trackRT.gr) = %d, want 8280", got)
	}
	if got := unsafe.Offsetof(trackRT{}.pkL); got != 8288 {
		t.Errorf("Offsetof(trackRT.pkL) = %d, want 8288", got)
	}
	if got := unsafe.Offsetof(trackRT{}.pkR); got != 8296 {
		t.Errorf("Offsetof(trackRT.pkR) = %d, want 8296", got)
	}
	if got := unsafe.Offsetof(trackRT{}.rmsv); got != 8304 {
		t.Errorf("Offsetof(trackRT.rmsv) = %d, want 8304", got)
	}
	if got := unsafe.Offsetof(trackRT{}.sg); got != 8312 {
		t.Errorf("Offsetof(trackRT.sg) = %d, want 8312", got)
	}
	if got := unsafe.Offsetof(trackRT{}.lat); got != 8320 {
		t.Errorf("Offsetof(trackRT.lat) = %d, want 8320", got)
	}
	if got := unsafe.Offsetof(trackRT{}.quiet); got != 8328 {
		t.Errorf("Offsetof(trackRT.quiet) = %d, want 8328", got)
	}
	if got := unsafe.Offsetof(trackRT{}.none); got != 8336 {
		t.Errorf("Offsetof(trackRT.none) = %d, want 8336", got)
	}
	if got := unsafe.Offsetof(trackRT{}.fxmix); got != 8344 {
		t.Errorf("Offsetof(trackRT.fxmix) = %d, want 8344", got)
	}
	if got := unsafe.Offsetof(trackRT{}.hold); got != 8352 {
		t.Errorf("Offsetof(trackRT.hold) = %d, want 8352", got)
	}
	if got := unsafe.Offsetof(trackRT{}.holdT); got != 8360 {
		t.Errorf("Offsetof(trackRT.holdT) = %d, want 8360", got)
	}
	if got := unsafe.Offsetof(trackRT{}.lufs); got != 8368 {
		t.Errorf("Offsetof(trackRT.lufs) = %d, want 8368", got)
	}
	if got := unsafe.Offsetof(trackRT{}.inst); got != 8376 {
		t.Errorf("Offsetof(trackRT.inst) = %d, want 8376", got)
	}
	if got := unsafe.Sizeof(tracker{}); got != 8384 {
		t.Errorf("Sizeof(tracker) = %d, want 8384", got)
	}
	if got := unsafe.Offsetof(tracker{}.lp); got != 0 {
		t.Errorf("Offsetof(tracker.lp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(tracker{}.bqf); got != 32 {
		t.Errorf("Offsetof(tracker.bqf) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(tracker{}.buf); got != 136 {
		t.Errorf("Offsetof(tracker.buf) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(tracker{}.n); got != 8328 {
		t.Errorf("Offsetof(tracker.n) = %d, want 8328", got)
	}
	if got := unsafe.Offsetof(tracker{}.dec); got != 8336 {
		t.Errorf("Offsetof(tracker.dec) = %d, want 8336", got)
	}
	if got := unsafe.Offsetof(tracker{}.period); got != 8344 {
		t.Errorf("Offsetof(tracker.period) = %d, want 8344", got)
	}
	if got := unsafe.Offsetof(tracker{}.conf); got != 8352 {
		t.Errorf("Offsetof(tracker.conf) = %d, want 8352", got)
	}
	if got := unsafe.Offsetof(tracker{}.last); got != 8360 {
		t.Errorf("Offsetof(tracker.last) = %d, want 8360", got)
	}
	if got := unsafe.Offsetof(tracker{}.fmin); got != 8368 {
		t.Errorf("Offsetof(tracker.fmin) = %d, want 8368", got)
	}
	if got := unsafe.Offsetof(tracker{}.fmax); got != 8376 {
		t.Errorf("Offsetof(tracker.fmax) = %d, want 8376", got)
	}
	if got := unsafe.Sizeof(transient{}); got != 32 {
		t.Errorf("Sizeof(transient) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(transient{}.f); got != 0 {
		t.Errorf("Offsetof(transient.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(transient{}.s); got != 8 {
		t.Errorf("Offsetof(transient.s) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(transient{}.h); got != 16 {
		t.Errorf("Offsetof(transient.h) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(transient{}.sl); got != 24 {
		t.Errorf("Offsetof(transient.sl) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(tremX{}); got != 8 {
		t.Errorf("Sizeof(tremX) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(tremX{}.ph); got != 0 {
		t.Errorf("Offsetof(tremX.ph) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(tune{}); got != 256 {
		t.Errorf("Sizeof(tune) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(tune{}.v); got != 0 {
		t.Errorf("Offsetof(tune.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(tune{}.cur); got != 8 {
		t.Errorf("Offsetof(tune.cur) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(tune{}.quiet); got != 16 {
		t.Errorf("Offsetof(tune.quiet) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(tune{}.g); got != 24 {
		t.Errorf("Offsetof(tune.g) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(tune{}.out); got != 144 {
		t.Errorf("Offsetof(tune.out) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(tune{}.in); got != 152 {
		t.Errorf("Offsetof(tune.in) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(tune{}.ph); got != 160 {
		t.Errorf("Offsetof(tune.ph) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(tune{}.dl); got != 168 {
		t.Errorf("Offsetof(tune.dl) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(tune{}.held); got != 184 {
		t.Errorf("Offsetof(tune.held) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(tune{}.sm); got != 192 {
		t.Errorf("Offsetof(tune.sm) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(tune{}.far); got != 224 {
		t.Errorf("Offsetof(tune.far) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(tune{}.mon); got != 248 {
		t.Errorf("Offsetof(tune.mon) = %d, want 248", got)
	}
	if got := unsafe.Sizeof(turned{}); got != 24 {
		t.Errorf("Sizeof(turned) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(turned{}.o); got != 16 {
		t.Errorf("Offsetof(turned.o) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(twoCap{}); got != 32 {
		t.Errorf("Sizeof(twoCap) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(twoCap{}.g1); got != 0 {
		t.Errorf("Offsetof(twoCap.g1) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(twoCap{}.g2); got != 8 {
		t.Errorf("Offsetof(twoCap.g2) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(twoCap{}.gs); got != 16 {
		t.Errorf("Offsetof(twoCap.gs) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(twoCap{}.ms); got != 24 {
		t.Errorf("Offsetof(twoCap.ms) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(twoWays{}); got != 40 {
		t.Errorf("Sizeof(twoWays) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(twoWays{}.clean); got != 0 {
		t.Errorf("Offsetof(twoWays.clean) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(twoWays{}.quick); got != 16 {
		t.Errorf("Offsetof(twoWays.quick) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(twoWays{}.mon); got != 32 {
		t.Errorf("Offsetof(twoWays.mon) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(twoway{}); got != 136 {
		t.Errorf("Sizeof(twoway) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(updState{}); got != 96 {
		t.Errorf("Sizeof(updState) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(updState{}.got); got != 0 {
		t.Errorf("Offsetof(updState.got) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(updState{}.asked); got != 8 {
		t.Errorf("Offsetof(updState.asked) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(updState{}.asking); got != 32 {
		t.Errorf("Offsetof(updState.asking) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(updState{}.web); got != 33 {
		t.Errorf("Offsetof(updState.web) = %d, want 33", got)
	}
	if got := unsafe.Offsetof(updState{}.shown); got != 34 {
		t.Errorf("Offsetof(updState.shown) = %d, want 34", got)
	}
	if got := unsafe.Offsetof(updState{}.told); got != 35 {
		t.Errorf("Offsetof(updState.told) = %d, want 35", got)
	}
	if got := unsafe.Offsetof(updState{}.file); got != 40 {
		t.Errorf("Offsetof(updState.file) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(updState{}.ready); got != 64 {
		t.Errorf("Offsetof(updState.ready) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(updState{}.fetch); got != 65 {
		t.Errorf("Offsetof(updState.fetch) = %d, want 65", got)
	}
	if got := unsafe.Offsetof(updState{}.failed); got != 66 {
		t.Errorf("Offsetof(updState.failed) = %d, want 66", got)
	}
	if got := unsafe.Offsetof(updState{}.looked); got != 72 {
		t.Errorf("Offsetof(updState.looked) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(userKit{}); got != 56 {
		t.Errorf("Sizeof(userKit) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(userKit{}.name); got != 0 {
		t.Errorf("Offsetof(userKit.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(userKit{}.dir); got != 16 {
		t.Errorf("Offsetof(userKit.dir) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(userKit{}.items); got != 32 {
		t.Errorf("Offsetof(userKit.items) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(varimu{}); got != 144 {
		t.Errorf("Sizeof(varimu) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(varimu{}.slow); got != 136 {
		t.Errorf("Offsetof(varimu.slow) = %d, want 136", got)
	}
	if got := unsafe.Sizeof(vbook{}); got != 88 {
		t.Errorf("Sizeof(vbook) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(vbook{}.dims); got != 0 {
		t.Errorf("Offsetof(vbook.dims) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vbook{}.n); got != 8 {
		t.Errorf("Offsetof(vbook.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vbook{}.fast); got != 16 {
		t.Errorf("Offsetof(vbook.fast) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vbook{}.tree); got != 40 {
		t.Errorf("Offsetof(vbook.tree) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(vbook{}.vec); got != 64 {
		t.Errorf("Offsetof(vbook.vec) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(vc{}); got != 32 {
		t.Errorf("Sizeof(vc) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vc{}.o); got != 0 {
		t.Errorf("Offsetof(vc.o) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vc{}.a); got != 8 {
		t.Errorf("Offsetof(vc.a) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vc{}.l); got != 16 {
		t.Errorf("Offsetof(vc.l) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vc{}.r); got != 24 {
		t.Errorf("Offsetof(vc.r) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(vcEst{}); got != 48 {
		t.Errorf("Sizeof(vcEst) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(vcEst{}.c); got != 0 {
		t.Errorf("Offsetof(vcEst.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vcEst{}.per); got != 8 {
		t.Errorf("Offsetof(vcEst.per) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vcEst{}.conf); got != 16 {
		t.Errorf("Offsetof(vcEst.conf) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vcEst{}.ratio); got != 24 {
		t.Errorf("Offsetof(vcEst.ratio) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(vcGlide{}); got != 40 {
		t.Errorf("Sizeof(vcGlide) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(vcGlide{}.r); got != 0 {
		t.Errorf("Offsetof(vcGlide.r) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vcGlide{}.old); got != 8 {
		t.Errorf("Offsetof(vcGlide.old) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vcGlide{}.fade); got != 16 {
		t.Errorf("Offsetof(vcGlide.fade) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vcGlide{}.n); got != 24 {
		t.Errorf("Offsetof(vcGlide.n) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vcGlide{}.on); got != 32 {
		t.Errorf("Offsetof(vcGlide.on) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(vcGrain{}); got != 48 {
		t.Errorf("Sizeof(vcGrain) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.on); got != 0 {
		t.Errorf("Offsetof(vcGrain.on) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.at); got != 8 {
		t.Errorf("Offsetof(vcGrain.at) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.src); got != 16 {
		t.Errorf("Offsetof(vcGrain.src) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.l); got != 24 {
		t.Errorf("Offsetof(vcGrain.l) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.r); got != 32 {
		t.Errorf("Offsetof(vcGrain.r) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vcGrain{}.rate); got != 40 {
		t.Errorf("Offsetof(vcGrain.rate) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(vcMark{}); got != 16 {
		t.Errorf("Sizeof(vcMark) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vcMark{}.t); got != 0 {
		t.Errorf("Offsetof(vcMark.t) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vcMark{}.per); got != 8 {
		t.Errorf("Offsetof(vcMark.per) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(vcOut{}); got != 408 {
		t.Errorf("Sizeof(vcOut) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(vcOut{}.u); got != 0 {
		t.Errorf("Offsetof(vcOut.u) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vcOut{}.sp); got != 8 {
		t.Errorf("Offsetof(vcOut.sp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vcOut{}.next); got != 16 {
		t.Errorf("Offsetof(vcOut.next) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vcOut{}.g); got != 24 {
		t.Errorf("Offsetof(vcOut.g) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(version{}); got != 168 {
		t.Errorf("Sizeof(version) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(version{}.N); got != 0 {
		t.Errorf("Offsetof(version.N) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(version{}.At); got != 8 {
		t.Errorf("Offsetof(version.At) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(version{}.Note); got != 32 {
		t.Errorf("Offsetof(version.Note) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(version{}.What); got != 48 {
		t.Errorf("Offsetof(version.What) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(version{}.Auto); got != 64 {
		t.Errorf("Offsetof(version.Auto) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(version{}.P); got != 88 {
		t.Errorf("Offsetof(version.P) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(version{}.use); got != 112 {
		t.Errorf("Offsetof(version.use) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(version{}.size); got != 136 {
		t.Errorf("Offsetof(version.size) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(version{}.put); got != 144 {
		t.Errorf("Offsetof(version.put) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(version{}.putNote); got != 152 {
		t.Errorf("Offsetof(version.putNote) = %d, want 152", got)
	}
	if got := unsafe.Sizeof(vfloor{}); got != 1536 {
		t.Errorf("Sizeof(vfloor) = %d, want 1536", got)
	}
	if got := unsafe.Offsetof(vfloor{}.part); got != 0 {
		t.Errorf("Offsetof(vfloor.part) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vfloor{}.dims); got != 24 {
		t.Errorf("Offsetof(vfloor.dims) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vfloor{}.sub); got != 152 {
		t.Errorf("Offsetof(vfloor.sub) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(vfloor{}.master); got != 280 {
		t.Errorf("Offsetof(vfloor.master) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(vfloor{}.books); got != 408 {
		t.Errorf("Offsetof(vfloor.books) = %d, want 408", got)
	}
	if got := unsafe.Offsetof(vfloor{}.mul); got != 1432 {
		t.Errorf("Offsetof(vfloor.mul) = %d, want 1432", got)
	}
	if got := unsafe.Offsetof(vfloor{}.x); got != 1440 {
		t.Errorf("Offsetof(vfloor.x) = %d, want 1440", got)
	}
	if got := unsafe.Offsetof(vfloor{}.order); got != 1464 {
		t.Errorf("Offsetof(vfloor.order) = %d, want 1464", got)
	}
	if got := unsafe.Offsetof(vfloor{}.lo); got != 1488 {
		t.Errorf("Offsetof(vfloor.lo) = %d, want 1488", got)
	}
	if got := unsafe.Offsetof(vfloor{}.hi); got != 1512 {
		t.Errorf("Offsetof(vfloor.hi) = %d, want 1512", got)
	}
	if got := unsafe.Sizeof(vibeX{}); got != 360 {
		t.Errorf("Sizeof(vibeX) = %d, want 360", got)
	}
	if got := unsafe.Offsetof(vibeX{}.ph); got != 0 {
		t.Errorf("Offsetof(vibeX.ph) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vibeX{}.hp); got != 8 {
		t.Errorf("Offsetof(vibeX.hp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vibeX{}.a); got != 112 {
		t.Errorf("Offsetof(vibeX.a) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(vibeX{}.b); got != 216 {
		t.Errorf("Offsetof(vibeX.b) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(vibeX{}.d); got != 320 {
		t.Errorf("Offsetof(vibeX.d) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(vibeX{}.t); got != 336 {
		t.Errorf("Offsetof(vibeX.t) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(vibeX{}.started); got != 352 {
		t.Errorf("Offsetof(vibeX.started) = %d, want 352", got)
	}
	if got := unsafe.Sizeof(vidGrid{}); got != 80 {
		t.Errorf("Sizeof(vidGrid) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.x); got != 0 {
		t.Errorf("Offsetof(vidGrid.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.y); got != 8 {
		t.Errorf("Offsetof(vidGrid.y) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.w); got != 16 {
		t.Errorf("Offsetof(vidGrid.w) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.h); got != 24 {
		t.Errorf("Offsetof(vidGrid.h) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.was); got != 32 {
		t.Errorf("Offsetof(vidGrid.was) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vidGrid{}.now); got != 56 {
		t.Errorf("Offsetof(vidGrid.now) = %d, want 56", got)
	}
	if got := unsafe.Sizeof(vidPic{}); got != 240 {
		t.Errorf("Sizeof(vidPic) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(vidPic{}.W); got != 0 {
		t.Errorf("Offsetof(vidPic.W) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vidPic{}.H); got != 8 {
		t.Errorf("Offsetof(vidPic.H) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vidPic{}.px); got != 16 {
		t.Errorf("Offsetof(vidPic.px) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vidPic{}.set); got != 24 {
		t.Errorf("Offsetof(vidPic.set) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vidPic{}.base); got != 48 {
		t.Errorf("Offsetof(vidPic.base) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(vidPic{}.pix); got != 72 {
		t.Errorf("Offsetof(vidPic.pix) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(vidPic{}.hit); got != 96 {
		t.Errorf("Offsetof(vidPic.hit) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(vidPic{}.lite); got != 100 {
		t.Errorf("Offsetof(vidPic.lite) = %d, want 100", got)
	}
	if got := unsafe.Offsetof(vidPic{}.move); got != 104 {
		t.Errorf("Offsetof(vidPic.move) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(vidPic{}.line); got != 112 {
		t.Errorf("Offsetof(vidPic.line) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(vidPic{}.dur); got != 120 {
		t.Errorf("Offsetof(vidPic.dur) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(vidPic{}.ring); got != 128 {
		t.Errorf("Offsetof(vidPic.ring) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(vidPic{}.smooth); got != 152 {
		t.Errorf("Offsetof(vidPic.smooth) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(vidPic{}.touched); got != 176 {
		t.Errorf("Offsetof(vidPic.touched) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(vidPic{}.bw); got != 200 {
		t.Errorf("Offsetof(vidPic.bw) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(vidPic{}.bars); got != 208 {
		t.Errorf("Offsetof(vidPic.bars) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(vidPic{}.tall); got != 216 {
		t.Errorf("Offsetof(vidPic.tall) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(vidPic{}.barW); got != 224 {
		t.Errorf("Offsetof(vidPic.barW) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(vidPic{}.barGo); got != 232 {
		t.Errorf("Offsetof(vidPic.barGo) = %d, want 232", got)
	}
	if got := unsafe.Sizeof(vidSee{}); got != 56 {
		t.Errorf("Sizeof(vidSee) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(vidSee{}.key); got != 0 {
		t.Errorf("Offsetof(vidSee.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vidSee{}.im); got != 16 {
		t.Errorf("Offsetof(vidSee.im) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vidSee{}.own); got != 24 {
		t.Errorf("Offsetof(vidSee.own) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vidSee{}.v); got != 32 {
		t.Errorf("Offsetof(vidSee.v) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vidSee{}.at); got != 40 {
		t.Errorf("Offsetof(vidSee.at) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(vidSee{}.q); got != 48 {
		t.Errorf("Offsetof(vidSee.q) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(vidSet{}); got != 24 {
		t.Errorf("Sizeof(vidSet) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vidSet{}.shape); got != 0 {
		t.Errorf("Offsetof(vidSet.shape) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vidSet{}.look); got != 8 {
		t.Errorf("Offsetof(vidSet.look) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vidSet{}.col); got != 16 {
		t.Errorf("Offsetof(vidSet.col) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(vintLim{}); got != 640 {
		t.Errorf("Sizeof(vintLim) = %d, want 640", got)
	}
	if got := unsafe.Offsetof(vintLim{}.mx); got != 0 {
		t.Errorf("Offsetof(vintLim.mx) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vintLim{}.d); got != 72 {
		t.Errorf("Offsetof(vintLim.d) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(vintLim{}.g); got != 88 {
		t.Errorf("Offsetof(vintLim.g) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(vintLim{}.sm); got != 96 {
		t.Errorf("Offsetof(vintLim.sm) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(vintLim{}.sum); got != 608 {
		t.Errorf("Offsetof(vintLim.sum) = %d, want 608", got)
	}
	if got := unsafe.Offsetof(vintLim{}.k); got != 616 {
		t.Errorf("Offsetof(vintLim.k) = %d, want 616", got)
	}
	if got := unsafe.Offsetof(vintLim{}.gr); got != 624 {
		t.Errorf("Offsetof(vintLim.gr) = %d, want 624", got)
	}
	if got := unsafe.Offsetof(vintLim{}.primed); got != 632 {
		t.Errorf("Offsetof(vintLim.primed) = %d, want 632", got)
	}
	if got := unsafe.Sizeof(vmap{}); got != 328 {
		t.Errorf("Sizeof(vmap) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(vmap{}.mag); got != 0 {
		t.Errorf("Offsetof(vmap.mag) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vmap{}.ang); got != 24 {
		t.Errorf("Offsetof(vmap.ang) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vmap{}.mux); got != 48 {
		t.Errorf("Offsetof(vmap.mux) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(vmap{}.fl); got != 72 {
		t.Errorf("Offsetof(vmap.fl) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(vmap{}.res); got != 200 {
		t.Errorf("Offsetof(vmap.res) = %d, want 200", got)
	}
	if got := unsafe.Sizeof(vmdct{}); got != 128 {
		t.Errorf("Sizeof(vmdct) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(vmdct{}.n); got != 0 {
		t.Errorf("Offsetof(vmdct.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vmdct{}.tw); got != 8 {
		t.Errorf("Offsetof(vmdct.tw) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vmdct{}.fft); got != 32 {
		t.Errorf("Offsetof(vmdct.fft) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vmdct{}.z); got != 56 {
		t.Errorf("Offsetof(vmdct.z) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(vmdct{}.u); got != 80 {
		t.Errorf("Offsetof(vmdct.u) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(vmdct{}.rev); got != 104 {
		t.Errorf("Offsetof(vmdct.rev) = %d, want 104", got)
	}
	if got := unsafe.Sizeof(vocoder{}); got != 7792 {
		t.Errorf("Sizeof(vocoder) = %d, want 7792", got)
	}
	if got := unsafe.Offsetof(vocoder{}.a); got != 0 {
		t.Errorf("Offsetof(vocoder.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vocoder{}.b); got != 3744 {
		t.Errorf("Offsetof(vocoder.b) = %d, want 3744", got)
	}
	if got := unsafe.Offsetof(vocoder{}.env); got != 7488 {
		t.Errorf("Offsetof(vocoder.env) = %d, want 7488", got)
	}
	if got := unsafe.Offsetof(vocoder{}.ph); got != 7632 {
		t.Errorf("Offsetof(vocoder.ph) = %d, want 7632", got)
	}
	if got := unsafe.Offsetof(vocoder{}.hs); got != 7680 {
		t.Errorf("Offsetof(vocoder.hs) = %d, want 7680", got)
	}
	if got := unsafe.Offsetof(vocoder{}.rnd); got != 7784 {
		t.Errorf("Offsetof(vocoder.rnd) = %d, want 7784", got)
	}
	if got := unsafe.Sizeof(voicefx{}); got != 40 {
		t.Errorf("Sizeof(voicefx) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(voicefx{}.v); got != 0 {
		t.Errorf("Offsetof(voicefx.v) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voicefx{}.dl); got != 8 {
		t.Errorf("Offsetof(voicefx.dl) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(voicefx{}.mode); got != 24 {
		t.Errorf("Offsetof(voicefx.mode) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(voicefx{}.held); got != 32 {
		t.Errorf("Offsetof(voicefx.held) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(voicer{}); got != 86608 {
		t.Errorf("Sizeof(voicer) = %d, want 86608", got)
	}
	if got := unsafe.Offsetof(voicer{}.x); got != 0 {
		t.Errorf("Offsetof(voicer.x) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voicer{}.n); got != 65600 {
		t.Errorf("Offsetof(voicer.n) = %d, want 65600", got)
	}
	if got := unsafe.Offsetof(voicer{}.yin); got != 65608 {
		t.Errorf("Offsetof(voicer.yin) = %d, want 65608", got)
	}
	if got := unsafe.Offsetof(voicer{}.est); got != 74088 {
		t.Errorf("Offsetof(voicer.est) = %d, want 74088", got)
	}
	if got := unsafe.Offsetof(voicer{}.ne); got != 77160 {
		t.Errorf("Offsetof(voicer.ne) = %d, want 77160", got)
	}
	if got := unsafe.Offsetof(voicer{}.mk); got != 77168 {
		t.Errorf("Offsetof(voicer.mk) = %d, want 77168", got)
	}
	if got := unsafe.Offsetof(voicer{}.nm); got != 85360 {
		t.Errorf("Offsetof(voicer.nm) = %d, want 85360", got)
	}
	if got := unsafe.Offsetof(voicer{}.out); got != 85368 {
		t.Errorf("Offsetof(voicer.out) = %d, want 85368", got)
	}
	if got := unsafe.Offsetof(voicer{}.per); got != 86592 {
		t.Errorf("Offsetof(voicer.per) = %d, want 86592", got)
	}
	if got := unsafe.Offsetof(voicer{}.conf); got != 86600 {
		t.Errorf("Offsetof(voicer.conf) = %d, want 86600", got)
	}
	if got := unsafe.Sizeof(voices2{}); got != 24 {
		t.Errorf("Sizeof(voices2) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(voices2{}.a); got != 0 {
		t.Errorf("Offsetof(voices2.a) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voices2{}.b); got != 8 {
		t.Errorf("Offsetof(voices2.b) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(voices2{}.d); got != 16 {
		t.Errorf("Offsetof(voices2.d) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(vox{}); got != 344 {
		t.Errorf("Sizeof(vox) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(vox{}.l); got != 0 {
		t.Errorf("Offsetof(vox.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vox{}.r); got != 24 {
		t.Errorf("Offsetof(vox.r) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vox{}.pos); got != 48 {
		t.Errorf("Offsetof(vox.pos) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(vox{}.inc); got != 56 {
		t.Errorf("Offsetof(vox.inc) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(vox{}.aim); got != 64 {
		t.Errorf("Offsetof(vox.aim) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(vox{}.slN); got != 72 {
		t.Errorf("Offsetof(vox.slN) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(vox{}.slTo); got != 80 {
		t.Errorf("Offsetof(vox.slTo) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(vox{}.from); got != 88 {
		t.Errorf("Offsetof(vox.from) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(vox{}.to); got != 96 {
		t.Errorf("Offsetof(vox.to) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(vox{}.la); got != 104 {
		t.Errorf("Offsetof(vox.la) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(vox{}.lb); got != 112 {
		t.Errorf("Offsetof(vox.lb) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(vox{}.xf); got != 120 {
		t.Errorf("Offsetof(vox.xf) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(vox{}.gl); got != 128 {
		t.Errorf("Offsetof(vox.gl) = %d, want 128", got)
	}
	if got := unsafe.Offsetof(vox{}.gr); got != 132 {
		t.Errorf("Offsetof(vox.gr) = %d, want 132", got)
	}
	if got := unsafe.Offsetof(vox{}.env); got != 136 {
		t.Errorf("Offsetof(vox.env) = %d, want 136", got)
	}
	if got := unsafe.Offsetof(vox{}.ea); got != 144 {
		t.Errorf("Offsetof(vox.ea) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(vox{}.er); got != 152 {
		t.Errorf("Offsetof(vox.er) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(vox{}.off); got != 160 {
		t.Errorf("Offsetof(vox.off) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(vox{}.dead); got != 161 {
		t.Errorf("Offsetof(vox.dead) = %d, want 161", got)
	}
	if got := unsafe.Offsetof(vox{}.still); got != 168 {
		t.Errorf("Offsetof(vox.still) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(vox{}.sus); got != 176 {
		t.Errorf("Offsetof(vox.sus) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(vox{}.dk); got != 184 {
		t.Errorf("Offsetof(vox.dk) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(vox{}.key); got != 192 {
		t.Errorf("Offsetof(vox.key) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(vox{}.chn); got != 200 {
		t.Errorf("Offsetof(vox.chn) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(vox{}.group); got != 208 {
		t.Errorf("Offsetof(vox.group) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(vox{}.end); got != 216 {
		t.Errorf("Offsetof(vox.end) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(vox{}.wait); got != 224 {
		t.Errorf("Offsetof(vox.wait) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(vox{}.last); got != 232 {
		t.Errorf("Offsetof(vox.last) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(vox{}.once); got != 240 {
		t.Errorf("Offsetof(vox.once) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(vox{}.lp); got != 248 {
		t.Errorf("Offsetof(vox.lp) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(vox{}.z1); got != 256 {
		t.Errorf("Offsetof(vox.z1) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(vox{}.z2); got != 264 {
		t.Errorf("Offsetof(vox.z2) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(vox{}.hp); got != 272 {
		t.Errorf("Offsetof(vox.hp) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(vox{}.h1); got != 280 {
		t.Errorf("Offsetof(vox.h1) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(vox{}.h2); got != 288 {
		t.Errorf("Offsetof(vox.h2) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(vox{}.age); got != 296 {
		t.Errorf("Offsetof(vox.age) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(vox{}.plug); got != 304 {
		t.Errorf("Offsetof(vox.plug) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(vox{}.told); got != 305 {
		t.Errorf("Offsetof(vox.told) = %d, want 305", got)
	}
	if got := unsafe.Offsetof(vox{}.vel); got != 312 {
		t.Errorf("Offsetof(vox.vel) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(vox{}.det); got != 320 {
		t.Errorf("Offsetof(vox.det) = %d, want 320", got)
	}
	if got := unsafe.Offsetof(vox{}.z); got != 328 {
		t.Errorf("Offsetof(vox.z) = %d, want 328", got)
	}
	if got := unsafe.Offsetof(vox{}.bk); got != 336 {
		t.Errorf("Offsetof(vox.bk) = %d, want 336", got)
	}
	if got := unsafe.Sizeof(voxChange{}); got != 120 {
		t.Errorf("Sizeof(voxChange) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(voxChange{}.old); got != 0 {
		t.Errorf("Offsetof(voxChange.old) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voxChange{}.now); got != 96 {
		t.Errorf("Offsetof(voxChange.now) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(voxMap{}); got != 48 {
		t.Errorf("Sizeof(voxMap) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(voxMap{}.m); got != 0 {
		t.Errorf("Offsetof(voxMap.m) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voxMap{}.lv); got != 24 {
		t.Errorf("Offsetof(voxMap.lv) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(voxMemo{}); got != 80 {
		t.Errorf("Sizeof(voxMemo) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.mu); got != 0 {
		t.Errorf("Offsetof(voxMemo.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.v); got != 8 {
		t.Errorf("Offsetof(voxMemo.v) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.base); got != 16 {
		t.Errorf("Offsetof(voxMemo.base) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.patch); got != 40 {
		t.Errorf("Offsetof(voxMemo.patch) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.done); got != 48 {
		t.Errorf("Offsetof(voxMemo.done) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.asked); got != 56 {
		t.Errorf("Offsetof(voxMemo.asked) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.busy); got != 64 {
		t.Errorf("Offsetof(voxMemo.busy) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(voxMemo{}.hear); got != 72 {
		t.Errorf("Offsetof(voxMemo.hear) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(voxPatch{}); got != 56 {
		t.Errorf("Sizeof(voxPatch) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(voxPatch{}.at); got != 0 {
		t.Errorf("Offsetof(voxPatch.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voxPatch{}.l); got != 8 {
		t.Errorf("Offsetof(voxPatch.l) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(voxPatch{}.r); got != 32 {
		t.Errorf("Offsetof(voxPatch.r) = %d, want 32", got)
	}
	if got := unsafe.Sizeof(voxUI{}); got != 312 {
		t.Errorf("Sizeof(voxUI) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(voxUI{}.on); got != 0 {
		t.Errorf("Offsetof(voxUI.on) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(voxUI{}.sel); got != 8 {
		t.Errorf("Offsetof(voxUI.sel) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(voxUI{}.src); got != 16 {
		t.Errorf("Offsetof(voxUI.src) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(voxUI{}.lo); got != 24 {
		t.Errorf("Offsetof(voxUI.lo) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(voxUI{}.hi); got != 32 {
		t.Errorf("Offsetof(voxUI.hi) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(voxUI{}.fit); got != 40 {
		t.Errorf("Offsetof(voxUI.fit) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(voxUI{}.mode); got != 48 {
		t.Errorf("Offsetof(voxUI.mode) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(voxUI{}.grab); got != 56 {
		t.Errorf("Offsetof(voxUI.grab) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(voxUI{}.gx); got != 152 {
		t.Errorf("Offsetof(voxUI.gx) = %d, want 152", got)
	}
	if got := unsafe.Offsetof(voxUI{}.gy); got != 160 {
		t.Errorf("Offsetof(voxUI.gy) = %d, want 160", got)
	}
	if got := unsafe.Offsetof(voxUI{}.d); got != 168 {
		t.Errorf("Offsetof(voxUI.d) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(voxUI{}.t); got != 176 {
		t.Errorf("Offsetof(voxUI.t) = %d, want 176", got)
	}
	if got := unsafe.Offsetof(voxUI{}.s); got != 184 {
		t.Errorf("Offsetof(voxUI.s) = %d, want 184", got)
	}
	if got := unsafe.Offsetof(voxUI{}.let); got != 192 {
		t.Errorf("Offsetof(voxUI.let) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(voxUI{}.cut); got != 200 {
		t.Errorf("Offsetof(voxUI.cut) = %d, want 200", got)
	}
	if got := unsafe.Offsetof(voxUI{}.free); got != 201 {
		t.Errorf("Offsetof(voxUI.free) = %d, want 201", got)
	}
	if got := unsafe.Offsetof(voxUI{}.quiet); got != 202 {
		t.Errorf("Offsetof(voxUI.quiet) = %d, want 202", got)
	}
	if got := unsafe.Offsetof(voxUI{}.what); got != 208 {
		t.Errorf("Offsetof(voxUI.what) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(voxUI{}.hear); got != 216 {
		t.Errorf("Offsetof(voxUI.hear) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(voxUI{}.box); got != 248 {
		t.Errorf("Offsetof(voxUI.box) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(voxUI{}.roll); got != 280 {
		t.Errorf("Offsetof(voxUI.roll) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(voxUI{}.was); got != 288 {
		t.Errorf("Offsetof(voxUI.was) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(voxUI{}.asked); got != 296 {
		t.Errorf("Offsetof(voxUI.asked) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(voxUI{}.prog); got != 304 {
		t.Errorf("Offsetof(voxUI.prog) = %d, want 304", got)
	}
	if got := unsafe.Sizeof(vresid{}); got != 4144 {
		t.Errorf("Sizeof(vresid) = %d, want 4144", got)
	}
	if got := unsafe.Offsetof(vresid{}.typ); got != 0 {
		t.Errorf("Offsetof(vresid.typ) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(vresid{}.begin); got != 8 {
		t.Errorf("Offsetof(vresid.begin) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(vresid{}.end); got != 16 {
		t.Errorf("Offsetof(vresid.end) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(vresid{}.psize); got != 24 {
		t.Errorf("Offsetof(vresid.psize) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(vresid{}.classes); got != 32 {
		t.Errorf("Offsetof(vresid.classes) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(vresid{}.book); got != 40 {
		t.Errorf("Offsetof(vresid.book) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(vresid{}.books); got != 48 {
		t.Errorf("Offsetof(vresid.books) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(waveCols{}); got != 48 {
		t.Errorf("Sizeof(waveCols) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(waveCols{}.p); got != 0 {
		t.Errorf("Offsetof(waveCols.p) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(waveCols{}.used); got != 8 {
		t.Errorf("Offsetof(waveCols.used) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(waveCols{}.j0); got != 16 {
		t.Errorf("Offsetof(waveCols.j0) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(waveCols{}.v); got != 24 {
		t.Errorf("Offsetof(waveCols.v) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(wavs{}); got != 88 {
		t.Errorf("Sizeof(wavs) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(wavs{}.l); got != 0 {
		t.Errorf("Offsetof(wavs.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wavs{}.r); got != 24 {
		t.Errorf("Offsetof(wavs.r) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(wavs{}.rnd); got != 48 {
		t.Errorf("Offsetof(wavs.rnd) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(wavs{}.a); got != 56 {
		t.Errorf("Offsetof(wavs.a) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(wavs{}.b); got != 64 {
		t.Errorf("Offsetof(wavs.b) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(wavs{}.loud); got != 72 {
		t.Errorf("Offsetof(wavs.loud) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(wavs{}.asis); got != 80 {
		t.Errorf("Offsetof(wavs.asis) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(way{}); got != 104 {
		t.Errorf("Sizeof(way) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(way{}.order); got != 0 {
		t.Errorf("Offsetof(way.order) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(way{}.shift); got != 8 {
		t.Errorf("Offsetof(way.shift) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(way{}.co); got != 16 {
		t.Errorf("Offsetof(way.co) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(way{}.res); got != 40 {
		t.Errorf("Offsetof(way.res) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(way{}.part); got != 64 {
		t.Errorf("Offsetof(way.part) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(way{}.ks); got != 72 {
		t.Errorf("Offsetof(way.ks) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(way{}.size); got != 96 {
		t.Errorf("Offsetof(way.size) = %d, want 96", got)
	}
	if got := unsafe.Sizeof(wizer{}); got != 80 {
		t.Errorf("Sizeof(wizer) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(wizer{}.ap); got != 0 {
		t.Errorf("Offsetof(wizer.ap) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wizer{}.l1); got != 32 {
		t.Errorf("Offsetof(wizer.l1) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(wizer{}.l2); got != 48 {
		t.Errorf("Offsetof(wizer.l2) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(wizer{}.lo); got != 64 {
		t.Errorf("Offsetof(wizer.lo) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(wrapGR{}); got != 16 {
		t.Errorf("Sizeof(wrapGR) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(wrapGR{}.c); got != 0 {
		t.Errorf("Offsetof(wrapGR.c) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wrapGR{}.m); got != 8 {
		t.Errorf("Offsetof(wrapGR.m) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(wvPass{}); got != 88 {
		t.Errorf("Sizeof(wvPass) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(wvPass{}.term); got != 0 {
		t.Errorf("Offsetof(wvPass.term) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(wvPass{}.delta); got != 8 {
		t.Errorf("Offsetof(wvPass.delta) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(wvPass{}.w); got != 16 {
		t.Errorf("Offsetof(wvPass.w) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(wvPass{}.s); got != 24 {
		t.Errorf("Offsetof(wvPass.s) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(yin{}); got != 8480 {
		t.Errorf("Sizeof(yin) = %d, want 8480", got)
	}
	if got := unsafe.Offsetof(yin{}.lp); got != 0 {
		t.Errorf("Offsetof(yin.lp) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(yin{}.buf); got != 208 {
		t.Errorf("Offsetof(yin.buf) = %d, want 208", got)
	}
	if got := unsafe.Offsetof(yin{}.n); got != 8400 {
		t.Errorf("Offsetof(yin.n) = %d, want 8400", got)
	}
	if got := unsafe.Offsetof(yin{}.dec); got != 8408 {
		t.Errorf("Offsetof(yin.dec) = %d, want 8408", got)
	}
	if got := unsafe.Offsetof(yin{}.per); got != 8416 {
		t.Errorf("Offsetof(yin.per) = %d, want 8416", got)
	}
	if got := unsafe.Offsetof(yin{}.conf); got != 8424 {
		t.Errorf("Offsetof(yin.conf) = %d, want 8424", got)
	}
	if got := unsafe.Offsetof(yin{}.lag); got != 8432 {
		t.Errorf("Offsetof(yin.lag) = %d, want 8432", got)
	}
	if got := unsafe.Offsetof(yin{}.leap); got != 8440 {
		t.Errorf("Offsetof(yin.leap) = %d, want 8440", got)
	}
	if got := unsafe.Offsetof(yin{}.set); got != 8448 {
		t.Errorf("Offsetof(yin.set) = %d, want 8448", got)
	}
	if got := unsafe.Offsetof(yin{}.was); got != 8456 {
		t.Errorf("Offsetof(yin.was) = %d, want 8456", got)
	}
	if got := unsafe.Offsetof(yin{}.lowest); got != 8464 {
		t.Errorf("Offsetof(yin.lowest) = %d, want 8464", got)
	}
	if got := unsafe.Offsetof(yin{}.highest); got != 8472 {
		t.Errorf("Offsetof(yin.highest) = %d, want 8472", got)
	}
	if got := unsafe.Sizeof(zipEnt{}); got != 72 {
		t.Errorf("Sizeof(zipEnt) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.name); got != 0 {
		t.Errorf("Offsetof(zipEnt.name) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.raw); got != 16 {
		t.Errorf("Offsetof(zipEnt.raw) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.off); got != 40 {
		t.Errorf("Offsetof(zipEnt.off) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.c); got != 48 {
		t.Errorf("Offsetof(zipEnt.c) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.u); got != 56 {
		t.Errorf("Offsetof(zipEnt.u) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.store); got != 64 {
		t.Errorf("Offsetof(zipEnt.store) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(zipEnt{}.on); got != 65 {
		t.Errorf("Offsetof(zipEnt.on) = %d, want 65", got)
	}
	if got := unsafe.Sizeof(zipKeep{}); got != 48 {
		t.Errorf("Sizeof(zipKeep) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(zipKeep{}.f); got != 0 {
		t.Errorf("Offsetof(zipKeep.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(zipKeep{}.at); got != 8 {
		t.Errorf("Offsetof(zipKeep.at) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(zipKeep{}.es); got != 16 {
		t.Errorf("Offsetof(zipKeep.es) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(zipKeep{}.l); got != 24 {
		t.Errorf("Offsetof(zipKeep.l) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(zone{}); got != 72 {
		t.Errorf("Sizeof(zone) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(zone{}.key); got != 0 {
		t.Errorf("Offsetof(zone.key) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(zone{}.L); got != 8 {
		t.Errorf("Offsetof(zone.L) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(zone{}.R); got != 32 {
		t.Errorf("Offsetof(zone.R) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(zone{}.a); got != 56 {
		t.Errorf("Offsetof(zone.a) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(zone{}.b); got != 64 {
		t.Errorf("Offsetof(zone.b) = %d, want 64", got)
	}
}
