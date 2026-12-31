// Howie Studio theme & color engine (lifted from v1.91 theme.go and reskinned with the Howie Studio palette)
// Platforms: darwin, linux, windows
package main

import "math"

// main.backdrop (size: 48 bytes, platforms: darwin, linux, windows)
type backdrop struct {
	im  *smallPic           // +0x0
	w   int                 // +0x8
	h   int                 // +0x10
	k   float64             // +0x18
	pix bool                // +0x20
	lay map[uint32][]uint32 // +0x28
}

// main.theme (size: 72 bytes, platforms: darwin, linux, windows)
type theme struct {
	id    string  // +0x0
	name  string  // +0x10
	light bool    // +0x20
	hue   float64 // +0x28
	sat   float64 // +0x30
	deep  float64 // +0x38
	acc   uint32  // +0x40
}

type palette struct {
	bone, bone2, bone3, edge       uint32
	ink, ink2, ink3                uint32
	bar, field, raise              uint32
	face, faceOff, cap, thumb      uint32
	lane, lane2                    uint32
	key, key2                      uint32
	on, on2, blk                   uint32
	blue, blueL, cyan              uint32
	lcd, line, pale, dim           uint32
	gray, gray2                    uint32
	over, grid                     uint32
	hovAmt                         float64
}

// Global UI color slots populated by wear() / setTheme().
var (
	cBone, cBone2, cBone3, cEdge   uint32
	cInk, cInk2, cInk3             uint32
	cBar, cField, cRaise           uint32
	cFace, cFaceOff, cCap, cThumb  uint32
	cLane, cLane2                  uint32
	cKey, cKey2, cKey2D            uint32
	cOn, cOn2, cBlk                uint32
	cBlue, cBlueL, cCyan           uint32
	cLcd, cLine, cPale, cDim       uint32
	cGray, cGray2                  uint32
	cOver, cGrid                   uint32
	pcDim, pcMid, pcInk, pcLcd     uint32

	// Status & metering accents (Howie Studio tuned)
	cRed   uint32 = 0xffff3b5c
	cGreen uint32 = 0xff2dd4bf
	cAmber uint32 = 0xfff5c542
	cPink  uint32 = 0xffff5c8a
	cHeart uint32 = 0xffff3b5c

	isLight bool
	hovAmt  float64
	look0   *theme
	thMem   = map[uint32]uint32{}
	back    *backdrop
	cfg     Settings
)

// Howie Studio fresh color themes (replaces the old ocean-blue palette).
// Default is "howie": deep matte charcoal-obsidian surfaces paired with warm
// studio-headphone gold (#f5c542) and crisp seafoam-teal / coral accents.
var themes = []*theme{
	{id: "howie", name: "Howie", light: false, hue: 228, sat: 0.14, deep: 0.38, acc: 0xfff5c542},
	{id: "chomp", name: "Chomp", light: false, hue: 348, sat: 0.24, deep: 0.36, acc: 0xffff3b5c},
	{id: "reef", name: "Reef", light: false, hue: 174, sat: 0.28, deep: 0.34, acc: 0xff2dd4bf},
	{id: "midnight", name: "Midnight", light: false, hue: 272, sat: 0.32, deep: 0.38, acc: 0xffa855f7},
	{id: "ember", name: "Ember", light: false, hue: 22, sat: 0.30, deep: 0.34, acc: 0xfffb923c},
	{id: "moss", name: "Moss", light: false, hue: 152, sat: 0.32, deep: 0.34, acc: 0xff34d399},
	{id: "daylight", name: "Daylight", light: true, hue: 38, sat: 0.16, deep: 0.00, acc: 0xffe11d48},
	{id: "mint", name: "Mint", light: true, hue: 174, sat: 0.24, deep: 0.00, acc: 0xff0d9488},
}

func hsl(c uint32) (h, s, l float64) {
	r := float64((c>>16)&0xff) / 255
	g := float64((c>>8)&0xff) / 255
	b := float64(c&0xff) / 255
	mx := math.Max(r, math.Max(g, b))
	mn := math.Min(r, math.Min(g, b))
	l = (mx + mn) * 0.5
	d := mx - mn
	if d < 1e-9 {
		return 0, 0, l
	}
	s = d / (1 - math.Abs(2*l-1))
	switch {
	case mx == r:
		h = math.Mod((g-b)/d+6, 6)
	case mx == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h * 60, s, l
}

func fromHSL(h, s, l float64) uint32 {
	if math.IsNaN(h) || math.IsInf(h, 0) {
		h = 0
	}
	if math.IsNaN(s) {
		s = 0
	}
	if math.IsNaN(l) {
		l = 0
	}
	h = math.Mod(math.Mod(h, 360)+360, 360) / 60
	if s < 0 {
		s = 0
	} else if s > 1 {
		s = 1
	}
	if l < 0 {
		l = 0
	} else if l > 1 {
		l = 1
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))
	m := l - c*0.5
	var rgb [6][3]float64 = [6][3]float64{
		{c, x, 0},
		{x, c, 0},
		{0, c, x},
		{0, x, c},
		{x, 0, c},
		{c, 0, x},
	}
	sect := int(h) % 6
	if sect < 0 {
		sect += 6
	}
	ch := func(v float64) uint32 {
		v += m
		if v < 0 {
			v = 0
		} else if v > 1 {
			v = 1
		}
		return uint32(v*255 + 0.5)
	}
	return 0xff000000 | (ch(rgb[sect][0]) << 16) | (ch(rgb[sect][1]) << 8) | ch(rgb[sect][2])
}

func (t *theme) turn(c uint32) uint32 {
	c |= 0xff000000
	h, s, l := hsl(c)
	if s < 0.02 {
		return c
	}
	nh := (h-220)*0.35 + t.hue
	ns := s * t.sat
	nl := l * (1 - t.deep*(1-l)*(1-l))
	return fromHSL(nh, ns, nl)
}

func bright(c uint32) float64 {
	w := [3]float64{0.2126, 0.7152, 0.0722}
	var sum float64
	for i := 0; i < 3; i++ {
		v := float64((c>>uint(16-i*8))&0xff) / 255
		if v <= 0.04045 {
			v /= 12.92
		} else {
			v = math.Pow((v+0.055)/1.055, 2.4)
		}
		sum += w[i] * v
	}
	return sum + 0.05
}

func (t *theme) lit(l float64) uint32 {
	h, s, _ := hsl(t.acc)
	return fromHSL(h, s, l)
}

func (t *theme) palette() palette {
	var p palette
	turn := t.turn

	p.on = turn(0xf4f8ff)
	p.on2 = turn(0xa9c2f2)
	p.blk = turn(0x020a1d)

	p.lcd = turn(0x020b1e)
	p.line = turn(0x1b3c7c)
	p.pale = turn(0xd6e4ff)
	p.dim = turn(0x7e9ad4)

	p.gray = turn(0x34507f)
	p.gray2 = turn(0x142b5c)

	// Accent triad computed from t.acc with WCAG contrast guard for button legibility
	_, _, al := hsl(t.acc)
	p.cyan = t.acc
	p.blueL = t.lit(math.Min(al+0.06, 0.85))
	bl := al * 0.76
	if bl < 0.30 {
		bl = 0.30
	} else if bl > 0.42 {
		bl = 0.42
	}
	p.blue = t.lit(bl)
	for cur := al * 0.76; bright(p.blue)*3.3 > 1.0 && cur > 0.14; cur -= 0.02 {
		p.blue = t.lit(cur)
	}

	if t.light {
		p.bone = turn(0xd3e1f6)
		p.bone2 = turn(0xeef4ff)
		p.bone3 = turn(0xb9cdeb)
		p.edge = turn(0x7f9fd2)
		p.ink = turn(0x0a1f4d)
		p.ink2 = turn(0x34528c)
		p.ink3 = turn(0x5f7cb0)
		p.bar = turn(0x143a94)
		p.field = turn(0xf9fbff)
		p.raise = turn(0xf9fbff)
		p.face = turn(0xe9f1fd)
		p.faceOff = turn(0xd6e3f6)
		p.cap = turn(0x0b2f85)
		p.thumb = 0xffffffff
		p.lane = turn(0xf3f7fe)
		p.lane2 = turn(0xdfeafb)
		p.hovAmt = 0.40
		p.key = turn(0xfafcff)
		p.key2 = turn(0xdce8fa)
		p.over = p.ink
		p.grid = turn(0x3a64b0)
	} else {
		p.bone = turn(0x04112e)
		p.bone2 = turn(0x12306e)
		p.bone3 = turn(0x020b20)
		p.edge = turn(0x3563b8)
		p.ink = turn(0xeef4ff)
		p.ink2 = turn(0xa3bcec)
		p.ink3 = turn(0x6a87c4)
		p.bar = turn(0x062066)
		p.field = turn(0x020b20)
		p.raise = turn(0x1b4394)
		p.face = turn(0x0a2050)
		p.faceOff = turn(0x061537)
		p.cap = turn(0xf4f8ff)
		p.thumb = 0xffffffff
		p.lane = turn(0x020a1d)
		p.lane2 = turn(0x04264f)
		p.hovAmt = 0.10
		p.key = turn(0x1a3f8c)
		p.key2 = turn(0x0a2154)
		p.over = p.on
		p.grid = p.blueL
		if t.sat < 0.20 {
			p.grid = turn(0x8fb2ff)
		}
	}
	return p
}

func barTop(t float64) uint32 {
	if look0 == nil {
		return cBar
	}
	amt := math.Min(1.0, look0.sat*1.4) * t
	return mixc(cBar, cBlue, amt)
}

func th(c uint32) uint32 {
	if look0 == nil {
		return c | 0xff000000
	}
	if v, ok := thMem[c]; ok {
		return v
	}
	v := look0.turn(c)
	thMem[c] = v
	return v
}

func wear(t *theme) {
	if t == nil {
		return
	}
	look0 = t
	isLight = t.light
	clear(thMem)
	p := t.palette()
	cBone, cBone2, cBone3, cEdge = p.bone, p.bone2, p.bone3, p.edge
	cInk, cInk2, cInk3 = p.ink, p.ink2, p.ink3
	cBar, cField, cRaise = p.bar, p.field, p.raise
	cFace, cFaceOff, cCap, cThumb = p.face, p.faceOff, p.cap, p.thumb
	cLane, cLane2, hovAmt = p.lane, p.lane2, p.hovAmt
	cKey, cKey2 = p.key, p.key2
	cOn, cOn2, cBlk = p.on, p.on2, p.blk
	cBlue, cBlueL, cCyan = p.blue, p.blueL, p.cyan
	cLcd, cLine, cPale, cDim = p.lcd, p.line, p.pale, p.dim
	cGray, cGray2 = p.gray, p.gray2
	cOver, cGrid = p.over, p.grid
	cKey2D = t.turn(0x0a2154)
	pcDim = t.turn(0x2a4c92)
	pcMid = t.turn(0x6e93da)
	pcInk = t.turn(0xe9f2ff)
	pcLcd = t.turn(0x020a1e)
}

func setTheme() {
	if cfg.Theme == "" {
		cfg.Theme = "howie"
		if cfg.Light {
			cfg.Theme = "daylight"
		}
	}
	back = nil
	for _, t := range themes {
		if t.id == cfg.Theme {
			wear(t)
			return
		}
	}
	if len(themes) > 0 {
		wear(themes[0])
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
