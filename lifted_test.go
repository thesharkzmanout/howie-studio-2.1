package main

import (
	"bytes"
	"encoding/binary"
	"io/fs"
	"math"
	"sync"
	"testing"
)

func TestFastPixAndSIMD(t *testing.T) {
	// Test fillPix across 16-pixel, 4-pixel, and 1-pixel tail paths (23 pixels)
	buf := make([]uint32, 23)
	fillPix(&buf[0], len(buf), 0xff112233)
	for i, px := range buf {
		if px != 0xff112233 {
			t.Fatalf("fillPix[%d] = 0x%08x, want 0xff112233", i, px)
		}
	}
	// Edge case: n == 0 should not panic or corrupt
	fillPix(&buf[0], 0, 0x00000000)
	if buf[0] != 0xff112233 {
		t.Fatalf("fillPix(n=0) mutated buf[0]")
	}

	// Test mixPix blending white (0xffffffff) at alpha 128 onto black (0xff000000)
	dst := make([]uint32, 11)
	fillPix(&dst[0], len(dst), 0xff000000)
	mixPix(&dst[0], len(dst), 0xffffffff, 128)
	for i, px := range dst {
		if px != 0xff808080 {
			t.Fatalf("mixPix[%d] = 0x%08x, want 0xff808080", i, px)
		}
	}

	// Test same() including empty and mismatched lengths
	copyBuf := append([]uint32(nil), dst...)
	if !same(dst, copyBuf) {
		t.Fatalf("same(equal) = false, want true")
	}
	if same(dst, copyBuf[:5]) {
		t.Fatalf("same(mismatched len) = true, want false")
	}
	if !same(nil, nil) {
		t.Fatalf("same(nil, nil) = false, want true")
	}
	copyBuf[5] ^= 1
	if same(dst, copyBuf) {
		t.Fatalf("same(diff) = true, want false")
	}

	// Test cmac32 (10 complex bins + empty/short edge cases)
	cmac32(nil, nil, nil)
	cmac32(make([]float32, 1), nil, nil)
	const n = 10
	a := make([]float32, 2*n)
	b := make([]float32, 2*n)
	got := make([]float32, 2*n)
	want := make([]float32, 2*n)
	for i := 0; i < n; i++ {
		a[i], a[i+n] = float32(i+1), float32(i-3)
		b[i], b[i+n] = float32(0.5*float64(i)), float32(-0.25*float64(i+2))
		got[i], got[i+n] = 1.0, -2.0
		want[i] = 1.0 + a[i]*b[i] - a[i+n]*b[i+n]
		want[i+n] = -2.0 + a[i]*b[i+n] + a[i+n]*b[i]
	}
	cmac32(got, a, b)
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-4 {
			t.Fatalf("cmac32[%d] = %v, want %v", i, got[i], want[i])
		}
	}

	// Test dot32 (32 elements AVX2+FMA path + non-multiple + empty)
	if dot32(nil, nil) != 0 {
		t.Fatalf("dot32(nil, nil) != 0")
	}
	x := make([]float32, 32)
	y := make([]float32, 32)
	var wantDot float32
	for i := range x {
		x[i] = float32(i + 1)
		y[i] = float32(32 - i)
		wantDot += x[i] * y[i]
	}
	gotDot := dot32(x, y)
	if math.Abs(float64(gotDot-wantDot)) > 1e-2 {
		t.Fatalf("dot32 = %v, want %v", gotDot, wantDot)
	}
	if dot32([]float32{2, 3}, []float32{4, 5}) != 23 {
		t.Fatalf("dot32 scalar tail mismatch")
	}

	// Test quickZero (FTZ+DAZ MXCSR save/restore)
	restore := quickZero()
	restore()
}

func TestFastDBMath(t *testing.T) {
	for _, db := range []float64{-60, -20, -6, 0, 6, 12, 24} {
		got := db2(db)
		want := math.Pow(10, db/20)
		if math.Abs(got-want)/want > 1e-7 {
			t.Fatalf("db2(%v) = %v, want %v", db, got, want)
		}
		back := todb(got)
		if math.Abs(back-db) > 1e-6 {
			t.Fatalf("todb(db2(%v)) = %v, want %v", db, back, db)
		}
	}
	if got := todb(0); got != -180 {
		t.Fatalf("todb(0) = %v, want -180", got)
	}
	if got := todb(math.NaN()); got != -180 {
		t.Fatalf("todb(NaN) = %v, want -180", got)
	}
}

func TestHallReverbAndEdgeCases(t *testing.T) {
	// Normal impulse response test
	h := newHall(1.0, 2.0, 6000.0)
	L := make([]float32, 4096)
	R := make([]float32, 4096)
	L[0] = 1.0
	R[0] = -1.0
	h.run(L, R, 0.5)
	var energy float64
	for i := 512; i < len(L); i++ {
		if math.IsNaN(float64(L[i])) || math.IsInf(float64(L[i]), 0) {
			t.Fatalf("NaN/Inf in reverb tail at sample %d", i)
		}
		energy += float64(L[i]*L[i] + R[i]*R[i])
	}
	if energy <= 0 {
		t.Fatalf("expected non-zero reverb tail energy, got %v", energy)
	}

	// Extreme / invalid parameters must stay finite and never panic
	hBad := newHall(-5, 0, -100)
	L2 := make([]float32, 128)
	R2 := make([]float32, 64) // mismatched stereo lengths
	L2[0] = 1.0
	hBad.run(L2, R2, 0.5)
	for i := range R2 {
		if math.IsNaN(float64(L2[i])) || math.IsNaN(float64(R2[i])) {
			t.Fatalf("NaN in hardened hall.run at sample %d", i)
		}
	}
}

func TestReadAIFFAndMalformedInputs(t *testing.T) {
	// Construct a valid 16-bit stereo 48000 Hz AIFF file
	makeAIFF := func(formType, enc string, bits uint16, payload []byte) []byte {
		var buf bytes.Buffer
		buf.WriteString("FORM")
		binary.Write(&buf, binary.BigEndian, uint32(0))
		buf.WriteString(formType)

		commSize := uint32(18)
		if formType == "AIFC" {
			commSize = 22
		}
		buf.WriteString("COMM")
		binary.Write(&buf, binary.BigEndian, commSize)
		binary.Write(&buf, binary.BigEndian, uint16(2))
		binary.Write(&buf, binary.BigEndian, uint32(2))
		binary.Write(&buf, binary.BigEndian, bits)
		binary.Write(&buf, binary.BigEndian, uint16(0x400e))
		binary.Write(&buf, binary.BigEndian, uint64(0xbb80000000000000))
		if formType == "AIFC" {
			buf.WriteString(enc)
		}

		buf.WriteString("SSND")
		binary.Write(&buf, binary.BigEndian, uint32(8+len(payload)))
		binary.Write(&buf, binary.BigEndian, uint32(0))
		binary.Write(&buf, binary.BigEndian, uint32(0))
		buf.Write(payload)
		return buf.Bytes()
	}

	var pcm bytes.Buffer
	binary.Write(&pcm, binary.BigEndian, int16(16384))
	binary.Write(&pcm, binary.BigEndian, int16(-16384))
	binary.Write(&pcm, binary.BigEndian, int16(0))
	binary.Write(&pcm, binary.BigEndian, int16(32767))

	L, R, rate, err := readAIFF(makeAIFF("AIFF", "NONE", 16, pcm.Bytes()))
	if err != nil {
		t.Fatalf("readAIFF failed: %v", err)
	}
	if rate != 48000 || len(L) != 2 || len(R) != 2 {
		t.Fatalf("unexpected header: rate=%d lenL=%d lenR=%d", rate, len(L), len(R))
	}
	if math.Abs(float64(L[0]-0.5)) > 1e-4 || math.Abs(float64(R[0]+0.5)) > 1e-4 {
		t.Fatalf("unexpected samples: L[0]=%v R[0]=%v", L[0], R[0])
	}

	// Malformed inputs must return errors cleanly without panicking
	if _, _, _, err := readAIFF([]byte("NOT_AIFF")); err == nil {
		t.Fatalf("expected error for invalid header")
	}
	// 64-bit integer NONE PCM previously risked negative shift panic — must reject cleanly!
	if _, _, _, err := readAIFF(makeAIFF("AIFF", "NONE", 64, make([]byte, 32))); err == nil {
		t.Fatalf("expected error for unsupported 64-bit integer PCM AIFF")
	}
}

func TestHowieThemesAndContrast(t *testing.T) {
	if len(themes) != 8 || themes[0].id != "howie" {
		t.Fatalf("unexpected Howie theme list: len=%d first=%q", len(themes), themes[0].id)
	}
	// Verify default setTheme() activates "howie"
	cfg.Theme = ""
	cfg.Light = false
	setTheme()
	if look0 == nil || look0.id != "howie" {
		t.Fatalf("default setTheme selected %v, want howie", look0)
	}

	// Verify every theme builds valid opaque colors with WCAG-readable ink vs background
	for _, thm := range themes {
		wear(thm)
		if (cBone >> 24) != 0xff || (cInk >> 24) != 0xff || (cCyan >> 24) != 0xff {
			t.Fatalf("theme %q produced non-opaque color", thm.id)
		}
		l1, l2 := bright(cInk), bright(cBone)
		if l1 < l2 {
			l1, l2 = l2, l1
		}
		ratio := l1 / l2
		if ratio < 4.5 {
			t.Fatalf("theme %q ink/bg contrast ratio = %.2f < 4.5 (ink=#%06x bg=#%06x)",
				thm.id, ratio, cInk&0xffffff, cBone&0xffffff)
		}
		_ = barTop(0.5)
		_ = th(0x123456)
	}

	// Verify HSL round-trip & NaN safety
	h, s, l := hsl(0xfff5c542)
	back := fromHSL(h, s, l)
	if math.Abs(float64(int((back>>16)&0xff)-0xf5)) > 1 ||
		math.Abs(float64(int((back>>8)&0xff)-0xc5)) > 1 ||
		math.Abs(float64(int(back&0xff)-0x42)) > 1 {
		t.Fatalf("HSL round-trip drifted: got 0x%08x", back)
	}
	_ = fromHSL(math.NaN(), math.NaN(), math.NaN())
	wear(nil) // nil safety
}

func TestMascotSpritesAndAssetsConcurrent(t *testing.T) {
	if itoa(-42) != "-42" {
		t.Fatalf("itoa(-42) = %q", itoa(-42))
	}
	v, err := atof(" 12,5 ")
	if err != nil || v != 12.5 {
		t.Fatalf("atof(' 12,5 ') = (%v, %v)", v, err)
	}

	// Verify all 14 embedded assets exist (Fira Sans x3, Howie sprites x2, setsunai kit x9)
	count := 0
	err = fs.WalkDir(assets, "assets", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			count++
		}
		return nil
	})
	if err != nil || count != 14 {
		t.Fatalf("embedded assets count = %d (err=%v), want 14", count, err)
	}

	// Race-test concurrent mascot sprite loads
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s1 := getSprite(mascotSprite)
			s2 := getSprite(mascotHead)
			if s1 == nil || s1.w == 0 || s2 == nil || s2.w == 0 {
				t.Errorf("failed to load Howie mascot sprites")
			}
		}()
	}
	wg.Wait()
}
