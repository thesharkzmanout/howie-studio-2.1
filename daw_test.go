package main

import (
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestDAWEngineAudioAndFX(t *testing.T) {
	proj := newDemoProject()
	eng := newHowieEngine(proj)
	eng.setPlaying(true)

	// Render 1 second of stereo audio at 48 kHz
	buf := make([]float32, dawSampleRate*2)
	eng.Render(buf)

	var sumSq float64
	var peak float64
	for i, s := range buf {
		v := float64(s)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("non-finite sample at index %d: %v", i, v)
		}
		a := math.Abs(v)
		if a > peak {
			peak = a
		}
		sumSq += v * v
	}
	rms := math.Sqrt(sumSq / float64(len(buf)))
	if rms < 0.02 {
		t.Fatalf("expected audible demo song RMS >= 0.02, got %.5f", rms)
	}
	if peak > 1.001 {
		t.Fatalf("master limiter failed to contain peak <= 1.0: got %.4f", peak)
	}

	// Test live audition across all 4 drum kits and synth presets
	for kit := 0; kit < 4; kit++ {
		for pad := 0; pad < dawDrumPads; pad++ {
			eng.triggerDrum(1, kit, pad, 0.9)
		}
	}
	eng.triggerNote(4, 60, 0.9, -1)
	eng.Render(buf[:2048*2])
	eng.releaseNote(4, 60)
	eng.Render(buf[:2048*2])
}

func TestDAWProjectAndWAVRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	proj := newDemoProject()
	projPath := filepath.Join(tmp, "test_beat.howie")
	if err := saveHowieProject(projPath, proj); err != nil {
		t.Fatalf("saveHowieProject failed: %v", err)
	}
	loaded, err := loadHowieProject(projPath)
	if err != nil {
		t.Fatalf("loadHowieProject failed: %v", err)
	}
	if loaded.Name != proj.Name || loaded.BPM != proj.BPM || len(loaded.Tracks) != len(proj.Tracks) {
		t.Fatalf("project round-trip mismatch: got name=%q bpm=%v tracks=%d", loaded.Name, loaded.BPM, len(loaded.Tracks))
	}

	// Offline WAV mixdown export & re-import
	wavPath := filepath.Join(tmp, "mixdown.wav")
	if err := exportMixdownWAV(wavPath, proj); err != nil {
		t.Fatalf("exportMixdownWAV failed: %v", err)
	}
	raw, err := os.ReadFile(wavPath)
	if err != nil {
		t.Fatalf("read exported wav failed: %v", err)
	}
	L, R, rate, err := readWAV(raw)
	if err != nil {
		t.Fatalf("readWAV failed: %v", err)
	}
	if rate != dawSampleRate || len(L) < dawSampleRate*4 || len(L) != len(R) {
		t.Fatalf("unexpected exported WAV: rate=%d lenL=%d lenR=%d", rate, len(L), len(R))
	}
	var pk float32
	for _, s := range L {
		if a := float32(math.Abs(float64(s))); a > pk {
			pk = a
		}
	}
	if pk < 0.1 {
		t.Fatalf("exported WAV appears silent (peak=%v)", pk)
	}
}

func TestDAWUIRenderingAndRaceSafety(t *testing.T) {
	initFonts()
	if fontReg == nil || fontBold == nil {
		t.Fatalf("embedded Fira Sans fonts failed to load")
	}
	if w := textW(fontBold, "Howie Studio", 16); w < 60 {
		t.Fatalf("unexpected font text width: %.2f", w)
	}

	proj := newDemoProject()
	eng := newHowieEngine(proj)
	eng.setPlaying(true)
	ui := newHowieStudioUI(eng, nil)
	c := newCanvas(1280, 800, 1.0)

	// Concurrently render audio while interacting with all UI tabs and themes
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		blk := make([]float32, 256*2)
		for {
			select {
			case <-stop:
				return
			default:
				eng.Render(blk)
			}
		}
	}()

	tabs := []EditorTab{TabPianoRoll, TabDrums, TabMixer, TabFX, TabSynth}
	for _, thm := range themes {
		ui.applyTheme(thm.id)
		for _, tb := range tabs {
			ui.showHome = false
			ui.tab = tb
			ui.Draw(c)
		}
		ui.showHome = true
		ui.Draw(c)
	}
	// Simulate keyboard playing + transport toggle
	ui.HandleEvent(UIEvent{Kind: EvKeyDown, Key: "q"})
	ui.HandleEvent(UIEvent{Kind: EvKeyUp, Key: "q"})
	ui.HandleEvent(UIEvent{Kind: EvKeyDown, Key: "space"})
	ui.Draw(c)

	close(stop)
	wg.Wait()

	// Verify rendered framebuffer is non-blank (contains multiple distinct colors)
	seen := map[uint32]struct{}{}
	for i := 0; i < len(c.Pix); i += 17 {
		seen[c.Pix[i]] = struct{}{}
		if len(seen) > 32 {
			break
		}
	}
	if len(seen) <= 32 {
		t.Fatalf("rendered UI appears blank or flat: only %d colors sampled", len(seen))
	}
}
