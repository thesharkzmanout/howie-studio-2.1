//go:build windows

package vst

import (
	"testing"
	"unsafe"
)

func TestRecoveredStructLayouts_layout_windows_test(t *testing.T) {
	if got := unsafe.Sizeof(Plugin{}); got != 376 {
		t.Errorf("Sizeof(Plugin) = %d, want 376", got)
	}
	if got := unsafe.Offsetof(Plugin{}.fac); got != 0 {
		t.Errorf("Offsetof(Plugin.fac) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(Plugin{}.comp); got != 8 {
		t.Errorf("Offsetof(Plugin.comp) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(Plugin{}.proc); got != 16 {
		t.Errorf("Offsetof(Plugin.proc) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(Plugin{}.ctrl); got != 24 {
		t.Errorf("Offsetof(Plugin.ctrl) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(Plugin{}.compCP); got != 32 {
		t.Errorf("Offsetof(Plugin.compCP) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(Plugin{}.ctrlCP); got != 40 {
		t.Errorf("Offsetof(Plugin.ctrlCP) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(Plugin{}.app); got != 48 {
		t.Errorf("Offsetof(Plugin.app) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(Plugin{}.handler); got != 56 {
		t.Errorf("Offsetof(Plugin.handler) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(Plugin{}.frame); got != 64 {
		t.Errorf("Offsetof(Plugin.frame) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(Plugin{}.apart); got != 72 {
		t.Errorf("Offsetof(Plugin.apart) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(Plugin{}.running); got != 73 {
		t.Errorf("Offsetof(Plugin.running) = %d, want 73", got)
	}
	if got := unsafe.Offsetof(Plugin{}.most); got != 80 {
		t.Errorf("Offsetof(Plugin.most) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(Plugin{}.rate); got != 88 {
		t.Errorf("Offsetof(Plugin.rate) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(Plugin{}.Resize); got != 96 {
		t.Errorf("Offsetof(Plugin.Resize) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(Plugin{}.Edited); got != 104 {
		t.Errorf("Offsetof(Plugin.Edited) = %d, want 104", got)
	}
	if got := unsafe.Offsetof(Plugin{}.view); got != 112 {
		t.Errorf("Offsetof(Plugin.view) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(Plugin{}.in); got != 120 {
		t.Errorf("Offsetof(Plugin.in) = %d, want 120", got)
	}
	if got := unsafe.Offsetof(Plugin{}.out); got != 144 {
		t.Errorf("Offsetof(Plugin.out) = %d, want 144", got)
	}
	if got := unsafe.Offsetof(Plugin{}.bin); got != 168 {
		t.Errorf("Offsetof(Plugin.bin) = %d, want 168", got)
	}
	if got := unsafe.Offsetof(Plugin{}.bout); got != 192 {
		t.Errorf("Offsetof(Plugin.bout) = %d, want 192", got)
	}
	if got := unsafe.Offsetof(Plugin{}.hasNotes); got != 216 {
		t.Errorf("Offsetof(Plugin.hasNotes) = %d, want 216", got)
	}
	if got := unsafe.Offsetof(Plugin{}.d); got != 224 {
		t.Errorf("Offsetof(Plugin.d) = %d, want 224", got)
	}
	if got := unsafe.Offsetof(Plugin{}.ctx); got != 232 {
		t.Errorf("Offsetof(Plugin.ctx) = %d, want 232", got)
	}
	if got := unsafe.Offsetof(Plugin{}.ev); got != 240 {
		t.Errorf("Offsetof(Plugin.ev) = %d, want 240", got)
	}
	if got := unsafe.Offsetof(Plugin{}.chIn); got != 248 {
		t.Errorf("Offsetof(Plugin.chIn) = %d, want 248", got)
	}
	if got := unsafe.Offsetof(Plugin{}.chOut); got != 256 {
		t.Errorf("Offsetof(Plugin.chOut) = %d, want 256", got)
	}
	if got := unsafe.Offsetof(Plugin{}.evIn); got != 264 {
		t.Errorf("Offsetof(Plugin.evIn) = %d, want 264", got)
	}
	if got := unsafe.Offsetof(Plugin{}.evOut); got != 272 {
		t.Errorf("Offsetof(Plugin.evOut) = %d, want 272", got)
	}
	if got := unsafe.Offsetof(Plugin{}.chInP); got != 280 {
		t.Errorf("Offsetof(Plugin.chInP) = %d, want 280", got)
	}
	if got := unsafe.Offsetof(Plugin{}.chOutP); got != 288 {
		t.Errorf("Offsetof(Plugin.chOutP) = %d, want 288", got)
	}
	if got := unsafe.Offsetof(Plugin{}.mu); got != 296 {
		t.Errorf("Offsetof(Plugin.mu) = %d, want 296", got)
	}
	if got := unsafe.Offsetof(Plugin{}.pend); got != 304 {
		t.Errorf("Offsetof(Plugin.pend) = %d, want 304", got)
	}
	if got := unsafe.Offsetof(Plugin{}.order); got != 312 {
		t.Errorf("Offsetof(Plugin.order) = %d, want 312", got)
	}
	if got := unsafe.Offsetof(Plugin{}.Lat); got != 336 {
		t.Errorf("Offsetof(Plugin.Lat) = %d, want 336", got)
	}
	if got := unsafe.Offsetof(Plugin{}.again); got != 340 {
		t.Errorf("Offsetof(Plugin.again) = %d, want 340", got)
	}
	if got := unsafe.Offsetof(Plugin{}.mine); got != 344 {
		t.Errorf("Offsetof(Plugin.mine) = %d, want 344", got)
	}
	if got := unsafe.Offsetof(Plugin{}.old); got != 368 {
		t.Errorf("Offsetof(Plugin.old) = %d, want 368", got)
	}
	if got := unsafe.Sizeof(attrs{}); got != 40 {
		t.Errorf("Sizeof(attrs) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(attrs{}.mu); got != 0 {
		t.Errorf("Offsetof(attrs.mu) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(attrs{}.m); got != 8 {
		t.Errorf("Offsetof(attrs.m) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(attrs{}.k); got != 16 {
		t.Errorf("Offsetof(attrs.k) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(buffers{}); got != 24 {
		t.Errorf("Sizeof(buffers) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(buffers{}.n); got != 0 {
		t.Errorf("Offsetof(buffers.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(buffers{}.silence); got != 8 {
		t.Errorf("Offsetof(buffers.silence) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(buffers{}.ch); got != 16 {
		t.Errorf("Offsetof(buffers.ch) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(bus{}); got != 48 {
		t.Errorf("Sizeof(bus) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(bus{}.ch); got != 0 {
		t.Errorf("Offsetof(bus.ch) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(bus{}.ptr); got != 24 {
		t.Errorf("Offsetof(bus.ptr) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(busInfo{}); got != 276 {
		t.Errorf("Sizeof(busInfo) = %d, want 276", got)
	}
	if got := unsafe.Offsetof(busInfo{}.media); got != 0 {
		t.Errorf("Offsetof(busInfo.media) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(busInfo{}.dir); got != 4 {
		t.Errorf("Offsetof(busInfo.dir) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(busInfo{}.channels); got != 8 {
		t.Errorf("Offsetof(busInfo.channels) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(busInfo{}.name); got != 12 {
		t.Errorf("Offsetof(busInfo.name) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(busInfo{}.typ); got != 268 {
		t.Errorf("Offsetof(busInfo.typ) = %d, want 268", got)
	}
	if got := unsafe.Offsetof(busInfo{}.flags); got != 272 {
		t.Errorf("Offsetof(busInfo.flags) = %d, want 272", got)
	}
	if got := unsafe.Sizeof(changes{}); got != 56 {
		t.Errorf("Sizeof(changes) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(changes{}.q); got != 0 {
		t.Errorf("Offsetof(changes.q) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(changes{}.v); got != 24 {
		t.Errorf("Offsetof(changes.v) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(changes{}.n); got != 48 {
		t.Errorf("Offsetof(changes.n) = %d, want 48", got)
	}
	if got := unsafe.Sizeof(class{}); got != 48 {
		t.Errorf("Sizeof(class) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(class{}.ids); got != 0 {
		t.Errorf("Offsetof(class.ids) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(class{}.vt); got != 24 {
		t.Errorf("Offsetof(class.vt) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(classes{}); got != 72 {
		t.Errorf("Sizeof(classes) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(classes{}.app); got != 0 {
		t.Errorf("Offsetof(classes.app) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(classes{}.handler); got != 8 {
		t.Errorf("Offsetof(classes.handler) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(classes{}.frame); got != 16 {
		t.Errorf("Offsetof(classes.frame) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(classes{}.stream); got != 24 {
		t.Errorf("Offsetof(classes.stream) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(classes{}.events); got != 32 {
		t.Errorf("Offsetof(classes.events) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(classes{}.changes); got != 40 {
		t.Errorf("Offsetof(classes.changes) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(classes{}.queue); got != 48 {
		t.Errorf("Offsetof(classes.queue) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(classes{}.message); got != 56 {
		t.Errorf("Offsetof(classes.message) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(classes{}.attrs); got != 64 {
		t.Errorf("Offsetof(classes.attrs) = %d, want 64", got)
	}
	if got := unsafe.Sizeof(context{}); got != 112 {
		t.Errorf("Sizeof(context) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(context{}.state); got != 0 {
		t.Errorf("Offsetof(context.state) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(context{}.rate); got != 8 {
		t.Errorf("Offsetof(context.rate) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(context{}.samples); got != 16 {
		t.Errorf("Offsetof(context.samples) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(context{}.clock); got != 24 {
		t.Errorf("Offsetof(context.clock) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(context{}.going); got != 32 {
		t.Errorf("Offsetof(context.going) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(context{}.beat); got != 40 {
		t.Errorf("Offsetof(context.beat) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(context{}.bar); got != 48 {
		t.Errorf("Offsetof(context.bar) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(context{}.loopA); got != 56 {
		t.Errorf("Offsetof(context.loopA) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(context{}.loopB); got != 64 {
		t.Errorf("Offsetof(context.loopB) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(context{}.tempo); got != 72 {
		t.Errorf("Offsetof(context.tempo) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(context{}.num); got != 80 {
		t.Errorf("Offsetof(context.num) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(context{}.den); got != 84 {
		t.Errorf("Offsetof(context.den) = %d, want 84", got)
	}
	if got := unsafe.Offsetof(context{}.chord); got != 88 {
		t.Errorf("Offsetof(context.chord) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(context{}.smpte); got != 92 {
		t.Errorf("Offsetof(context.smpte) = %d, want 92", got)
	}
	if got := unsafe.Offsetof(context{}.frames); got != 96 {
		t.Errorf("Offsetof(context.frames) = %d, want 96", got)
	}
	if got := unsafe.Offsetof(context{}.fflags); got != 100 {
		t.Errorf("Offsetof(context.fflags) = %d, want 100", got)
	}
	if got := unsafe.Offsetof(context{}.toClock); got != 104 {
		t.Errorf("Offsetof(context.toClock) = %d, want 104", got)
	}
	if got := unsafe.Sizeof(event{}); got != 48 {
		t.Errorf("Sizeof(event) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(event{}.bus); got != 0 {
		t.Errorf("Offsetof(event.bus) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(event{}.off); got != 4 {
		t.Errorf("Offsetof(event.off) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(event{}.beat); got != 8 {
		t.Errorf("Offsetof(event.beat) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(event{}.flags); got != 16 {
		t.Errorf("Offsetof(event.flags) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(event{}.typ); got != 18 {
		t.Errorf("Offsetof(event.typ) = %d, want 18", got)
	}
	if got := unsafe.Offsetof(event{}.ch); got != 24 {
		t.Errorf("Offsetof(event.ch) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(event{}.pitch); got != 26 {
		t.Errorf("Offsetof(event.pitch) = %d, want 26", got)
	}
	if got := unsafe.Offsetof(event{}.a); got != 28 {
		t.Errorf("Offsetof(event.a) = %d, want 28", got)
	}
	if got := unsafe.Offsetof(event{}.b); got != 32 {
		t.Errorf("Offsetof(event.b) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(event{}.c); got != 36 {
		t.Errorf("Offsetof(event.c) = %d, want 36", got)
	}
	if got := unsafe.Offsetof(event{}.d); got != 40 {
		t.Errorf("Offsetof(event.d) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(events{}); got != 24 {
		t.Errorf("Sizeof(events) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(events{}.e); got != 0 {
		t.Errorf("Offsetof(events.e) = %d, want 0", got)
	}
	if got := unsafe.Sizeof(fn{}); got != 16 {
		t.Errorf("Sizeof(fn) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(fn{}.f); got != 0 {
		t.Errorf("Offsetof(fn.f) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(fn{}.double); got != 8 {
		t.Errorf("Offsetof(fn.double) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(message{}); got != 16 {
		t.Errorf("Sizeof(message) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(message{}.id); got != 0 {
		t.Errorf("Offsetof(message.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(message{}.att); got != 8 {
		t.Errorf("Offsetof(message.att) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(object{}); got != 40 {
		t.Errorf("Sizeof(object) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(object{}.vt); got != 0 {
		t.Errorf("Offsetof(object.vt) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(object{}.c); got != 8 {
		t.Errorf("Offsetof(object.c) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(object{}.refs); got != 16 {
		t.Errorf("Offsetof(object.refs) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(object{}.v); got != 24 {
		t.Errorf("Offsetof(object.v) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(oldEvents{}); got != 2080 {
		t.Errorf("Sizeof(oldEvents) = %d, want 2080", got)
	}
	if got := unsafe.Offsetof(oldEvents{}.n); got != 0 {
		t.Errorf("Offsetof(oldEvents.n) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(oldEvents{}.each); got != 16 {
		t.Errorf("Offsetof(oldEvents.each) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(oldNote{}); got != 32 {
		t.Errorf("Sizeof(oldNote) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(oldNote{}.typ); got != 0 {
		t.Errorf("Offsetof(oldNote.typ) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(oldNote{}.size); got != 4 {
		t.Errorf("Offsetof(oldNote.size) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(oldNote{}.at); got != 8 {
		t.Errorf("Offsetof(oldNote.at) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(oldNote{}.flags); got != 12 {
		t.Errorf("Offsetof(oldNote.flags) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(oldNote{}.long); got != 16 {
		t.Errorf("Offsetof(oldNote.long) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(oldNote{}.off); got != 20 {
		t.Errorf("Offsetof(oldNote.off) = %d, want 20", got)
	}
	if got := unsafe.Offsetof(oldNote{}.midi); got != 24 {
		t.Errorf("Offsetof(oldNote.midi) = %d, want 24", got)
	}
	if got := unsafe.Sizeof(oldPlug{}); got != 10512 {
		t.Errorf("Sizeof(oldPlug) = %d, want 10512", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.e); got != 0 {
		t.Errorf("Offsetof(oldPlug.e) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.p); got != 8 {
		t.Errorf("Offsetof(oldPlug.p) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.in); got != 16 {
		t.Errorf("Offsetof(oldPlug.in) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.out); got != 40 {
		t.Errorf("Offsetof(oldPlug.out) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.pi); got != 64 {
		t.Errorf("Offsetof(oldPlug.pi) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.po); got != 88 {
		t.Errorf("Offsetof(oldPlug.po) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.notes); got != 112 {
		t.Errorf("Offsetof(oldPlug.notes) = %d, want 112", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.ev); got != 8304 {
		t.Errorf("Offsetof(oldPlug.ev) = %d, want 8304", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.time); got != 10384 {
		t.Errorf("Offsetof(oldPlug.time) = %d, want 10384", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.busy); got != 10472 {
		t.Errorf("Offsetof(oldPlug.busy) = %d, want 10472", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.open); got != 10476 {
		t.Errorf("Offsetof(oldPlug.open) = %d, want 10476", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.shown); got != 10477 {
		t.Errorf("Offsetof(oldPlug.shown) = %d, want 10477", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.dir); got != 10480 {
		t.Errorf("Offsetof(oldPlug.dir) = %d, want 10480", got)
	}
	if got := unsafe.Offsetof(oldPlug{}.keep); got != 10488 {
		t.Errorf("Offsetof(oldPlug.keep) = %d, want 10488", got)
	}
	if got := unsafe.Sizeof(oldTime{}); got != 88 {
		t.Errorf("Sizeof(oldTime) = %d, want 88", got)
	}
	if got := unsafe.Offsetof(oldTime{}.sample); got != 0 {
		t.Errorf("Offsetof(oldTime.sample) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(oldTime{}.rate); got != 8 {
		t.Errorf("Offsetof(oldTime.rate) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(oldTime{}.nano); got != 16 {
		t.Errorf("Offsetof(oldTime.nano) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(oldTime{}.beat); got != 24 {
		t.Errorf("Offsetof(oldTime.beat) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(oldTime{}.tempo); got != 32 {
		t.Errorf("Offsetof(oldTime.tempo) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(oldTime{}.bar); got != 40 {
		t.Errorf("Offsetof(oldTime.bar) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(oldTime{}.from); got != 48 {
		t.Errorf("Offsetof(oldTime.from) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(oldTime{}.to); got != 56 {
		t.Errorf("Offsetof(oldTime.to) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(oldTime{}.num); got != 64 {
		t.Errorf("Offsetof(oldTime.num) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(oldTime{}.den); got != 68 {
		t.Errorf("Offsetof(oldTime.den) = %d, want 68", got)
	}
	if got := unsafe.Offsetof(oldTime{}.smpte); got != 72 {
		t.Errorf("Offsetof(oldTime.smpte) = %d, want 72", got)
	}
	if got := unsafe.Offsetof(oldTime{}.frames); got != 76 {
		t.Errorf("Offsetof(oldTime.frames) = %d, want 76", got)
	}
	if got := unsafe.Offsetof(oldTime{}.next); got != 80 {
		t.Errorf("Offsetof(oldTime.next) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(oldTime{}.flags); got != 84 {
		t.Errorf("Offsetof(oldTime.flags) = %d, want 84", got)
	}
	if got := unsafe.Sizeof(paramInfo{}); got != 792 {
		t.Errorf("Sizeof(paramInfo) = %d, want 792", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.id); got != 0 {
		t.Errorf("Offsetof(paramInfo.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.title); got != 4 {
		t.Errorf("Offsetof(paramInfo.title) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.short); got != 260 {
		t.Errorf("Offsetof(paramInfo.short) = %d, want 260", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.units); got != 516 {
		t.Errorf("Offsetof(paramInfo.units) = %d, want 516", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.steps); got != 772 {
		t.Errorf("Offsetof(paramInfo.steps) = %d, want 772", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.def); got != 776 {
		t.Errorf("Offsetof(paramInfo.def) = %d, want 776", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.unit); got != 784 {
		t.Errorf("Offsetof(paramInfo.unit) = %d, want 784", got)
	}
	if got := unsafe.Offsetof(paramInfo{}.flags); got != 788 {
		t.Errorf("Offsetof(paramInfo.flags) = %d, want 788", got)
	}
	if got := unsafe.Sizeof(point{}); got != 16 {
		t.Errorf("Sizeof(point) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(point{}.at); got != 0 {
		t.Errorf("Offsetof(point.at) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(point{}.bits); got != 8 {
		t.Errorf("Offsetof(point.bits) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(processData{}); got != 80 {
		t.Errorf("Sizeof(processData) = %d, want 80", got)
	}
	if got := unsafe.Offsetof(processData{}.mode); got != 0 {
		t.Errorf("Offsetof(processData.mode) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(processData{}.size); got != 4 {
		t.Errorf("Offsetof(processData.size) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(processData{}.n); got != 8 {
		t.Errorf("Offsetof(processData.n) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(processData{}.ins); got != 12 {
		t.Errorf("Offsetof(processData.ins) = %d, want 12", got)
	}
	if got := unsafe.Offsetof(processData{}.outs); got != 16 {
		t.Errorf("Offsetof(processData.outs) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(processData{}.in); got != 24 {
		t.Errorf("Offsetof(processData.in) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(processData{}.out); got != 32 {
		t.Errorf("Offsetof(processData.out) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(processData{}.chIn); got != 40 {
		t.Errorf("Offsetof(processData.chIn) = %d, want 40", got)
	}
	if got := unsafe.Offsetof(processData{}.chOut); got != 48 {
		t.Errorf("Offsetof(processData.chOut) = %d, want 48", got)
	}
	if got := unsafe.Offsetof(processData{}.evIn); got != 56 {
		t.Errorf("Offsetof(processData.evIn) = %d, want 56", got)
	}
	if got := unsafe.Offsetof(processData{}.evOut); got != 64 {
		t.Errorf("Offsetof(processData.evOut) = %d, want 64", got)
	}
	if got := unsafe.Offsetof(processData{}.ctx); got != 72 {
		t.Errorf("Offsetof(processData.ctx) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(queue{}); got != 32 {
		t.Errorf("Sizeof(queue) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(queue{}.id); got != 0 {
		t.Errorf("Offsetof(queue.id) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(queue{}.p); got != 8 {
		t.Errorf("Offsetof(queue.p) = %d, want 8", got)
	}
	if got := unsafe.Sizeof(rect{}); got != 16 {
		t.Errorf("Sizeof(rect) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(rect{}.l); got != 0 {
		t.Errorf("Offsetof(rect.l) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(rect{}.t); got != 4 {
		t.Errorf("Offsetof(rect.t) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(rect{}.r); got != 8 {
		t.Errorf("Offsetof(rect.r) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(rect{}.b); got != 12 {
		t.Errorf("Offsetof(rect.b) = %d, want 12", got)
	}
	if got := unsafe.Sizeof(setup{}); got != 24 {
		t.Errorf("Sizeof(setup) = %d, want 24", got)
	}
	if got := unsafe.Offsetof(setup{}.mode); got != 0 {
		t.Errorf("Offsetof(setup.mode) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(setup{}.size); got != 4 {
		t.Errorf("Offsetof(setup.size) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(setup{}.most); got != 8 {
		t.Errorf("Offsetof(setup.most) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(setup{}.rate); got != 16 {
		t.Errorf("Offsetof(setup.rate) = %d, want 16", got)
	}
	if got := unsafe.Sizeof(stream{}); got != 32 {
		t.Errorf("Sizeof(stream) = %d, want 32", got)
	}
	if got := unsafe.Offsetof(stream{}.b); got != 0 {
		t.Errorf("Offsetof(stream.b) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(stream{}.at); got != 24 {
		t.Errorf("Offsetof(stream.at) = %d, want 24", got)
	}
}
