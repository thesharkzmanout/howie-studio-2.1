// Howie Studio mascot sprite loader (Widemouth Howie embedded artwork)
// Platforms: darwin, linux, windows
package main

import (
	"bytes"
	"image/png"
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

// ============================================================================
// Remaining Mascot Renderer Functions
// ============================================================================
// [LIFTED] main.getSprite
// TODO(lift) main.(*sprite).at
// TODO(lift) main.(*Canvas).Sprite
// TODO(lift) main.(*Canvas).stamp
// TODO(lift) main.(*App).howieMascot
