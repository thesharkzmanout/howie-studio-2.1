// Unified Howie Studio entrypoint supporting desktop GUI and CLI verification/render modes.
// Platforms: darwin, linux, windows
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	setTheme()
	initFonts()

	var openPath string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--version", "-v":
			sp := getSprite(mascotSprite)
			w, h := 0, 0
			if sp != nil {
				w, h = sp.w, sp.h
			}
			fmt.Printf("%s v%s — theme=%q (accent=#%06x), mascot=%dx%d\n",
				appName, appVersion, cfg.Theme, cCyan&0xffffff, w, h)
			return
		case "--screenshot":
			outDir := "."
			if i+1 < len(args) {
				outDir = args[i+1]
				i++
			}
			if err := renderAllScreenshots(outDir); err != nil {
				fmt.Fprintf(os.Stderr, "screenshot error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Saved screenshots to %s\n", outDir)
			return
		case "--export-demo":
			outPath := "howie_demo.wav"
			if i+1 < len(args) {
				outPath = args[i+1]
				i++
			}
			if err := exportMixdownWAV(outPath, newDemoProject()); err != nil {
				fmt.Fprintf(os.Stderr, "export error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Exported demo WAV to %s\n", outPath)
			return
		default:
			if !strings.HasPrefix(args[i], "-") && strings.HasSuffix(strings.ToLower(args[i]), projectExt) {
				openPath = args[i]
			}
		}
	}

	proj := newDemoProject()
	if openPath != "" {
		if loaded, err := loadHowieProject(openPath); err == nil {
			proj = loaded
		}
	}
	eng := newHowieEngine(proj)
	if err := runPlatformApp(eng, openPath); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", appName, err)
		os.Exit(1)
	}
}

func saveCanvasPNG(path string, c *Canvas) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			px := c.Pix[y*c.W+x]
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((px >> 16) & 0xff),
				G: uint8((px >> 8) & 0xff),
				B: uint8(px & 0xff),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func renderAllScreenshots(dir string) error {
	proj := newDemoProject()
	eng := newHowieEngine(proj)
	// Render a short audio burst so meters show real signal activity
	eng.setPlaying(true)
	buf := make([]float32, 4096*2)
	eng.Render(buf)

	ui := newHowieStudioUI(eng, nil)
	c := newCanvas(1280, 800, 1.0)

	shots := []struct {
		name  string
		setup func()
	}{
		{"01_pianoroll.png", func() { ui.showHome = false; ui.tab = TabPianoRoll; ui.selTrack = 3; ui.applyTheme("howie") }},
		{"02_drums.png", func() { ui.showHome = false; ui.tab = TabDrums; ui.selTrack = 0 }},
		{"03_mixer.png", func() { ui.showHome = false; ui.tab = TabMixer }},
		{"04_fx_rack.png", func() { ui.showHome = false; ui.tab = TabFX; ui.selTrack = 3; ui.fxMaster = false }},
		{"05_synth.png", func() { ui.showHome = false; ui.tab = TabSynth; ui.selTrack = 3 }},
		{"06_home_themes.png", func() { ui.showHome = true }},
		{"07_reef_theme.png", func() { ui.showHome = false; ui.tab = TabPianoRoll; ui.applyTheme("reef") }},
	}
	for _, s := range shots {
		s.setup()
		ui.Draw(c)
		if err := saveCanvasPNG(filepath.Join(dir, s.name), c); err != nil {
			return err
		}
	}
	return nil
}
