// Howie Studio full interactive DAW user interface (software-rendered via gfx.go + theme.go).
// Platforms: darwin, linux, windows
package main

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type EditorTab int

const (
	TabPianoRoll EditorTab = iota
	TabDrums
	TabMixer
	TabFX
	TabSynth
)

type uiRect struct {
	x, y, w, h float64
}

func (r uiRect) has(px, py float64) bool {
	return px >= r.x && px < r.x+r.w && py >= r.y && py < r.y+r.h
}

type dragKind int

const (
	dragNone dragKind = iota
	dragBPM
	dragRuler
	dragTrackVol
	dragTrackPan
	dragMasterVol
	dragSlider
	dragNoteMove
	dragNoteResize
)

type HowieStudioUI struct {
	eng          *HowieEngine
	dialogs      HostDialogs
	logW, logH   float64
	mx, my       float64
	mouseDown    bool
	showHome     bool
	tab          EditorTab
	selTrack     int // index in proj.Tracks
	fxMaster     bool
	snapDiv      float64 // beats: 1.0, 0.5, 0.25
	prTopPitch   int     // top visible MIDI pitch in piano roll
	heldKeys     map[string]int
	pressedPitch int
	statusMsg    string
	statusAt     time.Time
	savePath     string
	dirty        bool

	// Active drag state
	drag         dragKind
	dragTrackIdx int
	dragNoteIdx  int
	dragStartX   float64
	dragStartY   float64
	dragStartVal float64
	dragMin      float64
	dragMax      float64
	dragPtr      *float64
	dragRect     uiRect
	dragBeatOff  float64

	// Interactive hit regions rebuilt every frame
	buttons []uiButton
	sliders []uiSlider
}

type uiButton struct {
	r     uiRect
	onTap func(btn int)
}

type uiSlider struct {
	r        uiRect
	vertical bool
	ptr      *float64
	min, max float64
	onChange func(v float64)
}

func newHowieStudioUI(eng *HowieEngine, dialogs HostDialogs) *HowieStudioUI {
	initFonts()
	if eng == nil {
		eng = newHowieEngine(newDemoProject())
	}
	cfg.Theme = eng.proj.ThemeID
	setTheme()
	return &HowieStudioUI{
		eng:          eng,
		dialogs:      dialogs,
		logW:         1280,
		logH:         800,
		showHome:     false,
		tab:          TabPianoRoll,
		selTrack:     3, // Shark Pluck selected initially so Piano Roll is rich immediately
		snapDiv:      0.25,
		prTopPitch:   84, // C6 at top
		heldKeys:     map[string]int{},
		pressedPitch: -1,
		statusMsg:    "Ready — press SPACE to play \"Howie's Reef Beat\" • Z-M / Q-P plays live keys",
		statusAt:     time.Now(),
		dirty:        true,
	}
}

func (u *HowieStudioUI) setStatus(msg string) {
	u.statusMsg = msg
	u.statusAt = time.Now()
	u.dirty = true
}

func (u *HowieStudioUI) currentTrack() *HowieTrack {
	p := u.eng.proj
	if p == nil || len(p.Tracks) == 0 {
		return nil
	}
	if u.selTrack < 0 {
		u.selTrack = 0
	}
	if u.selTrack >= len(p.Tracks) {
		u.selTrack = len(p.Tracks) - 1
	}
	return p.Tracks[u.selTrack]
}

func (u *HowieStudioUI) cycleTheme() {
	idx := 0
	for i, thm := range themes {
		if look0 != nil && thm.id == look0.id {
			idx = (i + 1) % len(themes)
			break
		}
	}
	u.applyTheme(themes[idx].id)
}

func (u *HowieStudioUI) applyTheme(id string) {
	cfg.Theme = id
	if u.eng.proj != nil {
		u.eng.proj.ThemeID = id
	}
	setTheme()
	name := id
	if look0 != nil {
		name = look0.name
	}
	u.setStatus("Theme switched to " + name)
}

// QWERTY musical keyboard mapping (C3..E5)
var qwertyNotes = map[string]int{
	"z": 48, "s": 49, "x": 50, "d": 51, "c": 52, "v": 53, "g": 54, "b": 55, "h": 56, "n": 57, "j": 58, "m": 59,
	"q": 60, "2": 61, "w": 62, "3": 63, "e": 64, "r": 65, "5": 66, "t": 67, "6": 68, "y": 69, "7": 70, "u": 71, "i": 72,
}

func (u *HowieStudioUI) HandleEvent(ev UIEvent) {
	u.dirty = true
	switch ev.Kind {
	case EvResize:
		if ev.Scale <= 0 {
			ev.Scale = 1
		}
		if ev.W > 0 && ev.H > 0 {
			u.logW = float64(ev.W) / ev.Scale
			u.logH = float64(ev.H) / ev.Scale
		}
	case EvMouseMove:
		u.mx, u.my = ev.X, ev.Y
		u.handleDrag(ev.X, ev.Y)
	case EvMouseUp:
		u.mouseDown = false
		u.drag = dragNone
		u.dragPtr = nil
		if u.pressedPitch >= 0 {
			if tr := u.currentTrack(); tr != nil {
				u.eng.releaseNote(tr.ID, u.pressedPitch)
			}
			u.pressedPitch = -1
		}
	case EvMouseDown:
		u.mx, u.my = ev.X, ev.Y
		u.mouseDown = true
		u.handleClick(ev.X, ev.Y, ev.Button, ev.Shift)
	case EvScroll:
		if !u.showHome && u.tab == TabPianoRoll {
			delta := int(math.Round(ev.DY))
			if delta == 0 && ev.DY != 0 {
				if ev.DY > 0 {
					delta = 1
				} else {
					delta = -1
				}
			}
			u.prTopPitch += delta * 2
			if u.prTopPitch < 48 {
				u.prTopPitch = 48
			}
			if u.prTopPitch > 96 {
				u.prTopPitch = 96
			}
		}
	case EvKeyDown:
		k := strings.ToLower(ev.Key)
		if ev.Ctrl {
			switch k {
			case "s":
				u.actionSave()
				return
			case "o":
				u.actionOpen()
				return
			case "e":
				u.actionExportWAV()
				return
			}
		}
		switch k {
		case "space":
			u.eng.mu.Lock()
			next := !u.eng.playing
			u.eng.mu.Unlock()
			u.eng.setPlaying(next)
			if next {
				u.setStatus("Playing " + u.eng.proj.Name)
			} else {
				u.setStatus("Paused")
			}
			return
		case "enter", "return":
			u.eng.stopAndRewind()
			u.setStatus("Stopped & rewound to Bar 1")
			return
		case "escape":
			if u.showHome {
				u.showHome = false
			} else {
				u.eng.stopAndRewind()
			}
			return
		}
		// Single-key shortcuts when not holding Ctrl
		if !ev.Ctrl {
			if k == "l" {
				u.eng.mu.Lock()
				u.eng.proj.LoopOn = !u.eng.proj.LoopOn
				on := u.eng.proj.LoopOn
				u.eng.mu.Unlock()
				if on {
					u.setStatus("Loop ON")
				} else {
					u.setStatus("Loop OFF")
				}
				return
			}
			if k == "k" {
				u.eng.mu.Lock()
				u.eng.metronome = !u.eng.metronome
				on := u.eng.metronome
				u.eng.mu.Unlock()
				if on {
					u.setStatus("Metronome ON")
				} else {
					u.setStatus("Metronome OFF")
				}
				return
			}
			if k == "f1" {
				u.showHome = !u.showHome
				return
			}
			if pitch, ok := qwertyNotes[k]; ok {
				if _, already := u.heldKeys[k]; !already {
					tr := u.currentTrack()
					if tr != nil {
						if tr.Kind == TrackDrums {
							pad := (pitch - 48) % dawDrumPads
							if pad < 0 {
								pad += dawDrumPads
							}
							u.eng.triggerDrum(tr.ID, tr.DrumKit, pad, 0.9)
							u.heldKeys[k] = pitch
						} else {
							u.eng.triggerNote(tr.ID, pitch, 0.85, -1)
							u.heldKeys[k] = pitch
						}
					}
				}
			}
		}
	case EvKeyUp:
		k := strings.ToLower(ev.Key)
		if pitch, ok := u.heldKeys[k]; ok {
			delete(u.heldKeys, k)
			if tr := u.currentTrack(); tr != nil && tr.Kind != TrackDrums {
				u.eng.releaseNote(tr.ID, pitch)
			}
		}
	}
}

func (u *HowieStudioUI) handleDrag(x, y float64) {
	switch u.drag {
	case dragBPM:
		dy := u.dragStartY - y
		u.eng.mu.Lock()
		u.eng.proj.BPM = math.Round(clamp(u.dragStartVal+dy*0.4, 50, 220))
		bpm := u.eng.proj.BPM
		u.eng.mu.Unlock()
		u.setStatus(fmt.Sprintf("Tempo: %.0f BPM", bpm))
	case dragRuler:
		if u.dragRect.w > 1 {
			t := clamp((x-u.dragRect.x)/u.dragRect.w, 0, 1)
			totalBeats := float64(u.eng.proj.Bars) * 4.0
			u.eng.seekBeat(t * totalBeats)
		}
	case dragSlider:
		if u.dragPtr != nil {
			var t float64
			if u.dragRect.h > u.dragRect.w {
				// vertical fader (bottom = min, top = max)
				t = 1.0 - (y-u.dragRect.y)/math.Max(1, u.dragRect.h)
			} else {
				t = (x - u.dragRect.x) / math.Max(1, u.dragRect.w)
			}
			val := u.dragMin + clamp(t, 0, 1)*(u.dragMax-u.dragMin)
			u.eng.mu.Lock()
			*u.dragPtr = val
			u.eng.mu.Unlock()
		}
	case dragNoteMove:
		tr := u.currentTrack()
		if tr != nil && u.dragNoteIdx >= 0 && u.dragNoteIdx < len(tr.Notes) && u.dragRect.w > 1 {
			totalBeats := float64(u.eng.proj.Bars) * 4.0
			rawBeat := (x-u.dragRect.x)/u.dragRect.w*totalBeats - u.dragBeatOff
			snapped := math.Round(rawBeat/u.snapDiv) * u.snapDiv
			if snapped < 0 {
				snapped = 0
			}
			if snapped > totalBeats-u.snapDiv {
				snapped = totalBeats - u.snapDiv
			}
			rowH := u.dragRect.h / 24.0
			pitch := u.prTopPitch - int(math.Floor((y-u.dragRect.y)/rowH))
			pitch = int(clamp(float64(pitch), 24, 96))
			u.eng.mu.Lock()
			tr.Notes[u.dragNoteIdx].Start = snapped
			tr.Notes[u.dragNoteIdx].Pitch = pitch
			u.eng.mu.Unlock()
		}
	case dragNoteResize:
		tr := u.currentTrack()
		if tr != nil && u.dragNoteIdx >= 0 && u.dragNoteIdx < len(tr.Notes) && u.dragRect.w > 1 {
			totalBeats := float64(u.eng.proj.Bars) * 4.0
			curBeat := (x - u.dragRect.x) / u.dragRect.w * totalBeats
			dur := curBeat - tr.Notes[u.dragNoteIdx].Start
			dur = math.Round(dur/u.snapDiv) * u.snapDiv
			if dur < u.snapDiv {
				dur = u.snapDiv
			}
			u.eng.mu.Lock()
			tr.Notes[u.dragNoteIdx].Dur = dur
			u.eng.mu.Unlock()
		}
	}
}

func (u *HowieStudioUI) handleClick(x, y float64, btn int, shift bool) {
	// Check sliders first (most specific)
	for i := len(u.sliders) - 1; i >= 0; i-- {
		s := u.sliders[i]
		if s.r.has(x, y) && btn == 1 {
			u.drag = dragSlider
			u.dragPtr = s.ptr
			u.dragMin = s.min
			u.dragMax = s.max
			u.dragRect = s.r
			u.handleDrag(x, y)
			if s.onChange != nil && s.ptr != nil {
				s.onChange(*s.ptr)
			}
			return
		}
	}
	// Check buttons in reverse draw order
	for i := len(u.buttons) - 1; i >= 0; i-- {
		b := u.buttons[i]
		if b.r.has(x, y) {
			if b.onTap != nil {
				b.onTap(btn)
			}
			return
		}
	}
}

func (u *HowieStudioUI) addBtn(r uiRect, fn func(btn int)) {
	u.buttons = append(u.buttons, uiButton{r: r, onTap: fn})
}

func (u *HowieStudioUI) addSlider(r uiRect, vertical bool, ptr *float64, min, max float64) {
	u.sliders = append(u.sliders, uiSlider{r: r, vertical: vertical, ptr: ptr, min: min, max: max})
}

// File actions
func (u *HowieStudioUI) actionSave() {
	path := u.savePath
	if u.dialogs != nil {
		defName := strings.ReplaceAll(u.eng.proj.Name, " ", "_") + projectExt
		if picked, ok := u.dialogs.SaveFile("Save Howie Studio Project", defName, "howie"); ok && picked != "" {
			path = picked
		}
	}
	if path == "" {
		safe := strings.ReplaceAll(u.eng.proj.Name, " ", "_")
		path = filepath.Join(howieProjectsDir(), safe+projectExt)
	}
	u.eng.mu.Lock()
	err := saveHowieProject(path, u.eng.proj)
	u.eng.mu.Unlock()
	if err != nil {
		u.setStatus("Save error: " + err.Error())
		return
	}
	u.savePath = path
	u.setStatus("Saved project to " + path)
}

func (u *HowieStudioUI) actionOpen() {
	if u.dialogs == nil {
		u.setStatus("Open file dialog unavailable in headless mode")
		return
	}
	path, ok := u.dialogs.OpenFile("Open Howie Studio Project", "howie")
	if !ok || path == "" {
		return
	}
	proj, err := loadHowieProject(path)
	if err != nil {
		u.setStatus("Open failed: " + err.Error())
		return
	}
	u.eng.setProject(proj)
	u.savePath = path
	u.selTrack = 0
	if proj.ThemeID != "" {
		u.applyTheme(proj.ThemeID)
	}
	u.showHome = false
	u.setStatus("Opened " + filepath.Base(path))
}

func (u *HowieStudioUI) actionImportAudio() {
	if u.dialogs == nil {
		u.setStatus("Audio import requires a desktop file dialog")
		return
	}
	path, ok := u.dialogs.OpenFile("Import WAV or AIFF Audio", "wav,aiff,aif")
	if !ok || path == "" {
		return
	}
	clip, err := loadAudioClip(path, 0)
	if err != nil {
		u.setStatus("Audio import failed: " + err.Error())
		return
	}
	u.eng.mu.Lock()
	nextID := len(u.eng.proj.Tracks) + 1
	for _, t := range u.eng.proj.Tracks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}
	tr := newTrack(nextID, strings.TrimSuffix(clip.Name, filepath.Ext(clip.Name)), TrackAudio)
	tr.Clips = []*HowieAudioClip{clip}
	u.eng.proj.Tracks = append(u.eng.proj.Tracks, tr)
	u.selTrack = len(u.eng.proj.Tracks) - 1
	u.eng.mu.Unlock()
	u.setStatus("Imported audio clip: " + clip.Name)
}

func (u *HowieStudioUI) actionExportWAV() {
	path := ""
	if u.dialogs != nil {
		defName := strings.ReplaceAll(u.eng.proj.Name, " ", "_") + ".wav"
		if picked, ok := u.dialogs.SaveFile("Export Stereo WAV Mixdown", defName, "wav"); ok && picked != "" {
			path = picked
		}
	}
	if path == "" {
		safe := strings.ReplaceAll(u.eng.proj.Name, " ", "_")
		path = filepath.Join(howieProjectsDir(), safe+"_mixdown.wav")
	}
	u.eng.mu.Lock()
	proj := u.eng.proj
	u.eng.mu.Unlock()
	if err := exportMixdownWAV(path, proj); err != nil {
		u.setStatus("Export failed: " + err.Error())
		return
	}
	u.setStatus("Exported 48 kHz WAV mixdown to " + path)
}

func (u *HowieStudioUI) addNewTrack(kind TrackKind) {
	u.eng.mu.Lock()
	defer u.eng.mu.Unlock()
	nextID := len(u.eng.proj.Tracks) + 1
	for _, t := range u.eng.proj.Tracks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}
	label := "Synth"
	switch kind {
	case TrackDrums:
		label = "Drums"
	case TrackBass:
		label = "808 Bass"
	case TrackAudio:
		label = "Audio"
	}
	tr := newTrack(nextID, fmt.Sprintf("%s %d", label, nextID), kind)
	if kind == TrackDrums {
		tr.Steps[0][0], tr.Steps[0][8] = 0.9, 0.9
		tr.Steps[1][4], tr.Steps[1][12] = 0.85, 0.85
		u.tab = TabDrums
	} else if kind == TrackSynth || kind == TrackBass {
		u.tab = TabPianoRoll
	}
	u.eng.proj.Tracks = append(u.eng.proj.Tracks, tr)
	u.selTrack = len(u.eng.proj.Tracks) - 1
	u.statusMsg = "Added track: " + tr.Name
}

// ============================================================================
// Main Draw Entrypoint
// ============================================================================

func (u *HowieStudioUI) Draw(c *Canvas) {
	initFonts()
	u.buttons = u.buttons[:0]
	u.sliders = u.sliders[:0]

	w := float64(c.W) / c.S
	h := float64(c.H) / c.S
	u.logW, u.logH = w, h

	c.Clear(cBone)

	// Top Transport Bar (always visible)
	const topH = 54.0
	const statusH = 24.0
	u.drawTopBar(c, 0, 0, w, topH)

	if u.showHome {
		u.drawHomeView(c, 0, topH, w, h-topH-statusH)
	} else {
		workH := h - topH - statusH
		arrH := math.Round(workH * 0.48)
		if arrH < 180 {
			arrH = 180
		}
		edH := workH - arrH
		u.drawArrangement(c, 0, topH, w, arrH)
		u.drawBottomEditor(c, 0, topH+arrH, w, edH)
	}

	u.drawStatusBar(c, 0, h-statusH, w, statusH)
}

func (u *HowieStudioUI) drawPillButton(c *Canvas, r uiRect, label string, active bool, accent uint32, fn func(btn int)) {
	hov := r.has(u.mx, u.my)
	bg := cFace
	fg := cInk
	edge := cEdge
	if active {
		bg = accent
		if bright(accent) > 0.42 {
			fg = 0xff111318
		} else {
			fg = 0xffffffff
		}
		edge = accent
	} else if hov {
		bg = mixc(cFace, cInk, 0.08)
		edge = mixc(cEdge, cCyan, 0.45)
	}
	c.Panel(r.x, r.y, r.w, r.h, 6, bg, edge)
	c.Text(fontMed, fit(fontMed, label, 12, r.w-10), r.x+r.w*0.5, r.y+(r.h-12)*0.5-1, 12, fg, 1)
	u.addBtn(r, fn)
}

func (u *HowieStudioUI) drawHSlider(c *Canvas, r uiRect, ptr *float64, min, max float64, col uint32) {
	val := min
	if ptr != nil {
		val = *ptr
	}
	t := clamp((val-min)/math.Max(1e-6, max-min), 0, 1)
	cy := r.y + r.h*0.5
	c.RRect(r.x, cy-3, r.w, 6, 3, cField)
	fillW := r.w * t
	if fillW > 1 {
		c.RRect(r.x, cy-3, fillW, 6, 3, col)
	}
	kx := r.x + fillW
	c.Circle(kx, cy, 5.5, cThumb)
	c.Circle(kx, cy, 2.5, col)
	u.addSlider(r, false, ptr, min, max)
}

func (u *HowieStudioUI) drawMeterH(c *Canvas, x, y, w, h float64, lvl, hold float32) {
	c.RRect(x, y, w, h, 2, cField)
	lv := clamp(float64(lvl), 0, 1)
	if lv > 0.01 {
		fw := w * lv
		col := cGreen
		if lv > 0.85 {
			col = cRed
		} else if lv > 0.65 {
			col = cAmber
		}
		c.RRect(x, y, fw, h, 2, col)
	}
	hd := clamp(float64(hold), 0, 1)
	if hd > 0.05 {
		c.Rect(x+w*hd-1, y, 2, h, cInk)
	}
}

func (u *HowieStudioUI) drawMeterV(c *Canvas, x, y, w, h float64, lvl, hold float32) {
	c.RRect(x, y, w, h, 2, cField)
	lv := clamp(float64(lvl), 0, 1)
	if lv > 0.01 {
		fh := h * lv
		col := cGreen
		if lv > 0.85 {
			col = cRed
		} else if lv > 0.65 {
			col = cAmber
		}
		c.RRect(x, y+h-fh, w, fh, 2, col)
	}
	hd := clamp(float64(hold), 0, 1)
	if hd > 0.05 {
		c.Rect(x, y+h*(1-hd), w, 2, cInk)
	}
}

func (u *HowieStudioUI) drawTopBar(c *Canvas, x, y, w, h float64) {
	c.Shade(x, y, w, h, mixc(cBar, cRaise, 0.25), cBar)
	c.HLine(x, y+h-1, w, cEdge)

	// Brand badge with Widemouth Howie head sprite
	c.Sprite(mascotHead, x+10, y+9, 36, 36, 1.0)
	c.Text(fontBold, appName, x+52, y+10, 16, cInk, 0)
	c.Text(fontReg, "v"+appVersion, x+52, y+30, 11, cCyan, 0)

	// Home toggle
	u.drawPillButton(c, uiRect{x + 170, y + 12, 62, 30}, "Home", u.showHome, cCyan, func(int) {
		u.showHome = !u.showHome
	})

	// Snapshot engine transport state
	u.eng.mu.Lock()
	playing := u.eng.playing
	loopOn := u.eng.proj.LoopOn
	metro := u.eng.metronome
	beatPos := u.eng.beatPos
	bpm := u.eng.proj.BPM
	mMeter := u.eng.masterMeter
	u.eng.mu.Unlock()

	// Right cluster: File buttons + Theme picker + Master Meter
	rx := w - 12
	// Master Meter
	mW := 82.0
	rx -= mW
	c.Text(fontReg, "OUT", rx, y+7, 9, cInk3, 0)
	u.drawMeterH(c, rx, y+21, mW, 8, mMeter.peakL, mMeter.holdL)
	u.drawMeterH(c, rx, y+32, mW, 8, mMeter.peakR, mMeter.holdR)

	// Theme pill
	rx -= 100
	themeName := "Howie"
	if look0 != nil {
		themeName = look0.name
	}
	tR := uiRect{rx, y + 12, 92, 30}
	u.drawPillButton(c, tR, "  "+themeName, false, cCyan, func(int) { u.cycleTheme() })
	c.Circle(tR.x+14, tR.y+15, 5, cCyan)

	// Export WAV
	rx -= 90
	u.drawPillButton(c, uiRect{rx, y + 12, 82, 30}, "Export WAV", false, cCyan, func(int) { u.actionExportWAV() })

	// Save / Open
	rx -= 58
	u.drawPillButton(c, uiRect{rx, y + 12, 50, 30}, "Save", false, cCyan, func(int) { u.actionSave() })
	rx -= 58
	u.drawPillButton(c, uiRect{rx, y + 12, 50, 30}, "Open", false, cCyan, func(int) { u.actionOpen() })

	// Transport cluster centered inside remaining space between Home (x+242) and Open (rx-10)
	const transW = 424.0
	cx := x + 244 + ((rx - 10) - (x + 244) - transW)*0.5
	if cx < x+242 {
		cx = x + 242
	}
	playLabel := "Play"
	if playing {
		playLabel = "Pause"
	}
	u.drawPillButton(c, uiRect{cx, y + 11, 66, 32}, playLabel, playing, cCyan, func(int) {
		u.eng.setPlaying(!playing)
	})
	u.drawPillButton(c, uiRect{cx + 72, y + 11, 52, 32}, "Stop", false, cRed, func(int) {
		u.eng.stopAndRewind()
	})
	u.drawPillButton(c, uiRect{cx + 130, y + 11, 50, 32}, "Loop", loopOn, cGreen, func(int) {
		u.eng.mu.Lock()
		u.eng.proj.LoopOn = !u.eng.proj.LoopOn
		u.eng.mu.Unlock()
	})
	u.drawPillButton(c, uiRect{cx + 186, y + 11, 56, 32}, "Click", metro, cAmber, func(int) {
		u.eng.mu.Lock()
		u.eng.metronome = !u.eng.metronome
		u.eng.mu.Unlock()
	})

	// LCD Position + BPM readout
	lcdR := uiRect{cx + 250, y + 10, 174, 34}
	c.Panel(lcdR.x, lcdR.y, lcdR.w, lcdR.h, 6, cLcd, cEdge)
	bar := int(beatPos/4.0) + 1
	beat := int(math.Mod(beatPos, 4.0)) + 1
	tick := int(math.Mod(beatPos*100.0, 100.0))
	c.Text(fontBold, fmt.Sprintf("%03d.%d.%02d", bar, beat, tick), lcdR.x+12, lcdR.y+9, 15, cCyan, 0)
	c.VLine(lcdR.x+96, lcdR.y+6, lcdR.h-12, cEdge)
	bpmR := uiRect{lcdR.x + 98, lcdR.y, 76, lcdR.h}
	c.Text(fontBold, fmt.Sprintf("%.0f BPM", bpm), bpmR.x+38, lcdR.y+10, 13, cInk, 1)
	u.addBtn(bpmR, func(b int) {
		if b == 1 {
			u.drag = dragBPM
			u.dragStartY = u.my
			u.dragStartVal = bpm
		}
	})
}

func (u *HowieStudioUI) drawHomeView(c *Canvas, x, y, w, h float64) {
	c.Shade(x, y, w, h, cBone2, cBone)

	cardW := math.Min(920, w-60)
	cardH := math.Min(560, h-40)
	cx := x + (w-cardW)*0.5
	cy := y + (h-cardH)*0.5
	c.Panel(cx, cy, cardW, cardH, 14, cBone3, cEdge)

	// Hero row with Widemouth Howie mascot
	c.Sprite(mascotSprite, cx+36, cy+28, 220, 174, 1.0)
	tx := cx + 286
	c.Text(fontBold, "HOWIE STUDIO 2.1", tx, cy+42, 32, cInk, 0)
	c.Text(fontMed, "Widemouth Howie Edition • Pure-Go Cross-Platform DAW", tx, cy+84, 15, cCyan, 0)
	c.Text(fontReg, "48 kHz Stereo Engine • PolyBLEP Synth • 8-Pad Drum Machine • Householder Hall Reverb", tx, cy+112, 13, cInk2, 0)

	// Quick Launch buttons
	by := cy + 148
	u.drawPillButton(c, uiRect{tx, by, 176, 40}, "Back to Studio", true, cCyan, func(int) {
		u.showHome = false
	})
	u.drawPillButton(c, uiRect{tx + 188, by, 176, 40}, "Load Demo Beat", false, cGreen, func(int) {
		u.eng.setProject(newDemoProject())
		u.selTrack = 3
		u.showHome = false
		u.eng.setPlaying(true)
		u.setStatus("Loaded & playing \"Howie's Reef Beat\"")
	})
	u.drawPillButton(c, uiRect{tx + 376, by, 150, 40}, "New Empty Song", false, cCyan, func(int) {
		u.eng.setProject(newEmptyProject())
		u.selTrack = 0
		u.showHome = false
		u.setStatus("Created new empty song")
	})

	// Theme Picker Gallery (all 8 themes!)
	c.HLine(cx+30, cy+228, cardW-60, cEdge)
	c.Text(fontBold, "Studio Color Themes (Live Switch)", cx+36, cy+246, 15, cInk, 0)

	cols := 4
	gap := 14.0
	tw := (cardW - 72 - gap*float64(cols-1)) / float64(cols)
	thH := 68.0
	for i, thm := range themes {
		r := i / cols
		col := i % cols
		bx := cx + 36 + float64(col)*(tw+gap)
		by2 := cy + 278 + float64(r)*(thH+12)
		selected := look0 != nil && look0.id == thm.id
		edge := cEdge
		if selected {
			edge = thm.acc
		}
		previewBg := rgb(24, 27, 36)
		previewFg := rgb(238, 240, 246)
		if thm.light {
			previewBg = rgb(245, 242, 236)
			previewFg = rgb(24, 27, 34)
		}
		c.Panel(bx, by2, tw, thH, 10, previewBg, edge)
		if selected {
			c.RLine(bx, by2, tw, thH, 10, 2.5, thm.acc)
		}
		c.Circle(bx+26, by2+thH*0.5, 12, thm.acc)
		c.Text(fontBold, thm.name, bx+48, by2+16, 14, previewFg, 0)
		mode := "Dark"
		if thm.light {
			mode = "Light"
		}
		c.Text(fontReg, mode, bx+48, by2+37, 11, mixc(previewFg, previewBg, 0.35), 0)
		tid := thm.id
		u.addBtn(uiRect{bx, by2, tw, thH}, func(int) { u.applyTheme(tid) })
	}

	// Shortcuts & Audio Info footer
	fy := cy + 448
	c.Panel(cx+36, fy, cardW-72, 86, 10, cBone2, cEdge)
	c.Text(fontBold, "Quick Controls", cx+54, fy+14, 13, cCyan, 0)
	c.Text(fontReg, "SPACE: Play / Pause   •   ENTER: Stop & Rewind   •   L: Toggle Loop   •   K: Metronome", cx+54, fy+38, 12, cInk, 0)
	c.Text(fontReg, "Z-M / Q-P: Play Live Synth Keys or Drum Pads   •   Drag BPM vertically   •   Right-click note in Piano Roll to delete", cx+54, fy+58, 12, cInk2, 0)
}

func (u *HowieStudioUI) drawArrangement(c *Canvas, x, y, w, h float64) {
	const headerW = 256.0
	const rulerH = 28.0
	const rowH = 66.0

	// Left track sidebar background
	c.Rect(x, y, headerW, h, cBone2)
	c.VLine(x+headerW-1, y, h, cEdge)

	// Add-track toolbar above headers
	c.Rect(x, y, headerW-1, rulerH, cBone3)
	c.HLine(x, y+rulerH-1, w, cEdge)
	u.drawPillButton(c, uiRect{x + 6, y + 3, 56, 22}, "+Synth", false, cCyan, func(int) { u.addNewTrack(TrackSynth) })
	u.drawPillButton(c, uiRect{x + 66, y + 3, 58, 22}, "+Drums", false, cAmber, func(int) { u.addNewTrack(TrackDrums) })
	u.drawPillButton(c, uiRect{x + 128, y + 3, 48, 22}, "+808", false, cPink, func(int) { u.addNewTrack(TrackBass) })
	u.drawPillButton(c, uiRect{x + 180, y + 3, 68, 22}, "+Audio", false, cGreen, func(int) { u.actionImportAudio() })

	// Right timeline ruler & grid
	tlX := x + headerW
	tlW := w - headerW
	if tlW < 100 {
		tlW = 100
	}
	u.eng.mu.Lock()
	p := u.eng.proj
	bars := p.Bars
	if bars < 1 {
		bars = 4
	}
	totalBeats := float64(bars) * 4.0
	beatPos := u.eng.beatPos
	loopOn := p.LoopOn
	loopStart, loopEnd := p.LoopStart, p.LoopEnd
	tracks := append([]*HowieTrack(nil), p.Tracks...)
	meters := make([]trackMeter, len(tracks))
	for i, tr := range tracks {
		if m := u.eng.trackMeters[tr.ID]; m != nil {
			meters[i] = *m
		}
	}
	u.eng.mu.Unlock()

	// Draw Ruler
	rulerR := uiRect{tlX, y, tlW, rulerH}
	c.Rect(tlX, y, tlW, rulerH, cBone3)
	if loopOn && loopEnd > loopStart {
		lx0 := tlX + (loopStart/totalBeats)*tlW
		lx1 := tlX + (loopEnd/totalBeats)*tlW
		c.Rect(lx0, y+2, lx1-lx0, 6, alpha(cCyan, 0.85))
	}
	for b := 0; b < bars; b++ {
		bx := tlX + (float64(b*4)/totalBeats)*tlW
		c.VLine(bx, y+8, rulerH-8, cEdge)
		c.Text(fontMed, fmt.Sprintf("Bar %d", b+1), bx+5, y+10, 11, cInk2, 0)
		for sub := 1; sub < 4; sub++ {
			sx := tlX + (float64(b*4+sub)/totalBeats)*tlW
			c.VLine(sx, y+rulerH-7, 7, cGrid)
		}
	}
	u.addBtn(rulerR, func(btn int) {
		if btn == 1 {
			u.drag = dragRuler
			u.dragRect = rulerR
			u.handleDrag(u.mx, u.my)
		}
	})

	// Track rows (clipped)
	c.Push(x, y+rulerH, w, h-rulerH)
	for i, tr := range tracks {
		ry := y + rulerH + float64(i)*rowH
		if ry > y+h {
			break
		}
		sel := i == u.selTrack

		// Left Track Header
		hdrBg := cBone2
		if sel {
			hdrBg = mixc(cBone3, tr.Color, 0.14)
		}
		c.Rect(x, ry, headerW-1, rowH, hdrBg)
		c.Rect(x, ry, 5, rowH, tr.Color)
		c.HLine(x, ry+rowH-1, w, cEdge)

		idx := i
		trKind := tr.Kind
		u.addBtn(uiRect{x + 5, ry, 145, 32}, func(int) {
			u.selTrack = idx
			if trKind == TrackDrums && u.tab == TabPianoRoll {
				u.tab = TabDrums
			} else if (trKind == TrackSynth || trKind == TrackBass) && u.tab == TabDrums {
				u.tab = TabPianoRoll
			}
		})

		c.Text(fontBold, fit(fontBold, tr.Name, 13, 135), x+12, ry+8, 13, cInk, 0)
		c.Text(fontReg, strings.ToUpper(string(tr.Kind)), x+12, ry+24, 9, tr.Color, 0)

		// Mute / Solo / Delete buttons
		tRef := tr
		u.drawPillButton(c, uiRect{x + 150, ry + 7, 24, 22}, "M", tr.Mute, cAmber, func(int) {
			u.eng.mu.Lock()
			tRef.Mute = !tRef.Mute
			u.eng.mu.Unlock()
		})
		u.drawPillButton(c, uiRect{x + 178, ry + 7, 24, 22}, "S", tr.Solo, cCyan, func(int) {
			u.eng.mu.Lock()
			tRef.Solo = !tRef.Solo
			u.eng.mu.Unlock()
		})
		if len(tracks) > 1 {
			u.drawPillButton(c, uiRect{x + 206, ry + 7, 20, 22}, "x", false, cRed, func(int) {
				u.eng.mu.Lock()
				if idx < len(u.eng.proj.Tracks) && len(u.eng.proj.Tracks) > 1 {
					u.eng.proj.Tracks = append(u.eng.proj.Tracks[:idx], u.eng.proj.Tracks[idx+1:]...)
					if u.selTrack >= len(u.eng.proj.Tracks) {
						u.selTrack = len(u.eng.proj.Tracks) - 1
					}
				}
				u.eng.mu.Unlock()
			})
		}

		// Volume & Pan mini sliders
		c.Text(fontReg, "VOL", x+12, ry+44, 9, cInk3, 0)
		u.drawHSlider(c, uiRect{x + 36, ry + 41, 108, 16}, &tr.Volume, 0, 1.4, tr.Color)
		c.Text(fontReg, "PAN", x+152, ry+44, 9, cInk3, 0)
		u.drawHSlider(c, uiRect{x + 174, ry + 41, 52, 16}, &tr.Pan, -1, 1, cInk2)

		// Per-track live vertical stereo meter
		u.drawMeterV(c, x+233, ry+7, 6, rowH-14, meters[i].peakL, meters[i].holdL)
		u.drawMeterV(c, x+242, ry+7, 6, rowH-14, meters[i].peakR, meters[i].holdR)

		// Right Timeline Lane
		laneBg := cLane
		if i%2 == 1 {
			laneBg = cLane2
		}
		if sel {
			laneBg = mixc(laneBg, cCyan, 0.06)
		}
		c.Rect(tlX, ry, tlW, rowH-1, laneBg)
		for b := 0; b < bars*4; b++ {
			gx := tlX + (float64(b)/totalBeats)*tlW
			col := cGrid
			if b%4 == 0 {
				col = mixc(cGrid, cInk3, 0.35)
			}
			c.VLine(gx, ry, rowH-1, col)
		}

		// Clip preview inside lane
		clipR := uiRect{tlX + 3, ry + 5, tlW - 6, rowH - 11}
		clipFill := alpha(tr.Color, 0.22)
		clipBorder := alpha(tr.Color, 0.78)
		if sel {
			clipFill = alpha(tr.Color, 0.30)
			clipBorder = tr.Color
		}
		switch tr.Kind {
		case TrackDrums:
			// Draw 1 clip card per bar showing active drum steps
			barW := tlW / float64(bars)
			for b := 0; b < bars; b++ {
				br := uiRect{tlX + float64(b)*barW + 3, ry + 5, barW - 6, rowH - 11}
				c.Panel(br.x, br.y, br.w, br.h, 6, clipFill, clipBorder)
				c.Text(fontMed, drumKitNames[tr.DrumKit%len(drumKitNames)], br.x+6, br.y+4, 10, cInk, 0)
				for pad := 0; pad < dawDrumPads; pad++ {
					for st := 0; st < dawDrumSteps; st++ {
						if tr.Steps[pad][st] > 0.05 {
							dx := br.x + 6 + (float64(st)/float64(dawDrumSteps))*(br.w-12)
							dy := br.y + 18 + (float64(pad)/float64(dawDrumPads))*(br.h-22)
							c.Rect(dx, dy, math.Max(3, (br.w-12)/22), 3, tr.Color)
						}
					}
				}
			}
		case TrackSynth, TrackBass:
			if len(tr.Notes) > 0 {
				c.Panel(clipR.x, clipR.y, clipR.w, clipR.h, 6, clipFill, clipBorder)
				minP, maxP := 127, 0
				for _, nt := range tr.Notes {
					if nt.Pitch < minP {
						minP = nt.Pitch
					}
					if nt.Pitch > maxP {
						maxP = nt.Pitch
					}
				}
				span := float64(maxP - minP + 4)
				if span < 12 {
					span = 12
				}
				for _, nt := range tr.Notes {
					nx := tlX + (nt.Start/totalBeats)*tlW
					nw := math.Max(4, (nt.Dur/totalBeats)*tlW)
					ny := clipR.y + 10 + (1.0-float64(nt.Pitch-minP+2)/span)*(clipR.h-16)
					c.RRect(nx, ny, nw, 4, 2, tr.Color)
				}
			} else {
				c.Text(fontReg, "Click to add notes in Piano Roll", clipR.x+10, clipR.y+clipR.h*0.5-6, 11, cInk3, 0)
			}
		case TrackAudio:
			for _, cl := range tr.Clips {
				c.Panel(clipR.x, clipR.y, clipR.w, clipR.h, 6, clipFill, clipBorder)
				c.Text(fontMed, cl.Name, clipR.x+8, clipR.y+4, 10, cInk, 0)
				midY := clipR.y + clipR.h*0.58
				for bi, pk := range cl.PeakHi {
					bx := clipR.x + 6 + (float64(bi)/float64(len(cl.PeakHi)))*(clipR.w-12)
					bh := float64(pk) * (clipR.h * 0.36)
					c.Rect(bx, midY-bh, math.Max(2, (clipR.w-12)/float64(len(cl.PeakHi))), bh*2+1, tr.Color)
				}
			}
		}

		u.addBtn(uiRect{tlX, ry, tlW, rowH}, func(int) {
			u.selTrack = idx
			if trKind == TrackDrums {
				u.tab = TabDrums
			} else if trKind == TrackSynth || trKind == TrackBass {
				u.tab = TabPianoRoll
			}
		})
	}
	c.Pop()

	// Live Playhead across ruler + tracks
	px := tlX + (clamp(beatPos/totalBeats, 0, 1))*tlW
	c.Rect(px-1, y, 2, h, cCyan)
	c.Circle(px, y+8, 5, cCyan)
}

func (u *HowieStudioUI) drawBottomEditor(c *Canvas, x, y, w, h float64) {
	const tabH = 36.0
	c.Rect(x, y, w, h, cBone)
	c.Rect(x, y, w, tabH, cBone3)
	c.HLine(x, y, w, cEdge)
	c.HLine(x, y+tabH-1, w, cEdge)

	tabs := []struct {
		id   EditorTab
		name string
	}{
		{TabPianoRoll, "Piano Roll"},
		{TabDrums, "Drum Machine"},
		{TabMixer, "Mixer"},
		{TabFX, "FX Rack"},
		{TabSynth, "Synth & Keys"},
	}
	tx := x + 10
	for _, tb := range tabs {
		tID := tb.id
		u.drawPillButton(c, uiRect{tx, y + 4, 108, 28}, tb.name, u.tab == tb.id, cCyan, func(int) {
			u.tab = tID
		})
		tx += 116
	}

	if tr := u.currentTrack(); tr != nil {
		c.Circle(tx+14, y+18, 5, tr.Color)
		c.Text(fontMed, "Track: "+tr.Name, tx+26, y+12, 12, cInk2, 0)
	}

	bodyY := y + tabH
	bodyH := h - tabH
	if bodyH < 40 {
		return
	}
	switch u.tab {
	case TabPianoRoll:
		u.drawPianoRoll(c, x, bodyY, w, bodyH)
	case TabDrums:
		u.drawDrumMachine(c, x, bodyY, w, bodyH)
	case TabMixer:
		u.drawMixer(c, x, bodyY, w, bodyH)
	case TabFX:
		u.drawFXRack(c, x, bodyY, w, bodyH)
	case TabSynth:
		u.drawSynthPanel(c, x, bodyY, w, bodyH)
	}
}

func isBlackKey(pitch int) bool {
	switch pitch % 12 {
	case 1, 3, 6, 8, 10:
		return true
	}
	return false
}

func noteName(pitch int) string {
	names := []string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	oct := pitch/12 - 1
	return fmt.Sprintf("%s%d", names[pitch%12], oct)
}

func (u *HowieStudioUI) drawPianoRoll(c *Canvas, x, y, w, h float64) {
	tr := u.currentTrack()
	if tr == nil {
		return
	}
	// Snap selector in top-right of tab bar
	snaps := []struct {
		lbl string
		div float64
	}{{"1/4", 1.0}, {"1/8", 0.5}, {"1/16", 0.25}}
	sx := w - 210
	c.Text(fontReg, "Snap:", sx-40, y-24, 11, cInk3, 0)
	for _, sn := range snaps {
		d := sn.div
		u.drawPillButton(c, uiRect{sx, y - 30, 56, 24}, sn.lbl, math.Abs(u.snapDiv-d) < 0.01, cCyan, func(int) {
			u.snapDiv = d
		})
		sx += 62
	}

	const keyW = 64.0
	const rows = 24
	rowH := h / float64(rows)
	gridX := x + keyW
	gridW := w - keyW
	totalBeats := float64(u.eng.proj.Bars) * 4.0
	steps := int(totalBeats / u.snapDiv)

	u.eng.mu.Lock()
	beatPos := u.eng.beatPos
	notes := append([]HowieNote(nil), tr.Notes...)
	u.eng.mu.Unlock()

	gridR := uiRect{gridX, y, gridW, h}

	for r := 0; r < rows; r++ {
		pitch := u.prTopPitch - r
		if pitch < 24 || pitch > 96 {
			continue
		}
		ry := y + float64(r)*rowH
		blk := isBlackKey(pitch)

		// Piano key on left
		kCol := cKey
		kTxt := cInk
		if blk {
			kCol = cBlk
			kTxt = cInk2
		}
		if u.pressedPitch == pitch {
			kCol = cCyan
			kTxt = 0xff111318
		}
		c.Rect(x, ry, keyW-1, rowH-1, kCol)
		c.HLine(x, ry+rowH-1, keyW, cEdge)
		if pitch%12 == 0 || !blk && rowH >= 13 {
			c.Text(fontMed, noteName(pitch), x+8, ry+(rowH-10)*0.5, 10, kTxt, 0)
		}
		pVal := pitch
		u.addBtn(uiRect{x, ry, keyW, rowH}, func(int) {
			u.pressedPitch = pVal
			u.eng.triggerNote(tr.ID, pVal, 0.85, -1)
		})

		// Row background
		laneCol := cLane
		if blk {
			laneCol = mixc(cLane2, cBone, 0.35)
		}
		c.Rect(gridX, ry, gridW, rowH, laneCol)
		c.HLine(gridX, ry+rowH-1, gridW, alpha(cGrid, 0.5))
	}
	c.VLine(gridX-1, y, h, cEdge)

	// Vertical beat/sub-beat gridlines
	for st := 0; st <= steps; st++ {
		bt := float64(st) * u.snapDiv
		gx := gridX + (bt/totalBeats)*gridW
		col := alpha(cGrid, 0.55)
		if math.Mod(bt, 4.0) < 1e-4 {
			col = cEdge
		} else if math.Mod(bt, 1.0) < 1e-4 {
			col = mixc(cGrid, cInk3, 0.25)
		}
		c.VLine(gx, y, h, col)
	}

	// Click empty grid to add a note
	u.addBtn(gridR, func(btn int) {
		if btn != 1 {
			return
		}
		bt := (u.mx - gridX) / gridW * totalBeats
		snapped := math.Floor(bt/u.snapDiv) * u.snapDiv
		r := int(math.Floor((u.my - y) / rowH))
		pitch := u.prTopPitch - r
		if pitch < 24 || pitch > 96 {
			return
		}
		u.eng.mu.Lock()
		tr.Notes = append(tr.Notes, HowieNote{Pitch: pitch, Start: snapped, Dur: math.Max(0.5, u.snapDiv), Vel: 0.85})
		sort.Slice(tr.Notes, func(i, j int) bool { return tr.Notes[i].Start < tr.Notes[j].Start })
		u.eng.mu.Unlock()
		u.eng.triggerNote(tr.ID, pitch, 0.85, int(0.25*dawSampleRate))
	})

	// Draw existing notes + drag/resize/delete hitboxes
	for ni, nt := range notes {
		r := u.prTopPitch - nt.Pitch
		if r < 0 || r >= rows {
			continue
		}
		nx := gridX + (nt.Start/totalBeats)*gridW
		nw := math.Max(8, (nt.Dur/totalBeats)*gridW)
		ny := y + float64(r)*rowH + 1
		nh := math.Max(6, rowH-2)
		nr := uiRect{nx, ny, nw, nh}
		c.Panel(nx, ny, nw, nh, 4, tr.Color, mixc(tr.Color, 0xffffffff, 0.35))
		// Right resize handle
		c.Rect(nx+nw-4, ny+2, 3, nh-4, alpha(0xff000000, 0.35))
		if nw >= 26 && nh >= 12 {
			c.Text(fontBold, noteName(nt.Pitch), nx+5, ny+(nh-10)*0.5, 10, 0xff111318, 0)
		}
		idx := ni
		nStart := nt.Start
		pPitch := nt.Pitch
		u.addBtn(nr, func(btn int) {
			if btn == 2 {
				// Right-click deletes note
				u.eng.mu.Lock()
				if idx < len(tr.Notes) {
					tr.Notes = append(tr.Notes[:idx], tr.Notes[idx+1:]...)
				}
				u.eng.mu.Unlock()
				return
			}
			// Left-click near right edge resizes; body moves
			u.eng.triggerNote(tr.ID, pPitch, 0.8, int(0.18*dawSampleRate))
			if u.mx >= nx+nw-8 {
				u.drag = dragNoteResize
			} else {
				u.drag = dragNoteMove
				curB := (u.mx - gridX) / gridW * totalBeats
				u.dragBeatOff = curB - nStart
			}
			u.dragNoteIdx = idx
			u.dragRect = gridR
		})
	}

	// Playhead in piano roll
	px := gridX + clamp(beatPos/totalBeats, 0, 1)*gridW
	c.Rect(px-1, y, 2, h, cCyan)
}

func (u *HowieStudioUI) drawDrumMachine(c *Canvas, x, y, w, h float64) {
	// Find active drum track (or first drum track)
	tr := u.currentTrack()
	if tr == nil || tr.Kind != TrackDrums {
		for _, t := range u.eng.proj.Tracks {
			if t.Kind == TrackDrums {
				tr = t
				break
			}
		}
	}
	if tr == nil {
		c.Text(fontMed, "No Drum track yet — click +Drums in the top-left track bar!", x+w*0.5, y+h*0.5-8, 14, cInk2, 1)
		return
	}

	// Top controls bar
	barH := 36.0
	c.Rect(x, y, w, barH, cBone2)
	c.HLine(x, y+barH-1, w, cEdge)
	c.Text(fontBold, "Kit:", x+14, y+11, 12, cInk2, 0)
	kx := x + 46
	for ki, kname := range drumKitNames {
		kIdx := ki
		u.drawPillButton(c, uiRect{kx, y + 5, 114, 26}, kname, tr.DrumKit == ki, cCyan, func(int) {
			u.eng.mu.Lock()
			tr.DrumKit = kIdx
			u.eng.mu.Unlock()
			u.eng.triggerDrum(tr.ID, kIdx, 0, 0.9)
		})
		kx += 122
	}
	c.Text(fontMed, "Swing", kx+14, y+11, 12, cInk2, 0)
	u.drawHSlider(c, uiRect{kx + 60, y + 10, 110, 16}, &u.eng.proj.Swing, 0, 0.35, cCyan)

	u.drawPillButton(c, uiRect{w - 196, y + 5, 86, 26}, "Fill 4x4", false, cGreen, func(int) {
		u.eng.mu.Lock()
		for st := 0; st < dawDrumSteps; st++ {
			if st%4 == 0 {
				tr.Steps[0][st] = 0.95
			}
			if st == 4 || st == 12 {
				tr.Steps[1][st] = 0.90
			}
			if st%2 == 0 {
				tr.Steps[3][st] = 0.65
			}
		}
		u.eng.mu.Unlock()
	})
	u.drawPillButton(c, uiRect{w - 102, y + 5, 88, 26}, "Clear All", false, cRed, func(int) {
		u.eng.mu.Lock()
		tr.Steps = [dawDrumPads][dawDrumSteps]float64{}
		u.eng.mu.Unlock()
	})

	// 8x16 Step Grid
	u.eng.mu.Lock()
	curStep := -1
	if u.eng.playing {
		curStep = int(math.Floor(u.eng.beatPos*4.0)) % dawDrumSteps
	}
	u.eng.mu.Unlock()

	gridY := y + barH + 8
	gridH := h - barH - 16
	rowH := gridH / float64(dawDrumPads)
	padColW := 136.0
	stepsX := x + padColW + 10
	stepsW := w - padColW - 24
	stepW := stepsW / float64(dawDrumSteps)

	for pad := 0; pad < dawDrumPads; pad++ {
		ry := gridY + float64(pad)*rowH
		pCol := trackColorPalette[pad%len(trackColorPalette)]
		pIdx := pad

		// Audition Pad button
		padR := uiRect{x + 12, ry + 2, 92, rowH - 5}
		u.drawPillButton(c, padR, drumPadNames[pad], false, pCol, func(int) {
			u.eng.triggerDrum(tr.ID, tr.DrumKit, pIdx, 0.92)
		})
		c.Rect(padR.x+2, padR.y+3, 4, padR.h-6, pCol)

		// Pad Mute
		u.drawPillButton(c, uiRect{x + 110, ry + 2, 24, rowH - 5}, "M", tr.PadMute[pad], cAmber, func(int) {
			u.eng.mu.Lock()
			tr.PadMute[pIdx] = !tr.PadMute[pIdx]
			u.eng.mu.Unlock()
		})

		// 16 step buttons
		for st := 0; st < dawDrumSteps; st++ {
			sx := stepsX + float64(st)*stepW + 2
			sr := uiRect{sx, ry + 2, stepW - 5, rowH - 5}
			active := tr.Steps[pad][st] > 0.05
			bg := cFace
			if (st/4)%2 == 1 {
				bg = cBone3
			}
			edge := cEdge
			if active {
				bg = pCol
				edge = mixc(pCol, 0xffffffff, 0.3)
			}
			if st == curStep {
				edge = cInk
				if !active {
					bg = mixc(bg, cCyan, 0.22)
				}
			}
			c.Panel(sr.x, sr.y, sr.w, sr.h, 5, bg, edge)
			sIdx := st
			u.addBtn(sr, func(btn int) {
				u.eng.mu.Lock()
				if tr.Steps[pIdx][sIdx] > 0.05 {
					tr.Steps[pIdx][sIdx] = 0
				} else {
					tr.Steps[pIdx][sIdx] = 0.88
				}
				nowOn := tr.Steps[pIdx][sIdx] > 0.05
				u.eng.mu.Unlock()
				if nowOn {
					u.eng.triggerDrum(tr.ID, tr.DrumKit, pIdx, 0.85)
				}
			})
		}
	}
}

func (u *HowieStudioUI) drawMixer(c *Canvas, x, y, w, h float64) {
	u.eng.mu.Lock()
	tracks := append([]*HowieTrack(nil), u.eng.proj.Tracks...)
	meters := make([]trackMeter, len(tracks))
	for i, tr := range tracks {
		if m := u.eng.trackMeters[tr.ID]; m != nil {
			meters[i] = *m
		}
	}
	mMeter := u.eng.masterMeter
	u.eng.mu.Unlock()

	stripW := 118.0
	gap := 10.0
	sx := x + 14

	drawStrip := func(rx float64, title string, col uint32, vol *float64, pan *float64, mute, solo *bool, m trackMeter, isSel bool, onSel func()) {
		sr := uiRect{rx, y + 10, stripW, h - 20}
		edge := cEdge
		if isSel {
			edge = cCyan
		}
		c.Panel(sr.x, sr.y, sr.w, sr.h, 8, cBone2, edge)
		c.RRect(sr.x+1, sr.y+1, sr.w-2, 6, 4, col)
		c.Text(fontBold, fit(fontBold, title, 12, stripW-12), sr.x+stripW*0.5, sr.y+12, 12, cInk, 1)
		if onSel != nil {
			u.addBtn(uiRect{sr.x, sr.y, sr.w, 30}, func(int) { onSel() })
		}

		// Pan slider if present
		if pan != nil {
			c.Text(fontReg, fmt.Sprintf("Pan %+.0f%%", (*pan)*100), sr.x+stripW*0.5, sr.y+32, 10, cInk3, 1)
			u.drawHSlider(c, uiRect{sr.x + 12, sr.y + 46, stripW - 24, 14}, pan, -1, 1, col)
		} else {
			c.Text(fontMed, "MASTER BUS", sr.x+stripW*0.5, sr.y+42, 10, cCyan, 1)
		}

		// Tall vertical fader + dual stereo LED meters
		fTop := sr.y + 68
		fH := sr.h - 134
		if fH < 50 {
			fH = 50
		}
		faderR := uiRect{sr.x + 18, fTop, 32, fH}
		c.RRect(faderR.x+13, faderR.y, 6, faderR.h, 3, cField)
		t := clamp(*vol/1.4, 0, 1)
		fillH := faderR.h * t
		c.RRect(faderR.x+13, faderR.y+faderR.h-fillH, 6, fillH, 3, col)
		capY := faderR.y + faderR.h*(1-t) - 8
		c.Panel(faderR.x+2, capY, 28, 16, 4, cThumb, cEdge)
		c.HLine(faderR.x+6, capY+8, 20, col)
		u.addSlider(faderR, true, vol, 0, 1.4)

		// Stereo meters beside fader
		u.drawMeterV(c, sr.x+64, fTop, 14, fH, m.peakL, m.holdL)
		u.drawMeterV(c, sr.x+84, fTop, 14, fH, m.peakR, m.holdR)

		// dB readout
		dbStr := "-inf dB"
		if *vol > 0.001 {
			dbStr = fmt.Sprintf("%+.1f dB", todb(*vol))
		}
		c.Text(fontMed, dbStr, sr.x+stripW*0.5, fTop+fH+8, 11, cInk2, 1)

		// Mute / Solo buttons
		if mute != nil && solo != nil {
			u.drawPillButton(c, uiRect{sr.x + 12, sr.y + sr.h - 32, 42, 24}, "M", *mute, cAmber, func(int) {
				u.eng.mu.Lock()
				*mute = !*mute
				u.eng.mu.Unlock()
			})
			u.drawPillButton(c, uiRect{sr.x + 64, sr.y + sr.h - 32, 42, 24}, "S", *solo, cCyan, func(int) {
				u.eng.mu.Lock()
				*solo = !*solo
				u.eng.mu.Unlock()
			})
		}
	}

	for i, tr := range tracks {
		if sx+stripW > x+w-stripW-24 {
			break
		}
		idx := i
		drawStrip(sx, tr.Name, tr.Color, &tr.Volume, &tr.Pan, &tr.Mute, &tr.Solo, meters[i], i == u.selTrack, func() {
			u.selTrack = idx
		})
		sx += stripW + gap
	}

	// Master strip pinned on right
	drawStrip(x+w-stripW-14, "MASTER", cCyan, &u.eng.proj.MasterVol, nil, nil, nil, mMeter, false, nil)
}

func (u *HowieStudioUI) drawFXRack(c *Canvas, x, y, w, h float64) {
	tr := u.currentTrack()
	// Target selector: Selected Track vs Master Bus
	u.drawPillButton(c, uiRect{w - 230, y - 31, 106, 26}, "Track FX", !u.fxMaster, cCyan, func(int) { u.fxMaster = false })
	u.drawPillButton(c, uiRect{w - 116, y - 31, 106, 26}, "Master FX", u.fxMaster, cAmber, func(int) { u.fxMaster = true })

	var fx *HowieFXConfig
	var grDB float64
	if u.fxMaster || tr == nil {
		fx = &u.eng.proj.MasterFX
		u.eng.mu.Lock()
		grDB = u.eng.masterFX.compGR
		u.eng.mu.Unlock()
	} else {
		fx = &tr.FX
		u.eng.mu.Lock()
		if st := u.eng.trackFX[tr.ID]; st != nil {
			grDB = st.compGR
		}
		u.eng.mu.Unlock()
	}

	gap := 12.0
	modW := (w - 28 - gap*4) / 5.0
	modH := h - 22
	mx := x + 14
	my := y + 11

	drawMod := func(rx float64, title string, on *bool, col uint32, body func(bx, by, bw, bh float64)) {
		edge := cEdge
		if *on {
			edge = col
		}
		c.Panel(rx, my, modW, modH, 10, cBone2, edge)
		c.RRect(rx+1, my+1, modW-2, 5, 3, col)
		c.Text(fontBold, title, rx+12, my+14, 13, cInk, 0)
		stateLbl := "OFF"
		if *on {
			stateLbl = "ON"
		}
		u.drawPillButton(c, uiRect{rx + modW - 52, my + 10, 40, 22}, stateLbl, *on, col, func(int) {
			u.eng.mu.Lock()
			*on = !*on
			u.eng.mu.Unlock()
		})
		c.HLine(rx+10, my+38, modW-20, cEdge)
		body(rx+12, my+48, modW-24, modH-58)
	}

	labeledSlider := func(bx, by, bw float64, name, valTxt string, ptr *float64, lo, hi float64, col uint32) {
		c.Text(fontMed, name, bx, by, 11, cInk2, 0)
		c.Text(fontReg, valTxt, bx+bw, by, 11, cInk, 2)
		u.drawHSlider(c, uiRect{bx, by + 16, bw, 16}, ptr, lo, hi, col)
	}

	// 1. 3-Band EQ
	drawMod(mx, "3-Band EQ", &fx.EQOn, 0xff38bdf8, func(bx, by, bw, bh float64) {
		labeledSlider(bx, by, bw, "Low (130Hz)", fmt.Sprintf("%+.1f dB", fx.EQLowDB), &fx.EQLowDB, -12, 12, 0xff38bdf8)
		labeledSlider(bx, by+48, bw, "Mid (1.2kHz)", fmt.Sprintf("%+.1f dB", fx.EQMidDB), &fx.EQMidDB, -12, 12, 0xff38bdf8)
		labeledSlider(bx, by+96, bw, "High (5.8kHz)", fmt.Sprintf("%+.1f dB", fx.EQHighDB), &fx.EQHighDB, -12, 12, 0xff38bdf8)
	})
	mx += modW + gap

	// 2. Tube Drive
	drawMod(mx, "Tube Drive", &fx.DriveOn, 0xfffb923c, func(bx, by, bw, bh float64) {
		labeledSlider(bx, by+12, bw, "Saturation", fmt.Sprintf("%.0f%%", fx.DriveAmt*100), &fx.DriveAmt, 0, 1, 0xfffb923c)
		c.Text(fontReg, "Warm soft-clip", bx, by+74, 11, cInk3, 0)
		c.Text(fontReg, "analog saturation", bx, by+90, 11, cInk3, 0)
	})
	mx += modW + gap

	// 3. Compressor
	drawMod(mx, "Compressor", &fx.CompOn, 0xfff5c542, func(bx, by, bw, bh float64) {
		labeledSlider(bx, by, bw, "Threshold", fmt.Sprintf("%.1f dB", fx.CompThresh), &fx.CompThresh, -36, 0, 0xfff5c542)
		labeledSlider(bx, by+48, bw, "Ratio", fmt.Sprintf("%.1f:1", fx.CompRatio), &fx.CompRatio, 1, 12, 0xfff5c542)
		c.Text(fontMed, fmt.Sprintf("Gain Red: -%.1f dB", grDB), bx, by+102, 11, cAmber, 0)
		u.drawMeterH(c, bx, by+120, bw, 10, float32(clamp(grDB/18.0, 0, 1)), 0)
	})
	mx += modW + gap

	// 4. Ping-Pong Delay
	drawMod(mx, "Ping-Pong Delay", &fx.DelayOn, 0xff2dd4bf, func(bx, by, bw, bh float64) {
		divs := []string{"1/8", "1/8.", "1/4", "3/16"}
		dw := (bw - 12) / 4.0
		for di, dl := range divs {
			idx := di
			u.drawPillButton(c, uiRect{bx + float64(di)*(dw+4), by, dw, 22}, dl, fx.DelayDiv == di, 0xff2dd4bf, func(int) {
				u.eng.mu.Lock()
				fx.DelayDiv = idx
				u.eng.mu.Unlock()
			})
		}
		labeledSlider(bx, by+38, bw, "Feedback", fmt.Sprintf("%.0f%%", fx.DelayFB*100), &fx.DelayFB, 0, 0.85, 0xff2dd4bf)
		labeledSlider(bx, by+88, bw, "Wet Mix", fmt.Sprintf("%.0f%%", fx.DelayMix*100), &fx.DelayMix, 0, 0.80, 0xff2dd4bf)
	})
	mx += modW + gap

	// 5. Howie Hall Reverb (lifted hall.go FDN!)
	drawMod(mx, "Howie Hall", &fx.VerbOn, 0xffa855f7, func(bx, by, bw, bh float64) {
		labeledSlider(bx, by, bw, "Room Size", fmt.Sprintf("%.2fx", fx.VerbSize), &fx.VerbSize, 0.3, 2.0, 0xffa855f7)
		labeledSlider(bx, by+48, bw, "Decay Time", fmt.Sprintf("%.1fs", fx.VerbDecay), &fx.VerbDecay, 0.3, 5.0, 0xffa855f7)
		labeledSlider(bx, by+96, bw, "Wet Mix", fmt.Sprintf("%.0f%%", fx.VerbMix*100), &fx.VerbMix, 0, 0.75, 0xffa855f7)
	})
}

func (u *HowieStudioUI) drawSynthPanel(c *Canvas, x, y, w, h float64) {
	tr := u.currentTrack()
	if tr == nil {
		return
	}
	sc := &tr.Synth

	// Top row: Presets & Waveforms
	px := x + 14
	py := y + 10
	c.Text(fontBold, "Presets:", px, py+6, 12, cInk2, 0)
	px += 60
	for i, name := range synthPresetNames {
		idx := i
		u.drawPillButton(c, uiRect{px, py, 102, 26}, name, sc.Preset == i, cCyan, func(int) {
			u.eng.mu.Lock()
			tr.Synth = synthPresetConfig(idx)
			u.eng.mu.Unlock()
			u.eng.triggerNote(tr.ID, 60, 0.85, int(0.35*dawSampleRate))
		})
		px += 108
	}

	// Wave selector
	wy := py + 34
	wx := x + 14
	c.Text(fontBold, "Wave:", wx, wy+6, 12, cInk2, 0)
	wx += 60
	for i, name := range synthWaveNames {
		idx := i
		u.drawPillButton(c, uiRect{wx, wy, 82, 24}, name, sc.Wave == i, tr.Color, func(int) {
			u.eng.mu.Lock()
			sc.Wave = idx
			u.eng.mu.Unlock()
		})
		wx += 88
	}

	// Parameter sliders (2 rows of 4)
	sTop := wy + 34
	sCols := 4
	sGap := 18.0
	sw := (w - 28 - sGap*float64(sCols-1)) / float64(sCols)
	params := []struct {
		lbl     string
		val     string
		ptr     *float64
		lo, hi  float64
	}{
		{"Cutoff", fmt.Sprintf("%.0f Hz", sc.Cutoff), &sc.Cutoff, 120, 14000},
		{"Resonance", fmt.Sprintf("%.0f%%", sc.Reso*100), &sc.Reso, 0, 0.85},
		{"Filter Env", fmt.Sprintf("%.0f Hz", sc.EnvDepth), &sc.EnvDepth, 0, 8000},
		{"Sub Osc", fmt.Sprintf("%.0f%%", sc.SubMix*100), &sc.SubMix, 0, 1},
		{"Attack", fmt.Sprintf("%.0f ms", sc.Attack*1000), &sc.Attack, 0.002, 0.8},
		{"Decay", fmt.Sprintf("%.0f ms", sc.Decay*1000), &sc.Decay, 0.02, 1.8},
		{"Sustain", fmt.Sprintf("%.0f%%", sc.Sustain*100), &sc.Sustain, 0, 1},
		{"Release", fmt.Sprintf("%.0f ms", sc.Release*1000), &sc.Release, 0.02, 2.0},
	}
	for i, pm := range params {
		r := i / sCols
		col := i % sCols
		bx := x + 14 + float64(col)*(sw+sGap)
		by := sTop + float64(r)*40
		c.Text(fontMed, pm.lbl, bx, by, 11, cInk2, 0)
		c.Text(fontReg, pm.val, bx+sw, by, 11, cInk, 2)
		u.drawHSlider(c, uiRect{bx, by + 15, sw, 14}, pm.ptr, pm.lo, pm.hi, tr.Color)
	}

	// Bottom 2-octave playable piano keyboard (C3=48 .. B4=71 + C5=72)
	kbY := sTop + 88
	kbH := y + h - kbY - 8
	if kbH < 48 {
		return
	}
	kbX := x + 14
	kbW := w - 28

	// Collect white keys first
	var whites []int
	for p := 48; p <= 72; p++ {
		if !isBlackKey(p) {
			whites = append(whites, p)
		}
	}
	kw := kbW / float64(len(whites))
	whitePos := map[int]float64{}
	for i, p := range whites {
		kx := kbX + float64(i)*kw
		whitePos[p] = kx
		pressed := u.pressedPitch == p
		for _, hp := range u.heldKeys {
			if hp == p {
				pressed = true
			}
		}
		col := uint32(0xfff3f4f6)
		if pressed {
			col = cCyan
		}
		c.Panel(kx, kbY, kw-2, kbH, 5, col, cEdge)
		if p%12 == 0 {
			c.Text(fontBold, noteName(p), kx+kw*0.5, kbY+kbH-18, 10, 0xff1f2937, 1)
		}
		pitch := p
		u.addBtn(uiRect{kx, kbY, kw - 2, kbH}, func(int) {
			u.pressedPitch = pitch
			u.eng.triggerNote(tr.ID, pitch, 0.88, -1)
		})
	}
	// Black keys on top
	bw := kw * 0.62
	bh := kbH * 0.62
	for p := 48; p <= 72; p++ {
		if !isBlackKey(p) {
			continue
		}
		prevX, ok := whitePos[p-1]
		if !ok {
			continue
		}
		kx := prevX + kw - bw*0.5 - 1
		pressed := u.pressedPitch == p
		for _, hp := range u.heldKeys {
			if hp == p {
				pressed = true
			}
		}
		col := uint32(0xff181b22)
		if pressed {
			col = cCyan
		}
		c.Panel(kx, kbY, bw, bh, 4, col, cEdge)
		pitch := p
		u.addBtn(uiRect{kx, kbY, bw, bh}, func(int) {
			u.pressedPitch = pitch
			u.eng.triggerNote(tr.ID, pitch, 0.88, -1)
		})
	}
}

func (u *HowieStudioUI) drawStatusBar(c *Canvas, x, y, w, h float64) {
	c.Rect(x, y, w, h, cBar)
	c.HLine(x, y, w, cEdge)
	c.Text(fontReg, u.statusMsg, x+12, y+6, 11, cInk2, 0)
	c.Text(fontReg, "48 kHz Stereo • SPACE: Play • ENTER: Stop • Z-M / Q-P: Keys • F1: Home", x+w-12, y+6, 11, cInk3, 2)
}
