// Howie Studio song model, presets, and built-in demo arrangement.
// Platforms: darwin, linux, windows
package main

const (
	dawSampleRate = 48000
	dawDrumPads   = 8
	dawDrumSteps  = 16
)

type TrackKind string

const (
	TrackSynth TrackKind = "synth"
	TrackDrums TrackKind = "drums"
	TrackBass  TrackKind = "bass"
	TrackAudio TrackKind = "audio"
)

type HowieNote struct {
	Pitch int     `json:"pitch"` // MIDI note 24..96
	Start float64 `json:"start"` // in beats (0..)
	Dur   float64 `json:"dur"`   // in beats
	Vel   float64 `json:"vel"`   // 0..1
}

type HowieAudioClip struct {
	Name   string    `json:"name"`
	Start  float64   `json:"start"` // beats
	Rate   int       `json:"rate"`
	Left   []float32 `json:"-"`
	Right  []float32 `json:"-"`
	PeakHi []float32 `json:"-"` // downsampled waveform preview
}

type HowieSynthConfig struct {
	Preset   int     `json:"preset"`   // 0..5
	Wave     int     `json:"wave"`     // 0=Saw, 1=Square, 2=Tri, 3=Sine, 4=Supersaw
	Cutoff   float64 `json:"cutoff"`   // 120..16000 Hz
	Reso     float64 `json:"reso"`     // 0..0.85
	Attack   float64 `json:"attack"`   // seconds 0.002..1.0
	Decay    float64 `json:"decay"`    // seconds 0.02..2.0
	Sustain  float64 `json:"sustain"`  // 0..1
	Release  float64 `json:"release"`  // seconds 0.02..2.5
	SubMix   float64 `json:"subMix"`   // 0..1
	Detune   float64 `json:"detune"`   // cents 0..35
	EnvDepth float64 `json:"envDepth"` // filter env Hz 0..8000
}

type HowieFXConfig struct {
	EQOn      bool    `json:"eqOn"`
	EQLowDB   float64 `json:"eqLowDb"`  // -12..+12
	EQMidDB   float64 `json:"eqMidDb"`  // -12..+12
	EQHighDB  float64 `json:"eqHighDb"` // -12..+12
	DriveOn   bool    `json:"driveOn"`
	DriveAmt  float64 `json:"driveAmt"` // 0..1
	CompOn    bool    `json:"compOn"`
	CompThresh float64 `json:"compThresh"` // -36..0 dB
	CompRatio float64 `json:"compRatio"`   // 1..12
	DelayOn   bool    `json:"delayOn"`
	DelayDiv  int     `json:"delayDiv"` // 0=1/8, 1=1/8., 2=1/4, 3=3/16
	DelayFB   float64 `json:"delayFb"`  // 0..0.85
	DelayMix  float64 `json:"delayMix"` // 0..0.8
	VerbOn    bool    `json:"verbOn"`
	VerbSize  float64 `json:"verbSize"`  // 0.3..2.0
	VerbDecay float64 `json:"verbDecay"` // 0.3..5.0
	VerbMix   float64 `json:"verbMix"`   // 0..0.75
}

type HowieTrack struct {
	ID       int                         `json:"id"`
	Name     string                      `json:"name"`
	Kind     TrackKind                   `json:"kind"`
	Color    uint32                      `json:"color"`
	Volume   float64                     `json:"volume"` // linear 0..1.5 (1.0 = 0 dB)
	Pan      float64                     `json:"pan"`    // -1..+1
	Mute     bool                        `json:"mute"`
	Solo     bool                        `json:"solo"`
	Arm      bool                        `json:"arm"`
	Synth    HowieSynthConfig            `json:"synth"`
	DrumKit  int                         `json:"drumKit"` // 0..3
	Steps    [dawDrumPads][dawDrumSteps]float64 `json:"steps"`   // velocity 0..1 (looped per bar)
	PadMute  [dawDrumPads]bool           `json:"padMute"`
	Notes    []HowieNote                 `json:"notes"`
	Clips    []*HowieAudioClip           `json:"clips,omitempty"`
	FX       HowieFXConfig               `json:"fx"`
}

type HowieProject struct {
	Version    string        `json:"version"`
	Name       string        `json:"name"`
	BPM        float64       `json:"bpm"`
	Bars       int           `json:"bars"`
	LoopOn     bool          `json:"loopOn"`
	LoopStart  float64       `json:"loopStart"` // beats
	LoopEnd    float64       `json:"loopEnd"`   // beats
	Swing      float64       `json:"swing"`     // 0..0.4
	MasterVol  float64       `json:"masterVol"`
	MasterFX   HowieFXConfig `json:"masterFx"`
	ThemeID    string        `json:"themeId"`
	Tracks     []*HowieTrack `json:"tracks"`
}

var synthPresetNames = []string{
	"Howie Lead",
	"Warm Pad",
	"Shark Pluck",
	"Deep 808",
	"FM Bell",
	"Chip Square",
}

var synthWaveNames = []string{
	"Saw",
	"Square",
	"Triangle",
	"Sine",
	"Supersaw",
}

var drumKitNames = []string{
	"808 Trap",
	"909 House",
	"Howie Acoustic",
	"Lo-Fi Boom",
}

var drumPadNames = [dawDrumPads]string{
	"Kick",
	"Snare",
	"Clap",
	"Cl Hat",
	"Op Hat",
	"Tom",
	"Perc",
	"Crash",
}

var trackColorPalette = []uint32{
	0xfff5c542, // Howie gold
	0xff2dd4bf, // Reef teal
	0xffff5c8a, // Chomp coral
	0xffa855f7, // Midnight violet
	0xfffb923c, // Ember orange
	0xff34d399, // Moss green
	0xff38bdf8, // Ocean cyan
	0xfff472b6, // Neon pink
}

func synthPresetConfig(idx int) HowieSynthConfig {
	switch idx {
	case 0: // Howie Lead
		return HowieSynthConfig{Preset: 0, Wave: 4, Cutoff: 4800, Reso: 0.25, Attack: 0.008, Decay: 0.25, Sustain: 0.65, Release: 0.18, SubMix: 0.25, Detune: 14, EnvDepth: 2200}
	case 1: // Warm Pad
		return HowieSynthConfig{Preset: 1, Wave: 4, Cutoff: 2100, Reso: 0.18, Attack: 0.14, Decay: 0.6, Sustain: 0.78, Release: 0.65, SubMix: 0.30, Detune: 20, EnvDepth: 900}
	case 2: // Shark Pluck
		return HowieSynthConfig{Preset: 2, Wave: 0, Cutoff: 900, Reso: 0.30, Attack: 0.003, Decay: 0.22, Sustain: 0.12, Release: 0.22, SubMix: 0.15, Detune: 8, EnvDepth: 5200}
	case 3: // Deep 808
		return HowieSynthConfig{Preset: 3, Wave: 3, Cutoff: 420, Reso: 0.12, Attack: 0.004, Decay: 0.55, Sustain: 0.35, Release: 0.28, SubMix: 0.55, Detune: 0, EnvDepth: 320}
	case 4: // FM Bell
		return HowieSynthConfig{Preset: 4, Wave: 2, Cutoff: 6200, Reso: 0.20, Attack: 0.002, Decay: 0.65, Sustain: 0.08, Release: 0.55, SubMix: 0.0, Detune: 6, EnvDepth: 3600}
	default: // Chip Square
		return HowieSynthConfig{Preset: 5, Wave: 1, Cutoff: 7800, Reso: 0.10, Attack: 0.002, Decay: 0.18, Sustain: 0.55, Release: 0.10, SubMix: 0.10, Detune: 4, EnvDepth: 1200}
	}
}

func defaultFXConfig() HowieFXConfig {
	return HowieFXConfig{
		EQOn:       false,
		EQLowDB:    0,
		EQMidDB:    0,
		EQHighDB:   0,
		DriveOn:    false,
		DriveAmt:   0.25,
		CompOn:     false,
		CompThresh: -14,
		CompRatio:  3.0,
		DelayOn:    false,
		DelayDiv:   1,
		DelayFB:    0.32,
		DelayMix:   0.22,
		VerbOn:     false,
		VerbSize:   1.0,
		VerbDecay:  1.6,
		VerbMix:    0.20,
	}
}

func newTrack(id int, name string, kind TrackKind) *HowieTrack {
	tr := &HowieTrack{
		ID:      id,
		Name:    name,
		Kind:    kind,
		Color:   trackColorPalette[(id-1)%len(trackColorPalette)],
		Volume:  0.85,
		Pan:     0,
		Synth:   synthPresetConfig(0),
		DrumKit: 0,
		FX:      defaultFXConfig(),
	}
	if kind == TrackBass {
		tr.Synth = synthPresetConfig(3)
	}
	return tr
}

func newEmptyProject() *HowieProject {
	t1 := newTrack(1, "Howie Drums", TrackDrums)
	t1.Steps[0][0], t1.Steps[0][8] = 0.95, 0.90
	t1.Steps[1][4], t1.Steps[1][12] = 0.90, 0.90
	for i := 0; i < 16; i += 2 {
		t1.Steps[3][i] = 0.65
	}
	t2 := newTrack(2, "Howie Synth", TrackSynth)
	t2.Synth = synthPresetConfig(2)
	mfx := defaultFXConfig()
	mfx.CompOn = true
	mfx.CompThresh = -10
	mfx.CompRatio = 2.2
	return &HowieProject{
		Version:   appVersion,
		Name:      "Untitled Song",
		BPM:       120,
		Bars:      4,
		LoopOn:    true,
		LoopStart: 0,
		LoopEnd:   16,
		Swing:     0.0,
		MasterVol: 0.92,
		MasterFX:  mfx,
		ThemeID:   "howie",
		Tracks:    []*HowieTrack{t1, t2},
	}
}

// newDemoProject builds "Howie's Reef Beat" (124 BPM, 4-bar looping groove in F minor).
func newDemoProject() *HowieProject {
	// Track 1: Punchy 808/909 Drum Machine
	drums := newTrack(1, "Howie Drums", TrackDrums)
	drums.Color = 0xfff5c542
	drums.Volume = 0.92
	drums.DrumKit = 0
	// Kick (pad 0)
	for _, s := range []int{0, 6, 8, 10, 14} {
		drums.Steps[0][s] = 0.95
	}
	drums.Steps[0][14] = 0.72
	// Snare (pad 1) + Clap (pad 2)
	drums.Steps[1][4], drums.Steps[1][12] = 0.92, 0.95
	drums.Steps[2][4], drums.Steps[2][12] = 0.62, 0.65
	// Closed Hat (pad 3)
	for i := 0; i < 16; i++ {
		if i%2 == 0 {
			drums.Steps[3][i] = 0.68
		} else if i == 3 || i == 11 || i == 15 {
			drums.Steps[3][i] = 0.42
		}
	}
	// Open Hat (pad 4)
	drums.Steps[4][6], drums.Steps[4][14] = 0.55, 0.60
	// Perc (pad 6)
	drums.Steps[6][2], drums.Steps[6][9] = 0.45, 0.50
	drums.FX.CompOn = true
	drums.FX.CompThresh = -14
	drums.FX.CompRatio = 3.2
	drums.FX.EQOn = true
	drums.FX.EQLowDB = 2.0
	drums.FX.EQHighDB = 1.5

	// Track 2: Deep 808 Sub Bass (F minor: F2, Db2, Ab1/Ab2, Eb2)
	bass := newTrack(2, "Sub 808", TrackBass)
	bass.Color = 0xffff5c8a
	bass.Volume = 0.88
	bass.Synth = synthPresetConfig(3)
	bass.FX.DriveOn = true
	bass.FX.DriveAmt = 0.35
	bass.Notes = []HowieNote{
		// Bar 1 (F2 = 41)
		{Pitch: 41, Start: 0.0, Dur: 1.5, Vel: 0.95},
		{Pitch: 41, Start: 2.0, Dur: 1.0, Vel: 0.85},
		{Pitch: 44, Start: 3.5, Dur: 0.5, Vel: 0.80},
		// Bar 2 (Db2 = 37)
		{Pitch: 37, Start: 4.0, Dur: 1.5, Vel: 0.95},
		{Pitch: 37, Start: 6.0, Dur: 1.5, Vel: 0.85},
		// Bar 3 (Ab2 = 44)
		{Pitch: 44, Start: 8.0, Dur: 1.5, Vel: 0.95},
		{Pitch: 44, Start: 10.0, Dur: 1.0, Vel: 0.85},
		{Pitch: 43, Start: 11.5, Dur: 0.5, Vel: 0.80},
		// Bar 4 (Eb2 = 39)
		{Pitch: 39, Start: 12.0, Dur: 1.5, Vel: 0.95},
		{Pitch: 39, Start: 14.0, Dur: 1.0, Vel: 0.85},
		{Pitch: 48, Start: 15.0, Dur: 0.75, Vel: 0.75},
	}

	// Track 3: Warm Analog Pad Chords (Fm9 -> DbMaj7 -> AbMaj7 -> Eb6)
	pad := newTrack(3, "Reef Chords", TrackSynth)
	pad.Color = 0xff2dd4bf
	pad.Volume = 0.62
	pad.Pan = -0.15
	pad.Synth = synthPresetConfig(1)
	pad.FX.VerbOn = true
	pad.FX.VerbSize = 1.25
	pad.FX.VerbDecay = 2.4
	pad.FX.VerbMix = 0.34
	addChord := func(start, dur float64, pitches []int) {
		for _, p := range pitches {
			pad.Notes = append(pad.Notes, HowieNote{Pitch: p, Start: start, Dur: dur, Vel: 0.68})
		}
	}
	addChord(0, 3.8, []int{53, 56, 60, 63, 67})  // Fm9
	addChord(4, 3.8, []int{49, 53, 56, 60, 65})  // DbMaj7
	addChord(8, 3.8, []int{56, 60, 63, 67, 72})  // AbMaj7
	addChord(12, 3.8, []int{51, 55, 58, 60, 67}) // Eb6

	// Track 4: Shark Pluck Melody
	lead := newTrack(4, "Shark Pluck", TrackSynth)
	lead.Color = 0xffa855f7
	lead.Volume = 0.72
	lead.Pan = 0.18
	lead.Synth = synthPresetConfig(2)
	lead.FX.DelayOn = true
	lead.FX.DelayDiv = 1 // dotted 1/8
	lead.FX.DelayFB = 0.36
	lead.FX.DelayMix = 0.28
	lead.FX.VerbOn = true
	lead.FX.VerbSize = 1.0
	lead.FX.VerbDecay = 1.8
	lead.FX.VerbMix = 0.24
	lead.Notes = []HowieNote{
		// Bar 1
		{Pitch: 72, Start: 0.0, Dur: 0.5, Vel: 0.85},
		{Pitch: 75, Start: 0.75, Dur: 0.5, Vel: 0.80},
		{Pitch: 77, Start: 1.5, Dur: 0.5, Vel: 0.90},
		{Pitch: 75, Start: 2.25, Dur: 0.5, Vel: 0.78},
		{Pitch: 72, Start: 3.0, Dur: 0.75, Vel: 0.85},
		// Bar 2
		{Pitch: 73, Start: 4.0, Dur: 0.5, Vel: 0.88},
		{Pitch: 72, Start: 4.75, Dur: 0.5, Vel: 0.80},
		{Pitch: 68, Start: 5.5, Dur: 0.75, Vel: 0.82},
		{Pitch: 72, Start: 6.5, Dur: 0.5, Vel: 0.78},
		{Pitch: 75, Start: 7.25, Dur: 0.5, Vel: 0.84},
		// Bar 3
		{Pitch: 79, Start: 8.0, Dur: 0.5, Vel: 0.92},
		{Pitch: 77, Start: 8.75, Dur: 0.5, Vel: 0.84},
		{Pitch: 75, Start: 9.5, Dur: 0.5, Vel: 0.86},
		{Pitch: 72, Start: 10.25, Dur: 0.75, Vel: 0.80},
		{Pitch: 75, Start: 11.25, Dur: 0.5, Vel: 0.82},
		// Bar 4
		{Pitch: 77, Start: 12.0, Dur: 0.75, Vel: 0.90},
		{Pitch: 75, Start: 13.0, Dur: 0.5, Vel: 0.84},
		{Pitch: 72, Start: 13.75, Dur: 0.5, Vel: 0.82},
		{Pitch: 70, Start: 14.5, Dur: 0.5, Vel: 0.80},
		{Pitch: 72, Start: 15.25, Dur: 0.5, Vel: 0.88},
	}

	mfx := defaultFXConfig()
	mfx.CompOn = true
	mfx.CompThresh = -8
	mfx.CompRatio = 2.0
	mfx.EQOn = true
	mfx.EQLowDB = 0.8
	mfx.EQHighDB = 1.0

	return &HowieProject{
		Version:   appVersion,
		Name:      "Howie's Reef Beat",
		BPM:       124,
		Bars:      4,
		LoopOn:    true,
		LoopStart: 0,
		LoopEnd:   16,
		Swing:     0.06,
		MasterVol: 0.90,
		MasterFX:  mfx,
		ThemeID:   "howie",
		Tracks:    []*HowieTrack{drums, bass, pad, lead},
	}
}
