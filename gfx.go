// Recovered from Howie Studio (howiestudio/gfx.go)
// Platforms: darwin, linux, windows
package main

// main.Canvas (size: 120 bytes, platforms: darwin, linux, windows)
type Canvas struct {
	W int // +0x0
	H int // +0x8
	Pix []uint32 // +0x10
	S float64 // +0x28
	clip irect // +0x30
	stack []irect // +0x50
	off bool // +0x68
	l *drawList // +0x70
}

// main.Font (size: 96 bytes, platforms: darwin, linux, windows)
type Font struct {
	d []uint8 // +0x0
	glyf int // +0x18
	loca int // +0x20
	hmtx int // +0x28
	cmap int // +0x30
	upem int // +0x38
	nh int // +0x40
	long bool // +0x48
	cache map[uint64]*glyph // +0x50
	adv map[int32]float64 // +0x58
}

func rgb(r, g, b uint8) uint32 {
	return 0xff000000 | uint32(r)<<16 | uint32(g)<<8 | uint32(b)
}

func alpha(c uint32, a float64) uint32 {
	if a < 0 {
		a = 0
	} else if a > 1 {
		a = 1
	}
	return (uint32(a*255+0.5) << 24) | (c & 0x00ffffff)
}

func mixc(a, b uint32, t float64) uint32 {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	r := uint32(float64((a>>16)&0xff)+(float64((b>>16)&0xff)-float64((a>>16)&0xff))*t+0.5)
	g := uint32(float64((a>>8)&0xff)+(float64((b>>8)&0xff)-float64((a>>8)&0xff))*t+0.5)
	bl := uint32(float64(a&0xff)+(float64(b&0xff)-float64(a&0xff))*t+0.5)
	return 0xff000000 | (r << 16) | (g << 8) | bl
}

// ============================================================================
// Recovered Function Map (39 symbols in gfx.go)
// ============================================================================
// [LIFTED] L0014-L0014 (   32 B)  main.rgb
// [LIFTED] L0015-L0921 (   96 B)  main.alpha
// [LIFTED] L0018-L0921 (  224 B)  main.mixc
// L0049-L0054 (  832 B)  main.(*Canvas).Push  func(float64, float64, float64, float64)
// L0056-L0056 (   96 B)  main.(*Canvas).Pop  func()
// L0059-L0071 (  160 B)  main.blend
// L0074-L0088 (  352 B)  main.(*Canvas).span
// L0089-L0091 (  544 B)  main.(*Canvas).Rect
// L0094-L0107 ( 1088 B)  main.(*Canvas).box
// L0111-L0113 (  416 B)  main.(*Canvas).HLine
// L0115-L0118 (  416 B)  main.(*Canvas).VLine
// L0120-L0128 (  256 B)  main.(*Canvas).put
// L0134-L0143 (  352 B)  main.steps
// L0145-L0145 (  128 B)  main.(*Canvas).RRect
// L0146-L0181 ( 3104 B)  main.(*Canvas).rgrad
// L0182-L0218 ( 4160 B)  main.(*Canvas).RLine
// L0222-L0255 ( 2848 B)  main.(*Canvas).Shade
// L0258-L0261 (  320 B)  main.(*Canvas).Plate
// L0265-L0271 (  256 B)  main.(*Canvas).Panel
// L0274-L0288 ( 2240 B)  main.(*Canvas).scan
// L0289-L0322 ( 3040 B)  main.(*Canvas).Circle
// L0325-L0356 ( 2016 B)  main.(*Canvas).Bits
// L0359-L0398 ( 2752 B)  main.(*Canvas).Arc
// L0399-L0921 ( 3168 B)  main.(*Canvas).Line
// L0433-L0480 ( 3392 B)  main.(*Canvas).Poly
// L0481-L0538 ( 1536 B)  main.(*raster).line
// L0541-L0557 (  288 B)  main.(*raster).finish
// L0580-L0610 ( 1184 B)  main.loadFont
// L0612-L0633 (  640 B)  main.(*Font).gid
// L0635-L0642 (  288 B)  main.(*Font).advance
// L0650-L0745 ( 4256 B)  main.(*Font).outline
// L0747-L0781 ( 1696 B)  main.(*Font).glyph
// L0783-L0834 ( 1344 B)  main.flat
// L0838-L0840 (  224 B)  main.initFonts
// L0841-L0849 (  256 B)  main.textW
// L0853-L0894 ( 2656 B)  main.(*Canvas).Text
// L0895-L0906 (  416 B)  main.(*Canvas).glyphs
// L0907-L0915 (  480 B)  main.fit
// L0918-L0924 (   32 B)  main.clamp
