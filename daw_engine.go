// Howie Studio real-time 48 kHz stereo audio & DSP engine.
// Uses our lifted Householder FDN hall reverb (hall.go) and fast dB math (fast.go).
// Platforms: darwin, linux, windows
package main

import (
	"math"
	"math/rand"
	"sync"
)

type dawBiquad struct {
	b0, b1, b2, a1, a2 float64
	z1L, z2L, z1R, z2R float64
}

func (q *dawBiquad) setShelf(low bool, freq, gainDB, sr float64) {
	A := math.Pow(10, gainDB/40)
	w0 := 2 * math.Pi * clamp(freq, 20, sr*0.45) / sr
	cs, sn := math.Cos(w0), math.Sin(w0)
	alpha := sn / 2 * math.Sqrt(2)
	sq := 2 * math.Sqrt(A) * alpha
	var b0, b1, b2, a0, a1, a2 float64
	if low {
		b0 = A * ((A + 1) - (A-1)*cs + sq)
		b1 = 2 * A * ((A - 1) - (A+1)*cs)
		b2 = A * ((A + 1) - (A-1)*cs - sq)
		a0 = (A + 1) + (A-1)*cs + sq
		a1 = -2 * ((A - 1) + (A+1)*cs)
		a2 = (A + 1) + (A-1)*cs - sq
	} else {
		b0 = A * ((A + 1) + (A-1)*cs + sq)
		b1 = -2 * A * ((A - 1) + (A+1)*cs)
		b2 = A * ((A + 1) + (A-1)*cs - sq)
		a0 = (A + 1) - (A-1)*cs + sq
		a1 = 2 * ((A - 1) - (A+1)*cs)
		a2 = (A + 1) - (A-1)*cs - sq
	}
	inv := 1 / a0
	q.b0, q.b1, q.b2, q.a1, q.a2 = b0*inv, b1*inv, b2*inv, a1*inv, a2*inv
}

func (q *dawBiquad) setPeak(freq, Q, gainDB, sr float64) {
	A := math.Pow(10, gainDB/40)
	w0 := 2 * math.Pi * clamp(freq, 20, sr*0.45) / sr
	cs, sn := math.Cos(w0), math.Sin(w0)
	alpha := sn / (2 * Q)
	b0 := 1 + alpha*A
	b1 := -2 * cs
	b2 := 1 - alpha*A
	a0 := 1 + alpha/A
	a1 := -2 * cs
	a2 := 1 - alpha/A
	inv := 1 / a0
	q.b0, q.b1, q.b2, q.a1, q.a2 = b0*inv, b1*inv, b2*inv, a1*inv, a2*inv
}

func (q *dawBiquad) process(L, R []float32) {
	b0, b1, b2, a1, a2 := q.b0, q.b1, q.b2, q.a1, q.a2
	z1L, z2L, z1R, z2R := q.z1L, q.z2L, q.z1R, q.z2R
	for i := range L {
		xL := float64(L[i])
		yL := b0*xL + z1L
		z1L = b1*xL - a1*yL + z2L
		z2L = b2*xL - a2*yL
		L[i] = float32(yL)

		xR := float64(R[i])
		yR := b0*xR + z1R
		z1R = b1*xR - a1*yR + z2R
		z2R = b2*xR - a2*yR
		R[i] = float32(yR)
	}
	q.z1L, q.z2L, q.z1R, q.z2R = z1L, z2L, z1R, z2R
}

type dawFXState struct {
	eqLo, eqMid, eqHi dawBiquad
	compEnv           float64
	compGR            float64
	dlyL, dlyR        []float32
	dlyPos            int
	dlyLP_L, dlyLP_R  float64
	reverb            *hall
	lastSize          float64
	lastDecay         float64
}

func newDAWFXState() *dawFXState {
	return &dawFXState{
		dlyL:      make([]float32, dawSampleRate*2),
		dlyR:      make([]float32, dawSampleRate*2),
		reverb:    newHall(1.0, 1.6, 5600),
		lastSize:  1.0,
		lastDecay: 1.6,
	}
}

func (st *dawFXState) process(L, R []float32, cfg HowieFXConfig, bpm float64) {
	n := len(L)
	if n == 0 {
		return
	}
	// 1. 3-Band EQ
	if cfg.EQOn {
		st.eqLo.setShelf(true, 130, cfg.EQLowDB, dawSampleRate)
		st.eqMid.setPeak(1250, 1.1, cfg.EQMidDB, dawSampleRate)
		st.eqHi.setShelf(false, 5800, cfg.EQHighDB, dawSampleRate)
		st.eqLo.process(L, R)
		st.eqMid.process(L, R)
		st.eqHi.process(L, R)
	}
	// 2. Soft-clip Tube Drive
	if cfg.DriveOn && cfg.DriveAmt > 0.001 {
		g := 1.0 + cfg.DriveAmt*7.5
		norm := 1.0 / math.Tanh(g)
		mix := clamp(cfg.DriveAmt*1.2, 0, 1)
		for i := 0; i < n; i++ {
			dl := float64(L[i])
			dr := float64(R[i])
			wl := math.Tanh(dl*g) * norm
			wr := math.Tanh(dr*g) * norm
			L[i] = float32(dl*(1-mix) + wl*mix)
			R[i] = float32(dr*(1-mix) + wr*mix)
		}
	}
	// 3. Stereo Compressor
	if cfg.CompOn {
		thresh := db2(cfg.CompThresh)
		ratio := clamp(cfg.CompRatio, 1, 16)
		att := math.Exp(-1.0 / (0.008 * dawSampleRate))
		rel := math.Exp(-1.0 / (0.120 * dawSampleRate))
		env := st.compEnv
		grMax := 0.0
		makeup := db2(-cfg.CompThresh * (1 - 1/ratio) * 0.35)
		for i := 0; i < n; i++ {
			pk := math.Max(math.Abs(float64(L[i])), math.Abs(float64(R[i])))
			if pk > env {
				env = att*env + (1-att)*pk
			} else {
				env = rel*env + (1-rel)*pk
			}
			gain := 1.0
			if env > thresh && env > 1e-6 {
				overDB := todb(env) - cfg.CompThresh
				redDB := overDB * (1 - 1/ratio)
				if redDB > grMax {
					grMax = redDB
				}
				gain = db2(-redDB)
			}
			tot := gain * makeup
			L[i] = float32(float64(L[i]) * tot)
			R[i] = float32(float64(R[i]) * tot)
		}
		st.compEnv = env
		st.compGR = st.compGR*0.7 + grMax*0.3
	} else {
		st.compGR *= 0.85
	}
	// 4. Tempo-synced Stereo Ping-Pong Delay
	if cfg.DelayOn && cfg.DelayMix > 0.001 {
		if bpm < 40 {
			bpm = 120
		}
		beats := 0.5
		switch cfg.DelayDiv {
		case 0:
			beats = 0.5 // 1/8
		case 1:
			beats = 0.75 // 1/8.
		case 2:
			beats = 1.0 // 1/4
		case 3:
			beats = 0.375 // 3/16
		}
		dSampL := int(beats * 60.0 / bpm * dawSampleRate)
		dSampR := int(float64(dSampL) * 0.75)
		dlen := len(st.dlyL)
		if dSampL >= dlen {
			dSampL = dlen - 1
		}
		if dSampR >= dlen {
			dSampR = dlen - 1
		}
		if dSampL < 64 {
			dSampL = 64
		}
		if dSampR < 64 {
			dSampR = 64
		}
		fb := clamp(cfg.DelayFB, 0, 0.85)
		mix := clamp(cfg.DelayMix, 0, 0.85)
		lpL, lpR := st.dlyLP_L, st.dlyLP_R
		pos := st.dlyPos
		for i := 0; i < n; i++ {
			rL := (pos - dSampL + dlen) % dlen
			rR := (pos - dSampR + dlen) % dlen
			tapL := float64(st.dlyL[rL])
			tapR := float64(st.dlyR[rR])
			lpL += 0.32 * (tapL - lpL)
			lpR += 0.32 * (tapR - lpR)
			inL := float64(L[i])
			inR := float64(R[i])
			// Ping-pong cross-feedback
			st.dlyL[pos] = float32(inL + lpR*fb)
			st.dlyR[pos] = float32(inR + lpL*fb)
			L[i] = float32(inL + lpL*mix)
			R[i] = float32(inR + lpR*mix)
			pos++
			if pos >= dlen {
				pos = 0
			}
		}
		st.dlyPos = pos
		st.dlyLP_L, st.dlyLP_R = lpL, lpR
	}
	// 5. Lifted 8-channel Householder FDN Hall Reverb (hall.go)
	if cfg.VerbOn && cfg.VerbMix > 0.001 {
		sz := clamp(cfg.VerbSize, 0.3, 2.2)
		dec := clamp(cfg.VerbDecay, 0.3, 6.0)
		if st.reverb == nil || math.Abs(sz-st.lastSize) > 0.03 || math.Abs(dec-st.lastDecay) > 0.05 {
			st.reverb = newHall(sz, dec, 5600)
			st.lastSize = sz
			st.lastDecay = dec
		}
		st.reverb.run(L, R, float32(clamp(cfg.VerbMix, 0, 0.85)))
	}
}

type synthVoice struct {
	active  bool
	trackID int
	pitch   int
	vel     float64
	phase   [3]float64
	subPh   float64
	env     float64
	stage   int // 0=attack, 1=decay, 2=sustain, 3=release
	relVal  float64
	lp      float64
	bp      float64
	rem     int // remaining gate samples (>0 for scheduled notes, -1 for live held)
}

type drumVoice struct {
	active  bool
	trackID int
	pad     int
	kit     int
	pos     int
	vel     float32
}

type drumKitBuffers struct {
	L [dawDrumPads][]float32
	R [dawDrumPads][]float32
}

func synthDrumKits() [4]drumKitBuffers {
	var kits [4]drumKitBuffers
	for k := 0; k < 4; k++ {
		rng := rand.New(rand.NewSource(int64(1337 + k*97)))
		// Pad 0: Kick
		{
			dur := int(0.45 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			fStart := []float64{155, 190, 145, 130}[k]
			fEnd := []float64{42, 52, 55, 48}[k]
			dec := []float64{0.34, 0.24, 0.19, 0.22}[k]
			ph := 0.0
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				f := fEnd + (fStart-fEnd)*math.Exp(-t*38)
				ph += f / dawSampleRate
				env := math.Exp(-t / dec)
				click := math.Sin(2*math.Pi*1200*t) * math.Exp(-t*220) * 0.25
				s := math.Tanh((math.Sin(2*math.Pi*ph)*1.35 + click) * env)
				L[i], R[i] = float32(s*0.95), float32(s*0.95)
			}
			kits[k].L[0], kits[k].R[0] = L, R
		}
		// Pad 1: Snare
		{
			dur := int(0.28 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			tone := []float64{185, 210, 195, 165}[k]
			dec := []float64{0.12, 0.15, 0.14, 0.11}[k]
			ph := 0.0
			hp := 0.0
			prev := 0.0
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				ph += (tone + 45*math.Exp(-t*50)) / dawSampleRate
				body := math.Sin(2*math.Pi*ph) * math.Exp(-t*24) * 0.55
				wn := rng.Float64()*2 - 1
				hp = 0.72 * (hp + wn - prev)
				prev = wn
				noise := hp * math.Exp(-t/dec) * 0.75
				s := math.Tanh((body + noise) * 1.2)
				L[i] = float32(s * 0.85)
				R[i] = float32(s * 0.85)
			}
			kits[k].L[1], kits[k].R[1] = L, R
		}
		// Pad 2: Clap
		{
			dur := int(0.26 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			bp1, bp2 := 0.0, 0.0
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				burst := 0.0
				for _, tap := range []float64{0, 0.011, 0.022, 0.032} {
					if t >= tap {
						dt := t - tap
						if tap < 0.03 {
							burst += math.Exp(-dt * 190)
						} else {
							burst += math.Exp(-dt * 16) * 0.85
						}
					}
				}
				wnL := rng.Float64()*2 - 1
				wnR := rng.Float64()*2 - 1
				bp1 += 0.25 * (wnL - bp1)
				bp2 += 0.25 * (wnR - bp2)
				L[i] = float32(math.Tanh((wnL-bp1)*burst*0.9) * 0.72)
				R[i] = float32(math.Tanh((wnR-bp2)*burst*0.9) * 0.72)
			}
			kits[k].L[2], kits[k].R[2] = L, R
		}
		// Pad 3: Closed Hat & Pad 4: Open Hat
		for _, pad := range []int{3, 4} {
			isOpen := pad == 4
			sec := 0.07
			if isOpen {
				sec = 0.38
			}
			dur := int(sec * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			freqs := []float64{322, 471, 619, 804, 1138, 1597}
			hpL, hpR, pL, pR := 0.0, 0.0, 0.0, 0.0
			tau := 0.022
			if isOpen {
				tau = 0.14
			}
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				metal := 0.0
				for _, f := range freqs {
					if math.Sin(2*math.Pi*f*(1+float64(k)*0.04)*t) > 0 {
						metal += 0.16
					} else {
						metal -= 0.16
					}
				}
				nL := metal*0.45 + (rng.Float64()*2-1)*0.55
				nR := metal*0.45 + (rng.Float64()*2-1)*0.55
				hpL = 0.85 * (hpL + nL - pL)
				hpR = 0.85 * (hpR + nR - pR)
				pL, pR = nL, nR
				env := math.Exp(-t / tau)
				L[i] = float32(hpL * env * 0.48)
				R[i] = float32(hpR * env * 0.48)
			}
			kits[k].L[pad], kits[k].R[pad] = L, R
		}
		// Pad 5: Low Tom
		{
			dur := int(0.32 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			ph := 0.0
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				f := 92 + 75*math.Exp(-t*18)
				ph += f / dawSampleRate
				s := math.Tanh(math.Sin(2*math.Pi*ph)*1.2) * math.Exp(-t*8.5)
				L[i], R[i] = float32(s*0.78), float32(s*0.72)
			}
			kits[k].L[5], kits[k].R[5] = L, R
		}
		// Pad 6: Rim / Perc
		{
			dur := int(0.11 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				s := (math.Sin(2*math.Pi*780*t)*0.6 + math.Sin(2*math.Pi*1640*t)*0.4) * math.Exp(-t*48)
				L[i], R[i] = float32(s*0.65), float32(s*0.72)
			}
			kits[k].L[6], kits[k].R[6] = L, R
		}
		// Pad 7: Crash
		{
			dur := int(0.95 * dawSampleRate)
			L, R := make([]float32, dur), make([]float32, dur)
			hpL, hpR, pL, pR := 0.0, 0.0, 0.0, 0.0
			for i := 0; i < dur; i++ {
				t := float64(i) / dawSampleRate
				nL := rng.Float64()*2 - 1
				nR := rng.Float64()*2 - 1
				hpL = 0.88 * (hpL + nL - pL)
				hpR = 0.88 * (hpR + nR - pR)
				pL, pR = nL, nR
				env := math.Exp(-t * 3.1)
				L[i] = float32(hpL * env * 0.42)
				R[i] = float32(hpR * env * 0.42)
			}
			kits[k].L[7], kits[k].R[7] = L, R
		}
	}
	return kits
}

type trackMeter struct {
	peakL, peakR float32
	holdL, holdR float32
}

type HowieEngine struct {
	mu           sync.Mutex
	proj         *HowieProject
	playing      bool
	metronome    bool
	beatPos      float64
	samplePos    int64
	voices       [48]synthVoice
	drumVoices   [24]drumVoice
	drumKits     [4]drumKitBuffers
	trackFX      map[int]*dawFXState
	masterFX     *dawFXState
	trackMeters  map[int]*trackMeter
	masterMeter  trackMeter
	metroRem     int
	metroFreq    float64
	metroPhase   float64
	tmpL, tmpR   []float32
	mixL, mixR   []float32
	limEnv       float64
}

func newHowieEngine(proj *HowieProject) *HowieEngine {
	if proj == nil {
		proj = newDemoProject()
	}
	return &HowieEngine{
		proj:        proj,
		drumKits:    synthDrumKits(),
		trackFX:     map[int]*dawFXState{},
		masterFX:    newDAWFXState(),
		trackMeters: map[int]*trackMeter{},
		tmpL:        make([]float32, 1024),
		tmpR:        make([]float32, 1024),
		mixL:        make([]float32, 1024),
		mixR:        make([]float32, 1024),
	}
}

func (e *HowieEngine) setProject(p *HowieProject) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.proj = p
	e.playing = false
	e.beatPos = 0
	e.samplePos = 0
	e.voices = [48]synthVoice{}
	e.drumVoices = [24]drumVoice{}
	e.trackFX = map[int]*dawFXState{}
	e.trackMeters = map[int]*trackMeter{}
	e.masterFX = newDAWFXState()
}

func (e *HowieEngine) setPlaying(play bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !play && e.playing {
		// Release scheduled voices cleanly
		for i := range e.voices {
			if e.voices[i].active && e.voices[i].rem >= 0 {
				e.voices[i].stage = 3
				e.voices[i].relVal = e.voices[i].env
			}
		}
	}
	e.playing = play
}

func (e *HowieEngine) stopAndRewind() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.playing = false
	e.beatPos = 0
	if e.proj != nil && e.proj.LoopOn {
		e.beatPos = e.proj.LoopStart
	}
	for i := range e.voices {
		e.voices[i].active = false
	}
	for i := range e.drumVoices {
		e.drumVoices[i].active = false
	}
}

func (e *HowieEngine) seekBeat(beat float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if beat < 0 {
		beat = 0
	}
	e.beatPos = beat
	for i := range e.voices {
		if e.voices[i].active && e.voices[i].rem >= 0 {
			e.voices[i].stage = 3
			e.voices[i].relVal = e.voices[i].env
		}
	}
}

func (e *HowieEngine) triggerNote(trackID, pitch int, vel float64, durSamples int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spawnSynthVoiceLocked(trackID, pitch, vel, durSamples)
}

func (e *HowieEngine) releaseNote(trackID, pitch int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := range e.voices {
		v := &e.voices[i]
		if v.active && v.trackID == trackID && v.pitch == pitch && v.rem < 0 {
			v.stage = 3
			v.relVal = v.env
		}
	}
}

func (e *HowieEngine) triggerDrum(trackID, kit, pad int, vel float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.spawnDrumVoiceLocked(trackID, kit, pad, vel)
}

func (e *HowieEngine) spawnSynthVoiceLocked(trackID, pitch int, vel float64, durSamples int) {
	slot := -1
	quietest := 999.0
	for i := range e.voices {
		if !e.voices[i].active {
			slot = i
			break
		}
		if e.voices[i].env < quietest {
			quietest = e.voices[i].env
			slot = i
		}
	}
	if slot < 0 {
		slot = 0
	}
	e.voices[slot] = synthVoice{
		active:  true,
		trackID: trackID,
		pitch:   pitch,
		vel:     clamp(vel, 0.05, 1.0),
		stage:   0,
		rem:     durSamples,
	}
}

func (e *HowieEngine) spawnDrumVoiceLocked(trackID, kit, pad int, vel float64) {
	if pad < 0 || pad >= dawDrumPads {
		return
	}
	if kit < 0 || kit >= len(e.drumKits) {
		kit = 0
	}
	// Closed hat (3) chokes Open hat (4)
	if pad == 3 {
		for i := range e.drumVoices {
			if e.drumVoices[i].active && e.drumVoices[i].trackID == trackID && e.drumVoices[i].pad == 4 {
				e.drumVoices[i].active = false
			}
		}
	}
	slot := 0
	maxPos := -1
	for i := range e.drumVoices {
		if !e.drumVoices[i].active {
			slot = i
			break
		}
		if e.drumVoices[i].pos > maxPos {
			maxPos = e.drumVoices[i].pos
			slot = i
		}
	}
	e.drumVoices[slot] = drumVoice{
		active:  true,
		trackID: trackID,
		pad:     pad,
		kit:     kit,
		pos:     0,
		vel:     float32(clamp(vel, 0.05, 1.0)),
	}
}

func polyBLEP(t, dt float64) float64 {
	if t < dt {
		t /= dt
		return t + t - t*t - 1
	}
	if t > 1-dt {
		t = (t - 1) / dt
		return t*t + t + t + 1
	}
	return 0
}

func midiFreq(pitch int) float64 {
	return 440.0 * math.Pow(2.0, float64(pitch-69)/12.0)
}

func (e *HowieEngine) ensureBufs(n int) {
	if len(e.tmpL) < n {
		e.tmpL = make([]float32, n)
		e.tmpR = make([]float32, n)
		e.mixL = make([]float32, n)
		e.mixR = make([]float32, n)
	}
}

// Render fills interleaved stereo float32 buffer (len = frames*2).
func (e *HowieEngine) Render(out []float32) {
	frames := len(out) / 2
	if frames <= 0 {
		return
	}
	restore := quickZero()
	defer restore()

	// Process in <=256-frame sub-blocks for tight MIDI/step timing
	off := 0
	for off < frames {
		chunk := frames - off
		if chunk > 256 {
			chunk = 256
		}
		e.renderBlock(out[off*2:(off+chunk)*2], chunk)
		off += chunk
	}
}

func (e *HowieEngine) renderBlock(out []float32, n int) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.ensureBufs(n)
	mixL := e.mixL[:n]
	mixR := e.mixR[:n]
	for i := 0; i < n; i++ {
		mixL[i], mixR[i] = 0, 0
	}

	p := e.proj
	if p == nil {
		for i := range out {
			out[i] = 0
		}
		return
	}
	bpm := clamp(p.BPM, 40, 240)
	beatsPerSample := bpm / (60.0 * dawSampleRate)
	blockBeats := beatsPerSample * float64(n)
	startBeat := e.beatPos
	endBeat := startBeat + blockBeats

	// Any solo active?
	anySolo := false
	for _, tr := range p.Tracks {
		if tr.Solo {
			anySolo = true
			break
		}
	}

	// Schedule transport events if playing
	if e.playing {
		loopEnd := float64(p.Bars) * 4.0
		if p.LoopOn && p.LoopEnd > p.LoopStart {
			loopEnd = p.LoopEnd
		}
		// Metronome beats
		if e.metronome {
			b0 := math.Floor(startBeat)
			if startBeat == 0 || math.Floor(endBeat) > b0 {
				nextBeat := int(math.Floor(endBeat))
				if startBeat == 0 {
					nextBeat = 0
				}
				e.metroRem = int(0.032 * dawSampleRate)
				e.metroPhase = 0
				if nextBeat%4 == 0 {
					e.metroFreq = 1320
				} else {
					e.metroFreq = 880
				}
			}
		}

		// Schedule track notes and drum steps in [startBeat, endBeat)
		for _, tr := range p.Tracks {
			audible := !tr.Mute && (!anySolo || tr.Solo)
			if !audible {
				continue
			}
			if tr.Kind == TrackDrums {
				// 16 steps per 4-beat bar (each step = 0.25 beat)
				step0 := int(math.Floor(startBeat * 4.0))
				step1 := int(math.Floor(endBeat * 4.0))
				for st := step0; st <= step1; st++ {
					if st < 0 {
						continue
					}
					stBeat := float64(st) * 0.25
					// Apply swing to odd 16th steps
					if st%2 == 1 && p.Swing > 0 {
						stBeat += p.Swing * 0.125
					}
					if stBeat >= startBeat && stBeat < endBeat {
						idx := st % dawDrumSteps
						for pad := 0; pad < dawDrumPads; pad++ {
							if !tr.PadMute[pad] && tr.Steps[pad][idx] > 0.01 {
								e.spawnDrumVoiceLocked(tr.ID, tr.DrumKit, pad, tr.Steps[pad][idx])
							}
						}
					}
				}
			} else if tr.Kind == TrackSynth || tr.Kind == TrackBass {
				for _, nt := range tr.Notes {
					if nt.Start >= startBeat && nt.Start < endBeat {
						durS := int(math.Max(0.04, nt.Dur) * 60.0 / bpm * dawSampleRate)
						e.spawnSynthVoiceLocked(tr.ID, nt.Pitch, nt.Vel, durS)
					}
				}
			}
		}

		e.beatPos = endBeat
		if p.LoopOn && loopEnd > p.LoopStart && e.beatPos >= loopEnd {
			e.beatPos = p.LoopStart + math.Mod(e.beatPos-loopEnd, loopEnd-p.LoopStart)
		} else if !p.LoopOn && e.beatPos >= float64(p.Bars)*4.0 {
			e.playing = false
			e.beatPos = 0
		}
	}

	// Render each track into tmpL/tmpR, apply track FX, pan & volume, accumulate into master
	for _, tr := range p.Tracks {
		audible := !tr.Mute && (!anySolo || tr.Solo)
		tL := e.tmpL[:n]
		tR := e.tmpR[:n]
		for i := 0; i < n; i++ {
			tL[i], tR[i] = 0, 0
		}

		if audible {
			// Synth / Bass voices belonging to this track
			sc := tr.Synth
			sr := float64(dawSampleRate)
			attInc := 1.0 / math.Max(1, sc.Attack*sr)
			decMul := math.Exp(-1.0 / math.Max(1, sc.Decay*sr))
			relMul := math.Exp(-1.0 / math.Max(1, sc.Release*sr))
			detRatio := math.Pow(2.0, sc.Detune/1200.0)
			for vi := range e.voices {
				v := &e.voices[vi]
				if !v.active || v.trackID != tr.ID {
					continue
				}
				baseF := midiFreq(v.pitch)
				dt0 := baseF / sr
				dt1 := baseF * detRatio / sr
				dt2 := baseF / detRatio / sr
				subDt := baseF * 0.5 / sr
				q := clamp(1.0-sc.Reso, 0.12, 1.0)
				for i := 0; i < n; i++ {
					if v.rem > 0 {
						v.rem--
						if v.rem == 0 && v.stage < 3 {
							v.stage = 3
							v.relVal = v.env
						}
					}
					switch v.stage {
					case 0:
						v.env += attInc
						if v.env >= 1.0 {
							v.env = 1.0
							v.stage = 1
						}
					case 1:
						v.env = sc.Sustain + (v.env-sc.Sustain)*decMul
						if math.Abs(v.env-sc.Sustain) < 1e-4 {
							v.stage = 2
						}
					case 2:
						v.env = sc.Sustain
					case 3:
						v.env *= relMul
						if v.env < 1e-4 {
							v.active = false
							break
						}
					}
					if !v.active {
						break
					}

					oscL, oscR := 0.0, 0.0
					switch sc.Wave {
					case 0: // Saw
						s := 2*v.phase[0] - 1 - polyBLEP(v.phase[0], dt0)
						oscL, oscR = s, s
					case 1: // Square
						s := 1.0
						if v.phase[0] >= 0.5 {
							s = -1.0
						}
						s += polyBLEP(v.phase[0], dt0)
						s -= polyBLEP(math.Mod(v.phase[0]+0.5, 1.0), dt0)
						oscL, oscR = s*0.75, s*0.75
					case 2: // Triangle + slight harmonic
						s := 4*math.Abs(v.phase[0]-0.5) - 1
						oscL, oscR = s, s
					case 3: // Sine (warm 808 with slight 2nd harmonic)
						s := math.Sin(2*math.Pi*v.phase[0]) + 0.12*math.Sin(4*math.Pi*v.phase[0])
						oscL, oscR = s, s
					default: // Supersaw 3-voice stereo unison
						s0 := 2*v.phase[0] - 1 - polyBLEP(v.phase[0], dt0)
						s1 := 2*v.phase[1] - 1 - polyBLEP(v.phase[1], dt1)
						s2 := 2*v.phase[2] - 1 - polyBLEP(v.phase[2], dt2)
						oscL = (s0*0.5 + s1*0.6 + s2*0.2) * 0.65
						oscR = (s0*0.5 + s1*0.2 + s2*0.6) * 0.65
					}
					if sc.SubMix > 0.01 {
						sub := math.Sin(2*math.Pi*v.subPh) * sc.SubMix * 0.6
						oscL += sub
						oscR += sub
					}
					v.phase[0] += dt0
					if v.phase[0] >= 1 {
						v.phase[0] -= 1
					}
					v.phase[1] += dt1
					if v.phase[1] >= 1 {
						v.phase[1] -= 1
					}
					v.phase[2] += dt2
					if v.phase[2] >= 1 {
						v.phase[2] -= 1
					}
					v.subPh += subDt
					if v.subPh >= 1 {
						v.subPh -= 1
					}

					// 2-pole SVF lowpass filter
					cut := clamp(sc.Cutoff+sc.EnvDepth*v.env*v.vel, 60, 18000)
					f := 2.0 * math.Sin(math.Pi*cut/sr)
					if f > 0.9 {
						f = 0.9
					}
					mono := 0.5 * (oscL + oscR)
					v.lp += f * v.bp
					hp := mono - v.lp - q*v.bp
					v.bp += f * hp
					// Preserve stereo width from unison
					diff := 0.5 * (oscL - oscR)
					gain := v.env * v.vel * 0.24
					tL[i] += float32((v.lp + diff*0.5) * gain)
					tR[i] += float32((v.lp - diff*0.5) * gain)
				}
			}

			// Drum voices belonging to this track
			for di := range e.drumVoices {
				dv := &e.drumVoices[di]
				if !dv.active || dv.trackID != tr.ID {
					continue
				}
				bufL := e.drumKits[dv.kit].L[dv.pad]
				bufR := e.drumKits[dv.kit].R[dv.pad]
				for i := 0; i < n; i++ {
					if dv.pos >= len(bufL) {
						dv.active = false
						break
					}
					tL[i] += bufL[dv.pos] * dv.vel
					tR[i] += bufR[dv.pos] * dv.vel
					dv.pos++
				}
			}

			// Audio clips on this track (when playing)
			if e.playing && len(tr.Clips) > 0 {
				for _, clip := range tr.Clips {
					if len(clip.Left) == 0 {
						continue
					}
					rate := clip.Rate
					if rate <= 0 {
						rate = dawSampleRate
					}
					ratio := float64(rate) / float64(dawSampleRate)
					for i := 0; i < n; i++ {
						curBeat := startBeat + float64(i)*beatsPerSample
						if curBeat < clip.Start {
							continue
						}
						sec := (curBeat - clip.Start) * 60.0 / bpm
						fIdx := sec * float64(dawSampleRate) * ratio
						idx := int(fIdx)
						if idx >= 0 && idx+1 < len(clip.Left) {
							frac := float32(fIdx - float64(idx))
							sL := clip.Left[idx]*(1-frac) + clip.Left[idx+1]*frac
							sR := sL
							if idx+1 < len(clip.Right) {
								sR = clip.Right[idx]*(1-frac) + clip.Right[idx+1]*frac
							}
							tL[i] += sL
							tR[i] += sR
						}
					}
				}
			}
		}

		// Per-track FX chain (keep tails ringing even if paused)
		fx := e.trackFX[tr.ID]
		if fx == nil {
			fx = newDAWFXState()
			e.trackFX[tr.ID] = fx
		}
		fx.process(tL, tR, tr.FX, bpm)

		// Equal-power pan & volume fader
		panAngle := (clamp(tr.Pan, -1, 1) + 1.0) * math.Pi * 0.25
		gL := float32(tr.Volume * math.Cos(panAngle))
		gR := float32(tr.Volume * math.Sin(panAngle))
		var pkL, pkR float32
		for i := 0; i < n; i++ {
			sL := tL[i] * gL
			sR := tR[i] * gR
			if audible {
				mixL[i] += sL
				mixR[i] += sR
			}
			aL := float32(math.Abs(float64(sL)))
			aR := float32(math.Abs(float64(sR)))
			if aL > pkL {
				pkL = aL
			}
			if aR > pkR {
				pkR = aR
			}
		}
		tm := e.trackMeters[tr.ID]
		if tm == nil {
			tm = &trackMeter{}
			e.trackMeters[tr.ID] = tm
		}
		tm.peakL = float32(math.Max(float64(pkL), float64(tm.peakL)*0.86))
		tm.peakR = float32(math.Max(float64(pkR), float64(tm.peakR)*0.86))
		if pkL > tm.holdL {
			tm.holdL = pkL
		} else {
			tm.holdL *= 0.985
		}
		if pkR > tm.holdR {
			tm.holdR = pkR
		} else {
			tm.holdR *= 0.985
		}
	}

	// Metronome click
	if e.metroRem > 0 {
		for i := 0; i < n && e.metroRem > 0; i++ {
			env := float64(e.metroRem) / (0.032 * dawSampleRate)
			s := float32(math.Sin(2*math.Pi*e.metroPhase) * env * env * 0.35)
			mixL[i] += s
			mixR[i] += s
			e.metroPhase += e.metroFreq / dawSampleRate
			e.metroRem--
		}
	}

	// Master FX chain
	e.masterFX.process(mixL, mixR, p.MasterFX, bpm)

	// Master Volume + Brickwall Limiter (guarantees finite non-clipping output)
	mVol := float64(clamp(p.MasterVol, 0, 1.5))
	var mPkL, mPkR float32
	for i := 0; i < n; i++ {
		sL := float64(mixL[i]) * mVol
		sR := float64(mixR[i]) * mVol
		if math.IsNaN(sL) || math.IsInf(sL, 0) {
			sL = 0
		}
		if math.IsNaN(sR) || math.IsInf(sR, 0) {
			sR = 0
		}
		pk := math.Max(math.Abs(sL), math.Abs(sR))
		if pk > e.limEnv {
			e.limEnv = pk
		} else {
			e.limEnv = e.limEnv*0.9994 + pk*0.0006
		}
		if e.limEnv > 0.94 {
			g := 0.94 / e.limEnv
			sL *= g
			sR *= g
		}
		// Final gentle safety clip
		sL = math.Tanh(sL)
		sR = math.Tanh(sR)
		out[i*2] = float32(sL)
		out[i*2+1] = float32(sR)
		if float32(math.Abs(sL)) > mPkL {
			mPkL = float32(math.Abs(sL))
		}
		if float32(math.Abs(sR)) > mPkR {
			mPkR = float32(math.Abs(sR))
		}
	}
	e.masterMeter.peakL = float32(math.Max(float64(mPkL), float64(e.masterMeter.peakL)*0.86))
	e.masterMeter.peakR = float32(math.Max(float64(mPkR), float64(e.masterMeter.peakR)*0.86))
	if mPkL > e.masterMeter.holdL {
		e.masterMeter.holdL = mPkL
	} else {
		e.masterMeter.holdL *= 0.985
	}
	if mPkR > e.masterMeter.holdR {
		e.masterMeter.holdR = mPkR
	} else {
		e.masterMeter.holdR *= 0.985
	}
	e.samplePos += int64(n)
}
