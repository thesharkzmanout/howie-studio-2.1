// Howie Studio mascot sprite loader (Widemouth Howie embedded artwork)
// Platforms: darwin, linux, windows
package main

import (
	"bytes"
	"image/png"
	"math"
	"sync"
)

// main.sprite (size: 48 bytes, platforms: darwin, linux, windows)
type sprite struct {
	w   int             // +0x0
	h   int             // +0x8
	px  []float32       // +0x10
	mem map[int]*scaled // +0x28
}

var (
	spritesMu sync.RWMutex
	sprites   = map[string]*sprite{}
)

// getSprite loads a cached RGBA float32 mascot sprite from embedded assets/.
func getSprite(name string) *sprite {
	spritesMu.RLock()
	if s := sprites[name]; s != nil {
		spritesMu.RUnlock()
		return s
	}
	spritesMu.RUnlock()

	b, err := assets.ReadFile("assets/" + name + ".png")
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	rect := img.Bounds()
	w, h := rect.Dx(), rect.Dy()
	s := &sprite{
		w:   w,
		h:   h,
		px:  make([]float32, w*h*4),
		mem: map[int]*scaled{},
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bl, a := img.At(rect.Min.X+x, rect.Min.Y+y).RGBA()
			i := (y*w + x) * 4
			s.px[i+0] = float32(r) / 257.0
			s.px[i+1] = float32(g) / 257.0
			s.px[i+2] = float32(bl) / 257.0
			s.px[i+3] = float32(a) / 257.0
		}
	}

	spritesMu.Lock()
	if existing := sprites[name]; existing != nil {
		spritesMu.Unlock()
		return existing
	}
	sprites[name] = s
	spritesMu.Unlock()
	return s
}

// Sprite draws a cached RGBA mascot sprite scaled into (x, y, w, h) with bilinear filtering.
func (c *Canvas) Sprite(name string, x, y, w, h, opacity float64) {
	if w <= 0 || h <= 0 || opacity <= 0 {
		return
	}
	sp := getSprite(name)
	if sp == nil || sp.w <= 0 || sp.h <= 0 {
		return
	}
	if opacity > 1 {
		opacity = 1
	}
	px, py, pw, ph := x*c.S, y*c.S, w*c.S, h*c.S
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
	sxScale := float64(sp.w) / pw
	syScale := float64(sp.h) / ph
	for yy := y0; yy < y1; yy++ {
		sy := (float64(yy)+0.5-py)*syScale - 0.5
		iy0 := int(math.Floor(sy))
		fy := sy - float64(iy0)
		iy1 := iy0 + 1
		if iy0 < 0 {
			iy0 = 0
		}
		if iy0 >= sp.h {
			iy0 = sp.h - 1
		}
		if iy1 < 0 {
			iy1 = 0
		}
		if iy1 >= sp.h {
			iy1 = sp.h - 1
		}
		for xx := x0; xx < x1; xx++ {
			sx := (float64(xx)+0.5-px)*sxScale - 0.5
			ix0 := int(math.Floor(sx))
			fx := sx - float64(ix0)
			ix1 := ix0 + 1
			if ix0 < 0 {
				ix0 = 0
			}
			if ix0 >= sp.w {
				ix0 = sp.w - 1
			}
			if ix1 < 0 {
				ix1 = 0
			}
			if ix1 >= sp.w {
				ix1 = sp.w - 1
			}
			i00 := (iy0*sp.w + ix0) * 4
			i10 := (iy0*sp.w + ix1) * 4
			i01 := (iy1*sp.w + ix0) * 4
			i11 := (iy1*sp.w + ix1) * 4
			w00 := (1 - fx) * (1 - fy)
			w10 := fx * (1 - fy)
			w01 := (1 - fx) * fy
			w11 := fx * fy
			pr := float64(sp.px[i00+0])*w00 + float64(sp.px[i10+0])*w10 + float64(sp.px[i01+0])*w01 + float64(sp.px[i11+0])*w11
			pg := float64(sp.px[i00+1])*w00 + float64(sp.px[i10+1])*w10 + float64(sp.px[i01+1])*w01 + float64(sp.px[i11+1])*w11
			pb := float64(sp.px[i00+2])*w00 + float64(sp.px[i10+2])*w10 + float64(sp.px[i01+2])*w01 + float64(sp.px[i11+2])*w11
			pa := float64(sp.px[i00+3])*w00 + float64(sp.px[i10+3])*w10 + float64(sp.px[i01+3])*w01 + float64(sp.px[i11+3])*w11
			ea := pa * opacity
			if ea < 1 {
				continue
			}
			// sp.px is premultiplied (0..255); unpremultiply RGB cleanly
			invA := 255.0 / pa
			if pa < 1 {
				invA = 0
			}
			r := uint32(clamp(pr*invA+0.5, 0, 255))
			g := uint32(clamp(pg*invA+0.5, 0, 255))
			b := uint32(clamp(pb*invA+0.5, 0, 255))
			a := uint32(clamp(ea+0.5, 0, 255))
			idx := yy*c.W + xx
			c.Pix[idx] = blend(c.Pix[idx], 0xff000000|(r<<16)|(g<<8)|b, a)
		}
	}
}
