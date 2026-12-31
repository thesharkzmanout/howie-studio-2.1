// Howie Studio project (.howie), WAV, and AIFF/AIFC file I/O + offline mixdown export.
// Platforms: darwin, linux, windows
package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func howieProjectsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	dir := filepath.Join(home, "Documents", appFolder)
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func saveHowieProject(path string, proj *HowieProject) error {
	if !strings.HasSuffix(strings.ToLower(path), projectExt) {
		path += projectExt
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	proj.Version = appVersion
	b, err := json.MarshalIndent(proj, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0644)
}

func loadHowieProject(path string) (*HowieProject, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p HowieProject
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	if p.BPM < 40 || p.BPM > 240 {
		p.BPM = 120
	}
	if p.Bars < 1 {
		p.Bars = 4
	}
	if p.MasterVol <= 0 {
		p.MasterVol = 0.9
	}
	return &p, nil
}

// readWAV decodes uncompressed PCM (8/16/24/32-bit int) or 32-bit IEEE float WAV files.
func readWAV(data []byte) (L, R []float32, rate int, err error) {
	if len(data) < 44 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, nil, 0, errors.New("not a RIFF WAVE file")
	}
	var audioFmt, channels, bits uint16
	var raw []byte
	pos := 12
	for pos+8 <= len(data) {
		id := string(data[pos : pos+4])
		sz := int(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		if sz < 0 || pos+sz > len(data) {
			break
		}
		chunk := data[pos : pos+sz]
		switch id {
		case "fmt ":
			if len(chunk) >= 16 {
				audioFmt = binary.LittleEndian.Uint16(chunk[0:2])
				channels = binary.LittleEndian.Uint16(chunk[2:4])
				rate = int(binary.LittleEndian.Uint32(chunk[4:8]))
				bits = binary.LittleEndian.Uint16(chunk[14:16])
			}
		case "data":
			raw = chunk
		}
		pos += sz
		if sz&1 != 0 {
			pos++
		}
	}
	if rate <= 0 || channels == 0 || channels > 2 || len(raw) == 0 {
		return nil, nil, 0, errors.New("invalid or unsupported WAV format")
	}
	bps := int(bits) / 8
	if bps < 1 || bps > 4 {
		return nil, nil, 0, errors.New("unsupported WAV bit depth")
	}
	frameBytes := bps * int(channels)
	frames := len(raw) / frameBytes
	L = make([]float32, frames)
	R = make([]float32, frames)
	for i := 0; i < frames; i++ {
		for ch := 0; ch < int(channels); ch++ {
			off := i*frameBytes + ch*bps
			var v float32
			if audioFmt == 3 && bits == 32 {
				v = math.Float32frombits(binary.LittleEndian.Uint32(raw[off : off+4]))
			} else if audioFmt == 1 {
				switch bits {
				case 8:
					v = (float32(raw[off]) - 128) / 128.0
				case 16:
					v = float32(int16(binary.LittleEndian.Uint16(raw[off:off+2]))) / 32768.0
				case 24:
					s := int32(raw[off]) | int32(raw[off+1])<<8 | int32(raw[off+2])<<16
					if s&0x800000 != 0 {
						s |= ^0xffffff
					}
					v = float32(s) / 8388608.0
				case 32:
					v = float32(int32(binary.LittleEndian.Uint32(raw[off:off+4]))) / 2147483648.0
				}
			} else {
				return nil, nil, 0, errors.New("unsupported WAV encoding")
			}
			if ch == 0 {
				L[i] = v
			} else {
				R[i] = v
			}
		}
		if channels == 1 {
			R[i] = L[i]
		}
	}
	return L, R, rate, nil
}

func loadAudioClip(path string, startBeat float64) (*HowieAudioClip, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var L, R []float32
	var rate int
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".aif" || ext == ".aiff" || ext == ".aifc" {
		L, R, rate, err = readAIFF(b)
	} else {
		L, R, rate, err = readWAV(b)
	}
	if err != nil {
		return nil, err
	}
	// Build 128-bin waveform peak preview for timeline drawing
	bins := 128
	peaks := make([]float32, bins)
	step := len(L) / bins
	if step < 1 {
		step = 1
	}
	for i := 0; i < bins; i++ {
		s0 := i * step
		s1 := s0 + step
		if s1 > len(L) {
			s1 = len(L)
		}
		var pk float32
		for j := s0; j < s1; j++ {
			v := float32(math.Abs(float64(L[j])))
			if v > pk {
				pk = v
			}
		}
		peaks[i] = pk
	}
	return &HowieAudioClip{
		Name:   filepath.Base(path),
		Start:  startBeat,
		Rate:   rate,
		Left:   L,
		Right:  R,
		PeakHi: peaks,
	}, nil
}

// exportMixdownWAV renders the project offline into a 16-bit 48 kHz stereo WAV file.
func exportMixdownWAV(path string, proj *HowieProject) error {
	if proj == nil {
		return errors.New("nil project")
	}
	if !strings.HasSuffix(strings.ToLower(path), ".wav") {
		path += ".wav"
	}
	// Deep-copy project metadata via JSON round-trip so offline bounce never disrupts live playback
	b, err := json.Marshal(proj)
	if err != nil {
		return err
	}
	var clone HowieProject
	if err := json.Unmarshal(b, &clone); err != nil {
		return err
	}
	// Re-attach in-memory audio clips
	for i := range clone.Tracks {
		if i < len(proj.Tracks) {
			clone.Tracks[i].Clips = proj.Tracks[i].Clips
		}
	}
	clone.LoopOn = false
	eng := newHowieEngine(&clone)
	eng.playing = true
	eng.beatPos = 0

	bpm := clamp(clone.BPM, 40, 240)
	totalBeats := float64(clone.Bars) * 4.0
	tailSec := 1.5 // let reverb/delay tails ring out
	totalFrames := int((totalBeats*60.0/bpm + tailSec) * dawSampleRate)
	if totalFrames < dawSampleRate {
		totalFrames = dawSampleRate
	}

	pcm := make([]byte, totalFrames*4) // 2 channels * 2 bytes/sample
	blk := make([]float32, 512*2)
	written := 0
	for written < totalFrames {
		n := totalFrames - written
		if n > 512 {
			n = 512
		}
		eng.Render(blk[:n*2])
		for i := 0; i < n; i++ {
			sL := int16(clamp(float64(blk[i*2])*32767.0, -32768, 32767))
			sR := int16(clamp(float64(blk[i*2+1])*32767.0, -32768, 32767))
			off := (written + i) * 4
			binary.LittleEndian.PutUint16(pcm[off:off+2], uint16(sL))
			binary.LittleEndian.PutUint16(pcm[off+2:off+4], uint16(sR))
		}
		written += n
	}

	hdr := make([]byte, 44)
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+len(pcm)))
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(hdr[22:24], 2) // Stereo
	binary.LittleEndian.PutUint32(hdr[24:28], dawSampleRate)
	binary.LittleEndian.PutUint32(hdr[28:32], dawSampleRate*4)
	binary.LittleEndian.PutUint16(hdr[32:34], 4)
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], uint32(len(pcm)))

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(hdr); err != nil {
		return err
	}
	_, err = f.Write(pcm)
	return err
}
