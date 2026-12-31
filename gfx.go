// Howie Studio 2D software canvas and pure-Go TrueType font rasterizer.
// Platforms: darwin, linux, windows
package main

import (
	"encoding/binary"
	"math"
	"sort"
	"sync"
)

// main.Canvas (size: 120 bytes, platforms: darwin, linux, windows)
type Canvas struct {
	W     int       // +0x0
	H     int       // +0x8
	Pix   []uint32  // +0x10
	S     float64   // +0x28
	clip  irect     // +0x30
	stack []irect   // +0x50
	off   bool      // +0x68
	l     *drawList // +0x70
}

// main.Font (size: 96 bytes, platforms: darwin, linux, windows)
type Font struct {
	d     []uint8           // +0x0
	glyf  int               // +0x18
	loca  int               // +0x20
	hmtx  int               // +0x28
	cmap  int               // +0x30
	upem  int               // +0x38
	nh    int               // +0x40
	long  bool              // +0x48
	cache map[uint64]*glyph // +0x50
	adv   map[int32]float64 // +0x58
}

var (
	fontsOnce sync.Once
	fontsMu   sync.Mutex
	fontReg   *Font
	fontMed   *Font
	fontBold  *Font
)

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
	r := uint32(float64((a>>16)&0xff) + (float64((b>>16)&0xff)-float64((a>>16)&0xff))*t + 0.5)
	g := uint32(float64((a>>8)&0xff) + (float64((b>>8)&0xff)-float64((a>>8)&0xff))*t + 0.5)
	bl := uint32(float64(a&0xff) + (float64(b&0xff)-float64(a&0xff))*t + 0.5)
	return 0xff000000 | (r << 16) | (g << 8) | bl
}

func newCanvas(w, h int, scale float64) *Canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if scale <= 0 {
		scale = 1
	}
	c := &Canvas{
		W:    w,
		H:    h,
		Pix:  make([]uint32, w*h),
		S:    scale,
		clip: irect{x0: 0, y0: 0, x1: w, y1: h},
	}
	return c
}

func (c *Canvas) resize(w, h int, scale float64) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if scale <= 0 {
		scale = 1
	}
	if len(c.Pix) != w*h {
		c.Pix = make([]uint32, w*h)
	}
	c.W = w
	c.H = h
	c.S = scale
	c.clip = irect{x0: 0, y0: 0, x1: w, y1: h}
	c.stack = c.stack[:0]
}

func (c *Canvas) Clear(col uint32) {
	if len(c.Pix) == 0 {
		return
	}
	fillPix(&c.Pix[0], len(c.Pix), col|0xff000000)
}

func (c *Canvas) Push(x, y, w, h float64) {
	c.stack = append(c.stack, c.clip)
	x0 := int(math.Floor(x * c.S))
	y0 := int(math.Floor(y * c.S))
	x1 := int(math.Ceil((x + w) * c.S))
	y1 := int(math.Ceil((y + h) * c.S))
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if y0 < c.clip.y0 {
		y0 = c.clip.y0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	if y1 > c.clip.y1 {
		y1 = c.clip.y1
	}
	if x1 < x0 {
		x1 = x0
	}
	if y1 < y0 {
		y1 = y0
	}
	c.clip = irect{x0: x0, y0: y0, x1: x1, y1: y1}
}

func (c *Canvas) Pop() {
	if len(c.stack) == 0 {
		c.clip = irect{x0: 0, y0: 0, x1: c.W, y1: c.H}
		return
	}
	c.clip = c.stack[len(c.stack)-1]
	c.stack = c.stack[:len(c.stack)-1]
}

func blend(dst, src uint32, a uint32) uint32 {
	if a == 0 {
		return dst
	}
	if a >= 255 {
		return src | 0xff000000
	}
	ia := 255 - a
	dr, dg, db := (dst>>16)&0xff, (dst>>8)&0xff, dst&0xff
	sr, sg, sb := (src>>16)&0xff, (src>>8)&0xff, src&0xff
	r := (sr*a + dr*ia + 127) / 255
	g := (sg*a + dg*ia + 127) / 255
	b := (sb*a + db*ia + 127) / 255
	return 0xff000000 | (r << 16) | (g << 8) | b
}

func (c *Canvas) put(x, y int, col uint32, a uint32) {
	if x < c.clip.x0 || x >= c.clip.x1 || y < c.clip.y0 || y >= c.clip.y1 {
		return
	}
	ca := (col >> 24) & 0xff
	ea := (ca * a + 127) / 255
	if ea == 0 {
		return
	}
	idx := y*c.W + x
	if ea >= 255 {
		c.Pix[idx] = col | 0xff000000
		return
	}
	c.Pix[idx] = blend(c.Pix[idx], col, ea)
}

func (c *Canvas) span(x0, x1, y int, col uint32) {
	if y < c.clip.y0 || y >= c.clip.y1 {
		return
	}
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	n := x1 - x0
	if n <= 0 {
		return
	}
	a := (col >> 24) & 0xff
	if a == 0 {
		return
	}
	row := y*c.W + x0
	if a == 255 {
		fillPix(&c.Pix[row], n, col)
	} else {
		mixPix(&c.Pix[row], n, col, a)
	}
}

func (c *Canvas) Rect(x, y, w, h float64, col uint32) {
	if w <= 0 || h <= 0 || (col>>24) == 0 {
		return
	}
	x0 := int(math.Round(x * c.S))
	y0 := int(math.Round(y * c.S))
	x1 := int(math.Round((x + w) * c.S))
	y1 := int(math.Round((y + h) * c.S))
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if y0 < c.clip.y0 {
		y0 = c.clip.y0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	if y1 > c.clip.y1 {
		y1 = c.clip.y1
	}
	if x0 >= x1 || y0 >= y1 {
		return
	}
	for yy := y0; yy < y1; yy++ {
		c.span(x0, x1, yy, col)
	}
}

func (c *Canvas) HLine(x, y, w float64, col uint32) {
	c.Rect(x, y, w, 1.0/c.S, col)
}

func (c *Canvas) VLine(x, y, h float64, col uint32) {
	c.Rect(x, y, 1.0/c.S, h, col)
}

func (c *Canvas) Shade(x, y, w, h float64, top, bot uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	x0 := int(math.Round(x * c.S))
	y0 := int(math.Round(y * c.S))
	x1 := int(math.Round((x + w) * c.S))
	y1 := int(math.Round((y + h) * c.S))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	denom := float64(y1 - y0 - 1)
	if denom < 1 {
		denom = 1
	}
	sy0, sy1 := y0, y1
	if sy0 < c.clip.y0 {
		sy0 = c.clip.y0
	}
	if sy1 > c.clip.y1 {
		sy1 = c.clip.y1
	}
	for yy := sy0; yy < sy1; yy++ {
		t := float64(yy-y0) / denom
		col := mixc(top, bot, t)
		ta := float64((top>>24)&0xff) + (float64((bot>>24)&0xff)-float64((top>>24)&0xff))*t
		col = (uint32(ta+0.5) << 24) | (col & 0x00ffffff)
		c.span(x0, x1, yy, col)
	}
}

func (c *Canvas) RRect(x, y, w, h, r float64, col uint32) {
	if w <= 0 || h <= 0 || (col>>24) == 0 {
		return
	}
	if r <= 0.5 {
		c.Rect(x, y, w, h, col)
		return
	}
	if r > w*0.5 {
		r = w * 0.5
	}
	if r > h*0.5 {
		r = h * 0.5
	}
	px, py, pw, ph, pr := x*c.S, y*c.S, w*c.S, h*c.S, r*c.S
	x0 := int(math.Floor(px))
	y0 := int(math.Floor(py))
	x1 := int(math.Ceil(px + pw))
	y1 := int(math.Ceil(py + ph))
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if y0 < c.clip.y0 {
		y0 = c.clip.y0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	if y1 > c.clip.y1 {
		y1 = c.clip.y1
	}
	if x0 >= x1 || y0 >= y1 {
		return
	}
	cx := px + pw*0.5
	cy := py + ph*0.5
	hx := pw*0.5 - pr
	hy := ph*0.5 - pr
	innerY0 := int(math.Ceil(py + pr))
	innerY1 := int(math.Floor(py + ph - pr))
	innerX0 := int(math.Ceil(px))
	innerX1 := int(math.Floor(px + pw))
	for yy := y0; yy < y1; yy++ {
		if yy >= innerY0 && yy < innerY1 {
			c.span(innerX0, innerX1, yy, col)
			continue
		}
		dy := math.Abs(float64(yy)+0.5-cy) - hy
		if dy < 0 {
			dy = 0
		}
		for xx := x0; xx < x1; xx++ {
			dx := math.Abs(float64(xx)+0.5-cx) - hx
			if dx < 0 {
				dx = 0
			}
			d := math.Hypot(dx, dy) - pr
			if d <= -0.5 {
				c.put(xx, yy, col, 255)
			} else if d < 0.5 {
				cov := uint32((0.5 - d) * 255.0)
				c.put(xx, yy, col, cov)
			}
		}
	}
}

func (c *Canvas) RLine(x, y, w, h, r, thick float64, col uint32) {
	if w <= 0 || h <= 0 || thick <= 0 || (col>>24) == 0 {
		return
	}
	if r < 0 {
		r = 0
	}
	if r > w*0.5 {
		r = w * 0.5
	}
	if r > h*0.5 {
		r = h * 0.5
	}
	px, py, pw, ph, pr, pt := x*c.S, y*c.S, w*c.S, h*c.S, r*c.S, thick*c.S
	if pt < 1 {
		pt = 1
	}
	x0 := int(math.Floor(px - 1))
	y0 := int(math.Floor(py - 1))
	x1 := int(math.Ceil(px + pw + 1))
	y1 := int(math.Ceil(py + ph + 1))
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if y0 < c.clip.y0 {
		y0 = c.clip.y0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	if y1 > c.clip.y1 {
		y1 = c.clip.y1
	}
	cx := px + pw*0.5
	cy := py + ph*0.5
	hx := pw*0.5 - pr
	hy := ph*0.5 - pr
	halfT := pt * 0.5
	for yy := y0; yy < y1; yy++ {
		ay := math.Abs(float64(yy)+0.5-cy) - hy
		qY := ay
		if qY < 0 {
			qY = 0
		}
		for xx := x0; xx < x1; xx++ {
			ax := math.Abs(float64(xx)+0.5-cx) - hx
			qX := ax
			if qX < 0 {
				qX = 0
			}
			inDist := math.Min(math.Max(ax, ay), 0)
			sd := math.Hypot(qX, qY) + inDist - pr
			d := math.Abs(sd+halfT) - halfT
			if d <= -0.5 {
				c.put(xx, yy, col, 255)
			} else if d < 0.5 {
				cov := uint32((0.5 - d) * 255.0)
				c.put(xx, yy, col, cov)
			}
		}
	}
}

func (c *Canvas) Panel(x, y, w, h, r float64, fill, edge uint32) {
	c.RRect(x, y, w, h, r, fill)
	if (edge >> 24) != 0 {
		c.RLine(x, y, w, h, r, 1, edge)
	}
}

func (c *Canvas) Circle(cx, cy, r float64, col uint32) {
	if r <= 0 || (col>>24) == 0 {
		return
	}
	pcx, pcy, pr := cx*c.S, cy*c.S, r*c.S
	x0 := int(math.Floor(pcx - pr - 1))
	y0 := int(math.Floor(pcy - pr - 1))
	x1 := int(math.Ceil(pcx + pr + 1))
	y1 := int(math.Ceil(pcy + pr + 1))
	if x0 < c.clip.x0 {
		x0 = c.clip.x0
	}
	if y0 < c.clip.y0 {
		y0 = c.clip.y0
	}
	if x1 > c.clip.x1 {
		x1 = c.clip.x1
	}
	if y1 > c.clip.y1 {
		y1 = c.clip.y1
	}
	for yy := y0; yy < y1; yy++ {
		dy := float64(yy) + 0.5 - pcy
		for xx := x0; xx < x1; xx++ {
			dx := float64(xx) + 0.5 - pcx
			d := math.Hypot(dx, dy) - pr
			if d <= -0.5 {
				c.put(xx, yy, col, 255)
			} else if d < 0.5 {
				c.put(xx, yy, col, uint32((0.5-d)*255.0))
			}
		}
	}
}

func (c *Canvas) Arc(cx, cy, r, a0, a1, thick float64, col uint32) {
	if r <= 0 || thick <= 0 || (col>>24) == 0 {
		return
	}
	span := a1 - a0
	if math.Abs(span) < 1e-4 {
		return
	}
	segs := int(math.Ceil(math.Abs(span) * r * 0.45))
	if segs < 12 {
		segs = 12
	}
	if segs > 120 {
		segs = 120
	}
	px := cx + math.Cos(a0)*r
	py := cy + math.Sin(a0)*r
	for i := 1; i <= segs; i++ {
		ang := a0 + span*float64(i)/float64(segs)
		nx := cx + math.Cos(ang)*r
		ny := cy + math.Sin(ang)*r
		c.Line(px, py, nx, ny, thick, col)
		px, py = nx, ny
	}
}

func (c *Canvas) Line(x0, y0, x1, y1, thick float64, col uint32) {
	if thick <= 0 || (col>>24) == 0 {
		return
	}
	px0, py0, px1, py1 := x0*c.S, y0*c.S, x1*c.S, y1*c.S
	ht := thick * c.S * 0.5
	if ht < 0.5 {
		ht = 0.5
	}
	bx0 := int(math.Floor(math.Min(px0, px1) - ht - 1))
	by0 := int(math.Floor(math.Min(py0, py1) - ht - 1))
	bx1 := int(math.Ceil(math.Max(px0, px1) + ht + 1))
	by1 := int(math.Ceil(math.Max(py0, py1) + ht + 1))
	if bx0 < c.clip.x0 {
		bx0 = c.clip.x0
	}
	if by0 < c.clip.y0 {
		by0 = c.clip.y0
	}
	if bx1 > c.clip.x1 {
		bx1 = c.clip.x1
	}
	if by1 > c.clip.y1 {
		by1 = c.clip.y1
	}
	vx, vy := px1-px0, py1-py0
	l2 := vx*vx + vy*vy
	for yy := by0; yy < by1; yy++ {
		py := float64(yy) + 0.5
		for xx := bx0; xx < bx1; xx++ {
			px := float64(xx) + 0.5
			t := 0.0
			if l2 > 1e-9 {
				t = ((px-px0)*vx + (py-py0)*vy) / l2
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
			}
			d := math.Hypot(px-(px0+vx*t), py-(py0+vy*t)) - ht
			if d <= -0.5 {
				c.put(xx, yy, col, 255)
			} else if d < 0.5 {
				c.put(xx, yy, col, uint32((0.5-d)*255.0))
			}
		}
	}
}

// ============================================================================
// Pure-Go TrueType (TTF) Font Loader & Scanline Anti-Aliased Rasterizer
// ============================================================================

func u16b(d []byte, off int) uint16 {
	if off < 0 || off+2 > len(d) {
		return 0
	}
	return binary.BigEndian.Uint16(d[off:])
}

func i16b(d []byte, off int) int16 {
	return int16(u16b(d, off))
}

func u32b(d []byte, off int) uint32 {
	if off < 0 || off+4 > len(d) {
		return 0
	}
	return binary.BigEndian.Uint32(d[off:])
}

func loadFont(data []byte) *Font {
	if len(data) < 12 {
		return nil
	}
	numTables := int(u16b(data, 4))
	tables := map[string]int{}
	for i := 0; i < numTables; i++ {
		rec := 12 + i*16
		if rec+16 > len(data) {
			break
		}
		tag := string(data[rec : rec+4])
		off := int(u32b(data, rec+8))
		tables[tag] = off
	}
	head, ok1 := tables["head"]
	hhea, ok2 := tables["hhea"]
	loca, ok3 := tables["loca"]
	glyf, ok4 := tables["glyf"]
	hmtx, ok5 := tables["hmtx"]
	cmap, ok6 := tables["cmap"]
	if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6) {
		return nil
	}
	upem := int(u16b(data, head+18))
	if upem <= 0 {
		upem = 1000
	}
	longLoca := u16b(data, head+50) != 0
	nh := int(u16b(data, hhea+34))
	return &Font{
		d:     data,
		glyf:  glyf,
		loca:  loca,
		hmtx:  hmtx,
		cmap:  cmap,
		upem:  upem,
		nh:    nh,
		long:  longLoca,
		cache: map[uint64]*glyph{},
		adv:   map[int32]float64{},
	}
}

func initFonts() {
	fontsOnce.Do(func() {
		if b, err := assets.ReadFile("assets/FiraSans-Regular.ttf"); err == nil {
			fontReg = loadFont(b)
		}
		if b, err := assets.ReadFile("assets/FiraSans-Medium.ttf"); err == nil {
			fontMed = loadFont(b)
		}
		if b, err := assets.ReadFile("assets/FiraSans-Bold.ttf"); err == nil {
			fontBold = loadFont(b)
		}
		if fontMed == nil {
			fontMed = fontReg
		}
		if fontBold == nil {
			fontBold = fontReg
		}
	})
}

func (f *Font) gid(r rune) int {
	if f == nil || f.cmap+4 > len(f.d) {
		return 0
	}
	n := int(u16b(f.d, f.cmap+2))
	sub4 := -1
	sub12 := -1
	for i := 0; i < n; i++ {
		rec := f.cmap + 4 + i*8
		if rec+8 > len(f.d) {
			break
		}
		pid := u16b(f.d, rec)
		eid := u16b(f.d, rec+2)
		off := f.cmap + int(u32b(f.d, rec+4))
		if off+2 > len(f.d) {
			continue
		}
		fmtID := u16b(f.d, off)
		if (pid == 3 && eid == 10) || (pid == 0 && fmtID == 12) {
			if fmtID == 12 {
				sub12 = off
			}
		}
		if (pid == 3 && eid == 1) || (pid == 0 && fmtID == 4) {
			if fmtID == 4 {
				sub4 = off
			}
		}
	}
	if sub12 >= 0 && sub12+16 <= len(f.d) {
		ng := int(u32b(f.d, sub12+12))
		cp := uint32(r)
		for i := 0; i < ng; i++ {
			g := sub12 + 16 + i*12
			if g+12 > len(f.d) {
				break
			}
			s := u32b(f.d, g)
			e := u32b(f.d, g+4)
			if cp >= s && cp <= e {
				return int(u32b(f.d, g+8) + (cp - s))
			}
		}
	}
	if sub4 >= 0 && sub4+14 <= len(f.d) && r <= 0xffff {
		segCount := int(u16b(f.d, sub4+6)) / 2
		endOff := sub4 + 14
		startOff := endOff + segCount*2 + 2
		deltaOff := startOff + segCount*2
		rangeOff := deltaOff + segCount*2
		cp := uint16(r)
		for i := 0; i < segCount; i++ {
			endC := u16b(f.d, endOff+i*2)
			if cp > endC {
				continue
			}
			startC := u16b(f.d, startOff+i*2)
			if cp < startC {
				return 0
			}
			delta := i16b(f.d, deltaOff+i*2)
			ro := u16b(f.d, rangeOff+i*2)
			if ro == 0 {
				return int(uint16(int(cp) + int(delta)))
			}
			idxAddr := rangeOff + i*2 + int(ro) + int(cp-startC)*2
			gid := u16b(f.d, idxAddr)
			if gid == 0 {
				return 0
			}
			return int(uint16(int(gid) + int(delta)))
		}
	}
	return 0
}

func (f *Font) advance(r rune, size float64) float64 {
	if f == nil {
		return size * 0.55
	}
	fontsMu.Lock()
	defer fontsMu.Unlock()
	if v, ok := f.adv[r]; ok {
		return v * size
	}
	gid := f.gid(r)
	idx := gid
	if idx >= f.nh {
		idx = f.nh - 1
	}
	if idx < 0 {
		idx = 0
	}
	aw := float64(u16b(f.d, f.hmtx+idx*4)) / float64(f.upem)
	f.adv[r] = aw
	return aw * size
}

type ttfPt struct {
	x, y    float64
	onCurve bool
}

type ttfEdge struct {
	x0, y0, x1, y1 float64
	dir            int
}

func (f *Font) glyphOffset(gid int) (int, int) {
	if f.long {
		p0 := f.loca + gid*4
		if p0+8 > len(f.d) {
			return 0, 0
		}
		o0 := int(u32b(f.d, p0))
		o1 := int(u32b(f.d, p0+4))
		return o0, o1 - o0
	}
	p0 := f.loca + gid*2
	if p0+4 > len(f.d) {
		return 0, 0
	}
	o0 := int(u16b(f.d, p0)) * 2
	o1 := int(u16b(f.d, p0+2)) * 2
	return o0, o1 - o0
}

func (f *Font) outline(gid int, depth int) [][]ttfPt {
	if depth > 4 || f == nil {
		return nil
	}
	off, length := f.glyphOffset(gid)
	if length <= 0 {
		return nil
	}
	base := f.glyf + off
	if base+10 > len(f.d) {
		return nil
	}
	numContours := int(i16b(f.d, base))
	if numContours == 0 {
		return nil
	}
	if numContours < 0 {
		// Composite glyph
		var out [][]ttfPt
		p := base + 10
		for p+4 <= len(f.d) {
			flags := u16b(f.d, p)
			compGID := int(u16b(f.d, p+2))
			p += 4
			var dx, dy float64
			if flags&1 != 0 {
				if flags&2 != 0 {
					dx = float64(i16b(f.d, p))
					dy = float64(i16b(f.d, p+2))
				}
				p += 4
			} else {
				if flags&2 != 0 {
					dx = float64(int8(f.d[p]))
					dy = float64(int8(f.d[p+1]))
				}
				p += 2
			}
			a, b, c, d := 1.0, 0.0, 0.0, 1.0
			if flags&8 != 0 {
				s := float64(i16b(f.d, p)) / 16384.0
				a, d = s, s
				p += 2
			} else if flags&64 != 0 {
				a = float64(i16b(f.d, p)) / 16384.0
				d = float64(i16b(f.d, p+2)) / 16384.0
				p += 4
			} else if flags&128 != 0 {
				a = float64(i16b(f.d, p)) / 16384.0
				b = float64(i16b(f.d, p+2)) / 16384.0
				c = float64(i16b(f.d, p+4)) / 16384.0
				d = float64(i16b(f.d, p+6)) / 16384.0
				p += 8
			}
			sub := f.outline(compGID, depth+1)
			for _, contour := range sub {
				tc := make([]ttfPt, len(contour))
				for i, pt := range contour {
					tc[i] = ttfPt{
						x:       pt.x*a + pt.y*c + dx,
						y:       pt.x*b + pt.y*d + dy,
						onCurve: pt.onCurve,
					}
				}
				out = append(out, tc)
			}
			if flags&32 == 0 {
				break
			}
		}
		return out
	}

	p := base + 10
	if p+numContours*2+2 > len(f.d) {
		return nil
	}
	endPts := make([]int, numContours)
	for i := 0; i < numContours; i++ {
		endPts[i] = int(u16b(f.d, p+i*2))
	}
	p += numContours * 2
	instrLen := int(u16b(f.d, p))
	p += 2 + instrLen
	numPts := endPts[numContours-1] + 1
	if numPts <= 0 || numPts > 8192 {
		return nil
	}
	flags := make([]byte, numPts)
	for i := 0; i < numPts && p < len(f.d); {
		fl := f.d[p]
		p++
		flags[i] = fl
		i++
		if fl&8 != 0 && p < len(f.d) {
			rep := int(f.d[p])
			p++
			for r := 0; r < rep && i < numPts; r++ {
				flags[i] = fl
				i++
			}
		}
	}
	xs := make([]int, numPts)
	curX := 0
	for i := 0; i < numPts; i++ {
		fl := flags[i]
		if fl&2 != 0 {
			if p >= len(f.d) {
				return nil
			}
			dx := int(f.d[p])
			p++
			if fl&16 == 0 {
				dx = -dx
			}
			curX += dx
		} else if fl&16 == 0 {
			if p+2 > len(f.d) {
				return nil
			}
			curX += int(i16b(f.d, p))
			p += 2
		}
		xs[i] = curX
	}
	ys := make([]int, numPts)
	curY := 0
	for i := 0; i < numPts; i++ {
		fl := flags[i]
		if fl&4 != 0 {
			if p >= len(f.d) {
				return nil
			}
			dy := int(f.d[p])
			p++
			if fl&32 == 0 {
				dy = -dy
			}
			curY += dy
		} else if fl&32 == 0 {
			if p+2 > len(f.d) {
				return nil
			}
			curY += int(i16b(f.d, p))
			p += 2
		}
		ys[i] = curY
	}
	contours := make([][]ttfPt, 0, numContours)
	start := 0
	for _, end := range endPts {
		if end < start || end >= numPts {
			break
		}
		c := make([]ttfPt, 0, end-start+1)
		for i := start; i <= end; i++ {
			c = append(c, ttfPt{x: float64(xs[i]), y: float64(ys[i]), onCurve: flags[i]&1 != 0})
		}
		contours = append(contours, c)
		start = end + 1
	}
	return contours
}

func flattenQuad(x0, y0, cx, cy, x1, y1 float64, add func(float64, float64, float64, float64), depth int) {
	mx := (x0 + x1) * 0.5
	my := (y0 + y1) * 0.5
	dx := cx - mx
	dy := cy - my
	if depth >= 6 || dx*dx+dy*dy < 0.08 {
		add(x0, y0, x1, y1)
		return
	}
	x01, y01 := (x0+cx)*0.5, (y0+cy)*0.5
	x12, y12 := (cx+x1)*0.5, (cy+y1)*0.5
	xm, ym := (x01+x12)*0.5, (y01+y12)*0.5
	flattenQuad(x0, y0, x01, y01, xm, ym, add, depth+1)
	flattenQuad(xm, ym, x12, y12, x1, y1, add, depth+1)
}

func (f *Font) glyph(r rune, pxSize float64) *glyph {
	if f == nil || pxSize < 4 {
		return nil
	}
	key := (uint64(uint32(r)) << 24) | uint64(int(pxSize*4+0.5))
	fontsMu.Lock()
	if g, ok := f.cache[key]; ok {
		fontsMu.Unlock()
		return g
	}
	fontsMu.Unlock()

	gid := f.gid(r)
	contours := f.outline(gid, 0)
	if len(contours) == 0 {
		g := &glyph{id: key}
		fontsMu.Lock()
		f.cache[key] = g
		fontsMu.Unlock()
		return g
	}
	scale := pxSize / float64(f.upem)
	var edges []ttfEdge
	minX, minY := 1e9, 1e9
	maxX, maxY := -1e9, -1e9
	addSeg := func(ax, ay, bx, by float64) {
		if ax < minX {
			minX = ax
		}
		if bx < minX {
			minX = bx
		}
		if ax > maxX {
			maxX = ax
		}
		if bx > maxX {
			maxX = bx
		}
		if ay < minY {
			minY = ay
		}
		if by < minY {
			minY = by
		}
		if ay > maxY {
			maxY = ay
		}
		if by > maxY {
			maxY = by
		}
		if math.Abs(ay-by) < 1e-6 {
			return
		}
		if ay < by {
			edges = append(edges, ttfEdge{x0: ax, y0: ay, x1: bx, y1: by, dir: 1})
		} else {
			edges = append(edges, ttfEdge{x0: bx, y0: by, x1: ax, y1: ay, dir: -1})
		}
	}

	for _, ctr := range contours {
		n := len(ctr)
		if n < 2 {
			continue
		}
		// Scale and invert Y (screen Y goes down)
		pts := make([]ttfPt, n)
		for i, p := range ctr {
			pts[i] = ttfPt{x: p.x * scale, y: -p.y * scale, onCurve: p.onCurve}
		}
		// Find first on-curve point or synthesize midpoint
		var startX, startY float64
		startIdx := 0
		if pts[0].onCurve {
			startX, startY = pts[0].x, pts[0].y
			startIdx = 1
		} else if pts[n-1].onCurve {
			startX, startY = pts[n-1].x, pts[n-1].y
			startIdx = 0
		} else {
			startX = (pts[n-1].x + pts[0].x) * 0.5
			startY = (pts[n-1].y + pts[0].y) * 0.5
			startIdx = 0
		}
		cx, cy := startX, startY
		for k := 0; k < n; k++ {
			p := pts[(startIdx+k)%n]
			if p.onCurve {
				addSeg(cx, cy, p.x, p.y)
				cx, cy = p.x, p.y
			} else {
				next := pts[(startIdx+k+1)%n]
				var ex, ey float64
				if next.onCurve {
					ex, ey = next.x, next.y
					k++
				} else {
					ex, ey = (p.x+next.x)*0.5, (p.y+next.y)*0.5
				}
				flattenQuad(cx, cy, p.x, p.y, ex, ey, addSeg, 0)
				cx, cy = ex, ey
			}
		}
		if math.Hypot(cx-startX, cy-startY) > 1e-4 {
			addSeg(cx, cy, startX, startY)
		}
	}

	if len(edges) == 0 || minX >= maxX || minY >= maxY {
		g := &glyph{id: key}
		fontsMu.Lock()
		f.cache[key] = g
		fontsMu.Unlock()
		return g
	}

	ix0 := int(math.Floor(minX)) - 1
	iy0 := int(math.Floor(minY)) - 1
	ix1 := int(math.Ceil(maxX)) + 1
	iy1 := int(math.Ceil(maxY)) + 1
	gw := ix1 - ix0
	gh := iy1 - iy0
	if gw <= 0 || gh <= 0 || gw > 512 || gh > 512 {
		g := &glyph{id: key}
		fontsMu.Lock()
		f.cache[key] = g
		fontsMu.Unlock()
		return g
	}

	mask := make([]uint8, gw*gh)
	const subY = 4
	const subX = 4
	type hit struct {
		x   float64
		dir int
	}
	var hits []hit
	rowCov := make([]int, gw)

	for py := 0; py < gh; py++ {
		for i := range rowCov {
			rowCov[i] = 0
		}
		for sy := 0; sy < subY; sy++ {
			scanY := float64(iy0+py) + (float64(sy)+0.5)/float64(subY)
			hits = hits[:0]
			for _, e := range edges {
				if scanY >= e.y0 && scanY < e.y1 {
					t := (scanY - e.y0) / (e.y1 - e.y0)
					hx := e.x0 + (e.x1-e.x0)*t
					hits = append(hits, hit{x: hx, dir: e.dir})
				}
			}
			if len(hits) < 2 {
				continue
			}
			sort.Slice(hits, func(i, j int) bool { return hits[i].x < hits[j].x })
			winding := 0
			hi := 0
			for px := 0; px < gw; px++ {
				baseX := float64(ix0 + px)
				for sx := 0; sx < subX; sx++ {
					sampleX := baseX + (float64(sx)+0.5)/float64(subX)
					for hi < len(hits) && hits[hi].x <= sampleX {
						winding += hits[hi].dir
						hi++
					}
					if winding != 0 {
						rowCov[px]++
					}
				}
			}
		}
		off := py * gw
		for px := 0; px < gw; px++ {
			v := rowCov[px] * 255 / (subX * subY)
			if v > 255 {
				v = 255
			}
			mask[off+px] = uint8(v)
		}
	}

	g := &glyph{
		id: key,
		w:  gw,
		h:  gh,
		ox: ix0,
		oy: iy0,
		m:  mask,
	}
	fontsMu.Lock()
	f.cache[key] = g
	fontsMu.Unlock()
	return g
}

func textW(f *Font, s string, size float64) float64 {
	if f == nil {
		initFonts()
		f = fontReg
	}
	w := 0.0
	for _, r := range s {
		w += f.advance(r, size)
	}
	return w
}

func fit(f *Font, s string, size, maxW float64) string {
	if textW(f, s, size) <= maxW {
		return s
	}
	ell := "..."
	ew := textW(f, ell, size)
	if ew >= maxW {
		return ""
	}
	runes := []rune(s)
	w := 0.0
	for i, r := range runes {
		rw := f.advance(r, size)
		if w+rw+ew > maxW {
			return string(runes[:i]) + ell
		}
		w += rw
	}
	return s
}

// Text draws a string at baseline-adjusted top-left (x, y) in logical coordinates.
// align: 0=left, 1=center, 2=right.
func (c *Canvas) Text(f *Font, s string, x, y, size float64, col uint32, align int) {
	if s == "" || (col>>24) == 0 {
		return
	}
	if f == nil {
		initFonts()
		f = fontReg
	}
	if f == nil {
		return
	}
	if align == 1 {
		x -= textW(f, s, size) * 0.5
	} else if align == 2 {
		x -= textW(f, s, size)
	}
	pxSize := size * c.S
	curX := x * c.S
	baseY := (y + size*0.80) * c.S
	for _, r := range s {
		g := f.glyph(r, pxSize)
		if g != nil && g.w > 0 && g.h > 0 {
			gx0 := int(math.Round(curX)) + g.ox
			gy0 := int(math.Round(baseY)) + g.oy
			for gy := 0; gy < g.h; gy++ {
				yy := gy0 + gy
				if yy < c.clip.y0 || yy >= c.clip.y1 {
					continue
				}
				rowOff := gy * g.w
				for gx := 0; gx < g.w; gx++ {
					m := uint32(g.m[rowOff+gx])
					if m == 0 {
						continue
					}
					c.put(gx0+gx, yy, col, m)
				}
			}
		}
		curX += f.advance(r, pxSize)
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
