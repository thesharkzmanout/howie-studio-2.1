//go:build darwin

// macOS backend: talks over binary pipes + mmap framebuffer to the native Cocoa + CoreAudio frontend
// (Contents/MacOS/Howie-Studio compiled from packaging/macos/front.m).
package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Control protocol tags (Go <-> Cocoa front)
const (
	macMsgFrame    uint8 = 1 // Go -> Front: u32 w, u32 h, f32 scale
	macMsgOpenDlg  uint8 = 2 // Go -> Front: u16 titleLen, title, u16 extLen, ext
	macMsgSaveDlg  uint8 = 3 // Go -> Front: u16 titleLen, title, u16 defLen, def, u16 extLen, ext
	macMsgQuit     uint8 = 4 // Bidirectional

	macEvMouseMove uint8 = 10 // Front -> Go: f32 x, f32 y
	macEvMouseDown uint8 = 11 // Front -> Go: f32 x, f32 y, u8 btn, u8 mods
	macEvMouseUp   uint8 = 12 // Front -> Go: f32 x, f32 y, u8 btn, u8 mods
	macEvScroll    uint8 = 13 // Front -> Go: f32 dx, f32 dy
	macEvKeyDown   uint8 = 14 // Front -> Go: u8 mods, u16 keyLen, key
	macEvKeyUp     uint8 = 15 // Front -> Go: u8 mods, u16 keyLen, key
	macEvResize    uint8 = 16 // Front -> Go: u32 w, u32 h, f32 scale
	macEvDlgResult uint8 = 17 // Front -> Go: u8 ok, u16 pathLen, path
)

type macHost struct {
	outMu   sync.Mutex
	out     *bufio.Writer
	dlgCh   chan macDlgRes
	quitCh  chan struct{}
	fbData  []byte
	fbMaxW  int
	fbMaxH  int
}

type macDlgRes struct {
	path string
	ok   bool
}

func (m *macHost) sendFrame(c *Canvas) error {
	need := c.W * c.H * 4
	if need <= 0 || need > len(m.fbData) {
		return nil
	}
	src := unsafe.Slice((*byte)(unsafe.Pointer(&c.Pix[0])), need)
	copy(m.fbData[:need], src)

	var hdr [13]byte
	hdr[0] = macMsgFrame
	binary.LittleEndian.PutUint32(hdr[1:5], uint32(c.W))
	binary.LittleEndian.PutUint32(hdr[5:9], uint32(c.H))
	binary.LittleEndian.PutUint32(hdr[9:13], math.Float32bits(float32(c.S)))
	m.outMu.Lock()
	_, err := m.out.Write(hdr[:])
	if err == nil {
		err = m.out.Flush()
	}
	m.outMu.Unlock()
	return err
}

func (m *macHost) OpenFile(title, filterExt string) (string, bool) {
	m.outMu.Lock()
	var buf [5]byte
	buf[0] = macMsgOpenDlg
	binary.LittleEndian.PutUint16(buf[1:3], uint16(len(title)))
	_, _ = m.out.Write(buf[:3])
	_, _ = m.out.WriteString(title)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(filterExt)))
	_, _ = m.out.Write(buf[:2])
	_, _ = m.out.WriteString(filterExt)
	_ = m.out.Flush()
	m.outMu.Unlock()
	select {
	case res := <-m.dlgCh:
		return res.path, res.ok
	case <-m.quitCh:
		return "", false
	}
}

func (m *macHost) SaveFile(title, defaultName, filterExt string) (string, bool) {
	m.outMu.Lock()
	var buf [3]byte
	buf[0] = macMsgSaveDlg
	binary.LittleEndian.PutUint16(buf[1:3], uint16(len(title)))
	_, _ = m.out.Write(buf[:3])
	_, _ = m.out.WriteString(title)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(defaultName)))
	_, _ = m.out.Write(buf[:2])
	_, _ = m.out.WriteString(defaultName)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(filterExt)))
	_, _ = m.out.Write(buf[:2])
	_, _ = m.out.WriteString(filterExt)
	_ = m.out.Flush()
	m.outMu.Unlock()
	select {
	case res := <-m.dlgCh:
		return res.path, res.ok
	case <-m.quitCh:
		return "", false
	}
}

func runPlatformApp(eng *HowieEngine, openPath string) error {
	fbPath := os.Getenv("HOWIE_FB_PATH")
	if fbPath == "" {
		return errors.New("launch Howie Studio.app (not the inner Contents/Resources/studio helper directly), or pass --version / --screenshot")
	}
	fbFile, err := os.OpenFile(fbPath, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open framebuffer %s: %w", fbPath, err)
	}
	defer fbFile.Close()
	fi, err := fbFile.Stat()
	if err != nil || fi.Size() < 1280*800*4 {
		return errors.New("invalid framebuffer size")
	}
	fbData, err := syscall.Mmap(int(fbFile.Fd()), 0, int(fi.Size()), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("mmap framebuffer: %w", err)
	}
	defer syscall.Munmap(fbData)

	quitCh := make(chan struct{})
	host := &macHost{
		out:    bufio.NewWriterSize(os.Stdout, 4096),
		dlgCh:  make(chan macDlgRes, 2),
		quitCh: quitCh,
		fbData: fbData,
	}

	// Start dedicated CoreAudio feeder goroutine on fd HOWIE_AUDIO_FD
	stopAudio := make(chan struct{})
	if fdStr := os.Getenv("HOWIE_AUDIO_FD"); fdStr != "" {
		if fd, err := strconv.Atoi(fdStr); err == nil && fd >= 3 {
			audioFile := os.NewFile(uintptr(fd), "howie-audio")
			go func() {
				defer audioFile.Close()
				const blockFrames = 256
				samples := make([]float32, blockFrames*2)
				raw := unsafe.Slice((*byte)(unsafe.Pointer(&samples[0])), len(samples)*4)
				for {
					select {
					case <-stopAudio:
						return
					default:
					}
					eng.Render(samples)
					if _, err := audioFile.Write(raw); err != nil {
						return
					}
				}
			}()
		}
	}
	defer close(stopAudio)

	ui := newHowieStudioUI(eng, host)
	if openPath != "" {
		ui.savePath = openPath
	}
	canvas := newCanvas(1280, 800, 1.0)

	evCh := make(chan UIEvent, 256)

	// Read input events from Cocoa frontend on stdin
	go func() {
		defer close(quitCh)
		rd := bufio.NewReaderSize(os.Stdin, 8192)
		for {
			tag, err := rd.ReadByte()
			if err != nil {
				return
			}
			switch tag {
			case macMsgQuit:
				return
			case macEvMouseMove:
				var b [8]byte
				if _, err := io.ReadFull(rd, b[:]); err != nil {
					return
				}
				ev := UIEvent{
					Kind: EvMouseMove,
					X:    float64(math.Float32frombits(binary.LittleEndian.Uint32(b[0:4]))),
					Y:    float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4:8]))),
				}
				select {
				case evCh <- ev:
				default:
				}
			case macEvMouseDown, macEvMouseUp:
				var b [10]byte
				if _, err := io.ReadFull(rd, b[:]); err != nil {
					return
				}
				k := EvMouseDown
				if tag == macEvMouseUp {
					k = EvMouseUp
				}
				mods := b[9]
				evCh <- UIEvent{
					Kind:   k,
					X:      float64(math.Float32frombits(binary.LittleEndian.Uint32(b[0:4]))),
					Y:      float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4:8]))),
					Button: int(b[8]),
					Shift:  mods&1 != 0,
					Ctrl:   mods&2 != 0,
					Alt:    mods&4 != 0,
				}
			case macEvScroll:
				var b [8]byte
				if _, err := io.ReadFull(rd, b[:]); err != nil {
					return
				}
				evCh <- UIEvent{
					Kind: EvScroll,
					DX:   float64(math.Float32frombits(binary.LittleEndian.Uint32(b[0:4]))),
					DY:   float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4:8]))),
				}
			case macEvKeyDown, macEvKeyUp:
				var hdr [3]byte
				if _, err := io.ReadFull(rd, hdr[:]); err != nil {
					return
				}
				mods := hdr[0]
				n := int(binary.LittleEndian.Uint16(hdr[1:3]))
				kb := make([]byte, n)
				if _, err := io.ReadFull(rd, kb); err != nil {
					return
				}
				k := EvKeyDown
				if tag == macEvKeyUp {
					k = EvKeyUp
				}
				evCh <- UIEvent{
					Kind:  k,
					Key:   string(kb),
					Shift: mods&1 != 0,
					Ctrl:  mods&2 != 0,
					Alt:   mods&4 != 0,
				}
			case macEvResize:
				var b [12]byte
				if _, err := io.ReadFull(rd, b[:]); err != nil {
					return
				}
				w := int(binary.LittleEndian.Uint32(b[0:4]))
				h := int(binary.LittleEndian.Uint32(b[4:8]))
				sc := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[8:12])))
				evCh <- UIEvent{Kind: EvResize, W: w, H: h, Scale: sc}
			case macEvDlgResult:
				var hdr [3]byte
				if _, err := io.ReadFull(rd, hdr[:]); err != nil {
					return
				}
				ok := hdr[0] != 0
				n := int(binary.LittleEndian.Uint16(hdr[1:3]))
				pb := make([]byte, n)
				if _, err := io.ReadFull(rd, pb); err != nil {
					return
				}
				host.dlgCh <- macDlgRes{path: string(pb), ok: ok}
			}
		}
	}()

	// Initial frame
	ui.Draw(canvas)
	_ = host.sendFrame(canvas)

	tick := time.NewTicker(16 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-quitCh:
			return nil
		case ev := <-evCh:
			if ev.Kind == EvResize && ev.W > 0 && ev.H > 0 {
				if ev.W*ev.H*4 <= len(fbData) {
					canvas.resize(ev.W, ev.H, ev.Scale)
				}
			}
			ui.HandleEvent(ev)
		case <-tick.C:
			// Drain queued events before drawing
		drain:
			for {
				select {
				case ev := <-evCh:
					if ev.Kind == EvResize && ev.W > 0 && ev.H > 0 {
						if ev.W*ev.H*4 <= len(fbData) {
							canvas.resize(ev.W, ev.H, ev.Scale)
						}
					}
					ui.HandleEvent(ev)
				default:
					break drain
				}
			}
			ui.Draw(canvas)
			if err := host.sendFrame(canvas); err != nil {
				return nil
			}
		}
	}
}
