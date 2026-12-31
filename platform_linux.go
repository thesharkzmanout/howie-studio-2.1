//go:build linux

// Pure-Go Linux backend (CGO_ENABLED=0):
// - Direct X11 wire protocol over Unix socket (/tmp/.X11-unix/X<N>) with .Xauthority cookie support
// - Real-time 48 kHz stereo audio via PipeWire (pw-cat), PulseAudio (pacat), or ALSA (aplay)
// - Native Open/Save file pickers via zenity or kdialog
package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type linuxDialogs struct{}

func (d *linuxDialogs) OpenFile(title, filterExt string) (string, bool) {
	if path, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command(path, "--file-selection", "--title="+title).Output()
		if err == nil {
			s := strings.TrimSpace(string(out))
			return s, s != ""
		}
	}
	if path, err := exec.LookPath("kdialog"); err == nil {
		out, err := exec.Command(path, "--getopenfilename", howieProjectsDir(), "--title", title).Output()
		if err == nil {
			s := strings.TrimSpace(string(out))
			return s, s != ""
		}
	}
	return "", false
}

func (d *linuxDialogs) SaveFile(title, defaultName, filterExt string) (string, bool) {
	defPath := filepath.Join(howieProjectsDir(), defaultName)
	if path, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command(path, "--file-selection", "--save", "--confirm-overwrite", "--title="+title, "--filename="+defPath).Output()
		if err == nil {
			s := strings.TrimSpace(string(out))
			return s, s != ""
		}
	}
	if path, err := exec.LookPath("kdialog"); err == nil {
		out, err := exec.Command(path, "--getsavefilename", defPath, "--title", title).Output()
		if err == nil {
			s := strings.TrimSpace(string(out))
			return s, s != ""
		}
	}
	return "", false
}

func startLinuxAudio(eng *HowieEngine, stop <-chan struct{}) {
	// Pick best available desktop sound server CLI
	var cmd *exec.Cmd
	if p, err := exec.LookPath("pw-cat"); err == nil {
		cmd = exec.Command(p, "--playback", "--rate", "48000", "--channels", "2", "--format", "s16", "-")
	} else if p, err := exec.LookPath("pacat"); err == nil {
		cmd = exec.Command(p, "--playback", "--rate=48000", "--channels=2", "--format=s16le", "--latency-msec=30")
	} else if p, err := exec.LookPath("aplay"); err == nil {
		cmd = exec.Command(p, "-q", "-t", "raw", "-f", "S16_LE", "-r", "48000", "-c", "2")
	}
	if cmd == nil {
		return
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}()

	const frames = 512
	fbuf := make([]float32, frames*2)
	pbuf := make([]byte, frames*4)
	for {
		select {
		case <-stop:
			return
		default:
		}
		eng.Render(fbuf)
		for i := 0; i < frames; i++ {
			sL := int16(clamp(float64(fbuf[i*2])*32767.0, -32768, 32767))
			sR := int16(clamp(float64(fbuf[i*2+1])*32767.0, -32768, 32767))
			binary.LittleEndian.PutUint16(pbuf[i*4:i*4+2], uint16(sL))
			binary.LittleEndian.PutUint16(pbuf[i*4+2:i*4+4], uint16(sR))
		}
		if _, err := stdin.Write(pbuf); err != nil {
			return
		}
	}
}

// ============================================================================
// Pure-Go X11 Wire Protocol Client (Zero CGO)
// ============================================================================

type x11Client struct {
	conn       net.Conn
	wMu        sync.Mutex
	w          *bufio.Writer
	r          *bufio.Reader
	ridBase    uint32
	ridMask    uint32
	nextRID    uint32
	rootWin    uint32
	rootVisual uint32
	rootDepth  uint8
	maxReqLen  int // in bytes
	minKeycode uint8
	maxKeycode uint8
	keysyms    []uint32
	symsPerKey int
}

func readXAuthority(displayNum string) (name string, data []byte) {
	authPath := os.Getenv("XAUTHORITY")
	if authPath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			authPath = filepath.Join(home, ".Xauthority")
		}
	}
	b, err := os.ReadFile(authPath)
	if err != nil {
		return "", nil
	}
	readStr := func(pos int) (string, int, bool) {
		if pos+2 > len(b) {
			return "", pos, false
		}
		n := int(binary.BigEndian.Uint16(b[pos : pos+2]))
		pos += 2
		if pos+n > len(b) {
			return "", pos, false
		}
		return string(b[pos : pos+n]), pos + n, true
	}
	pos := 0
	for pos+2 <= len(b) {
		pos += 2 // family
		_, p1, ok := readStr(pos)
		if !ok {
			break
		}
		num, p2, ok := readStr(p1)
		if !ok {
			break
		}
		aname, p3, ok := readStr(p2)
		if !ok {
			break
		}
		adata, p4, ok := readStr(p3)
		if !ok {
			break
		}
		pos = p4
		if num == "" || num == displayNum {
			return aname, []byte(adata)
		}
	}
	return "", nil
}

func dialX11() (*x11Client, error) {
	disp := os.Getenv("DISPLAY")
	if disp == "" {
		return nil, errors.New("DISPLAY is not set (use --screenshot or --version in headless mode)")
	}
	host := ""
	dnum := "0"
	if idx := strings.LastIndex(disp, ":"); idx >= 0 {
		host = disp[:idx]
		rest := disp[idx+1:]
		if dot := strings.Index(rest, "."); dot >= 0 {
			rest = rest[:dot]
		}
		dnum = rest
	}
	var conn net.Conn
	var err error
	if host == "" || host == "unix" {
		conn, err = net.Dial("unix", "/tmp/.X11-unix/X"+dnum)
	} else {
		port, _ := strconv.Atoi(dnum)
		conn, err = net.Dial("tcp", fmt.Sprintf("%s:%d", host, 6000+port))
	}
	if err != nil {
		return nil, fmt.Errorf("connect X11 %s: %w", disp, err)
	}

	authName, authData := readXAuthority(dnum)
	pad4 := func(n int) int { return (4 - (n % 4)) % 4 }
	req := make([]byte, 12+len(authName)+pad4(len(authName))+len(authData)+pad4(len(authData)))
	req[0] = 'l' // little-endian
	binary.LittleEndian.PutUint16(req[2:4], 11)
	binary.LittleEndian.PutUint16(req[4:6], 0)
	binary.LittleEndian.PutUint16(req[6:8], uint16(len(authName)))
	binary.LittleEndian.PutUint16(req[8:10], uint16(len(authData)))
	p := 12
	copy(req[p:], authName)
	p += len(authName) + pad4(len(authName))
	copy(req[p:], authData)
	if _, err := conn.Write(req); err != nil {
		conn.Close()
		return nil, err
	}

	rd := bufio.NewReaderSize(conn, 65536)
	var hdr [8]byte
	if _, err := io.ReadFull(rd, hdr[:]); err != nil {
		conn.Close()
		return nil, err
	}
	extraLen := int(binary.LittleEndian.Uint16(hdr[6:8])) * 4
	body := make([]byte, extraLen)
	if _, err := io.ReadFull(rd, body); err != nil {
		conn.Close()
		return nil, err
	}
	if hdr[0] != 1 {
		conn.Close()
		return nil, fmt.Errorf("X11 connection refused (status %d)", hdr[0])
	}

	c := &x11Client{
		conn:       conn,
		w:          bufio.NewWriterSize(conn, 262144),
		r:          rd,
		ridBase:    binary.LittleEndian.Uint32(body[4:8]),
		ridMask:    binary.LittleEndian.Uint32(body[8:12]),
		maxReqLen:  int(binary.LittleEndian.Uint16(body[18:20])) * 4,
		minKeycode: body[26],
		maxKeycode: body[27],
	}
	if c.maxReqLen < 16384 {
		c.maxReqLen = 16384
	}
	vendorLen := int(binary.LittleEndian.Uint16(body[16:18]))
	numFormats := int(body[21])
	off := 32 + vendorLen + pad4(vendorLen) + numFormats*8
	if off+40 > len(body) {
		conn.Close()
		return nil, errors.New("X11 setup screen truncated")
	}
	c.rootWin = binary.LittleEndian.Uint32(body[off : off+4])
	c.rootVisual = binary.LittleEndian.Uint32(body[off+32 : off+36])
	c.rootDepth = body[off+38]
	return c, nil
}

func (x *x11Client) allocID() uint32 {
	id := x.ridBase | (x.nextRID & x.ridMask)
	x.nextRID++
	return id
}

func (x *x11Client) writeReq(b []byte) error {
	x.wMu.Lock()
	_, err := x.w.Write(b)
	if err == nil {
		err = x.w.Flush()
	}
	x.wMu.Unlock()
	return err
}

func (x *x11Client) internAtom(name string) uint32 {
	pad := (4 - (len(name) % 4)) % 4
	tot := 8 + len(name) + pad
	req := make([]byte, tot)
	req[0] = 16 // InternAtom
	req[1] = 0
	binary.LittleEndian.PutUint16(req[2:4], uint16(tot/4))
	binary.LittleEndian.PutUint16(req[4:6], uint16(len(name)))
	copy(req[8:], name)
	if err := x.writeReq(req); err != nil {
		return 0
	}
	for {
		var rep [32]byte
		if _, err := io.ReadFull(x.r, rep[:]); err != nil {
			return 0
		}
		if rep[0] == 1 {
			return binary.LittleEndian.Uint32(rep[8:12])
		}
	}
}

func (x *x11Client) loadKeymap() {
	count := x.maxKeycode - x.minKeycode + 1
	req := make([]byte, 8)
	req[0] = 101 // GetKeyboardMapping
	binary.LittleEndian.PutUint16(req[2:4], 2)
	req[4] = x.minKeycode
	req[5] = count
	if err := x.writeReq(req); err != nil {
		return
	}
	for {
		var rep [32]byte
		if _, err := io.ReadFull(x.r, rep[:]); err != nil {
			return
		}
		if rep[0] == 1 {
			x.symsPerKey = int(rep[1])
			extra := int(binary.LittleEndian.Uint32(rep[4:8])) * 4
			buf := make([]byte, extra)
			if _, err := io.ReadFull(x.r, buf); err != nil {
				return
			}
			x.keysyms = make([]uint32, extra/4)
			for i := range x.keysyms {
				x.keysyms[i] = binary.LittleEndian.Uint32(buf[i*4 : i*4+4])
			}
			return
		}
	}
}

func (x *x11Client) keyName(keycode uint8) string {
	if keycode < x.minKeycode || x.symsPerKey <= 0 {
		return ""
	}
	idx := int(keycode-x.minKeycode) * x.symsPerKey
	if idx < 0 || idx >= len(x.keysyms) {
		return ""
	}
	sym := x.keysyms[idx]
	switch sym {
	case 0x0020:
		return "space"
	case 0xFF0D, 0xFF8D:
		return "enter"
	case 0xFF1B:
		return "escape"
	case 0xFF08:
		return "backspace"
	case 0xFFFF:
		return "delete"
	case 0xFFBE:
		return "f1"
	case 0xFF51:
		return "left"
	case 0xFF52:
		return "up"
	case 0xFF53:
		return "right"
	case 0xFF54:
		return "down"
	}
	if sym >= 'A' && sym <= 'Z' {
		return string(rune(sym + 32))
	}
	if (sym >= 'a' && sym <= 'z') || (sym >= '0' && sym <= '9') {
		return string(rune(sym))
	}
	return ""
}

func (x *x11Client) createWindow(w, h uint16) uint32 {
	wid := x.allocID()
	// EventMask: KeyPress|KeyRelease|ButtonPress|ButtonRelease|PointerMotion|Exposure|StructureNotify
	mask := uint32(0x00000001 | 0x00000002 | 0x00000004 | 0x00000008 | 0x00000040 | 0x00008000 | 0x00020000)
	req := make([]byte, 36)
	req[0] = 1 // CreateWindow
	req[1] = x.rootDepth
	binary.LittleEndian.PutUint16(req[2:4], 9)
	binary.LittleEndian.PutUint32(req[4:8], wid)
	binary.LittleEndian.PutUint32(req[8:12], x.rootWin)
	binary.LittleEndian.PutUint16(req[16:18], w)
	binary.LittleEndian.PutUint16(req[18:20], h)
	binary.LittleEndian.PutUint16(req[22:24], 1) // InputOutput
	binary.LittleEndian.PutUint32(req[24:28], x.rootVisual)
	binary.LittleEndian.PutUint32(req[28:32], 0x00000800) // CWEventMask
	binary.LittleEndian.PutUint32(req[32:36], mask)
	_ = x.writeReq(req)
	return wid
}

func (x *x11Client) createGC(wid uint32) uint32 {
	gc := x.allocID()
	req := make([]byte, 16)
	req[0] = 55 // CreateGC
	binary.LittleEndian.PutUint16(req[2:4], 4)
	binary.LittleEndian.PutUint32(req[4:8], gc)
	binary.LittleEndian.PutUint32(req[8:12], wid)
	_ = x.writeReq(req)
	return gc
}

func (x *x11Client) changeProp(wid, prop, typ uint32, fmtBits uint8, data []byte) {
	pad := (4 - (len(data) % 4)) % 4
	tot := 24 + len(data) + pad
	req := make([]byte, tot)
	req[0] = 18 // ChangeProperty
	req[1] = 0  // Replace
	binary.LittleEndian.PutUint16(req[2:4], uint16(tot/4))
	binary.LittleEndian.PutUint32(req[4:8], wid)
	binary.LittleEndian.PutUint32(req[8:12], prop)
	binary.LittleEndian.PutUint32(req[12:16], typ)
	req[16] = fmtBits
	binary.LittleEndian.PutUint32(req[20:24], uint32(len(data)/(int(fmtBits)/8)))
	copy(req[24:], data)
	_ = x.writeReq(req)
}

func (x *x11Client) mapWindow(wid uint32) {
	req := make([]byte, 8)
	req[0] = 8 // MapWindow
	binary.LittleEndian.PutUint16(req[2:4], 2)
	binary.LittleEndian.PutUint32(req[4:8], wid)
	_ = x.writeReq(req)
}

func (x *x11Client) putCanvas(wid, gc uint32, c *Canvas) error {
	if c.W <= 0 || c.H <= 0 || len(c.Pix) < c.W*c.H {
		return nil
	}
	rowBytes := c.W * 4
	maxPayload := x.maxReqLen - 64
	if maxPayload > 131072 {
		maxPayload = 131072
	}
	stripRows := maxPayload / rowBytes
	if stripRows < 1 {
		stripRows = 1
	}

	x.wMu.Lock()
	defer x.wMu.Unlock()
	var hdr [24]byte
	rowBuf := make([]byte, stripRows*rowBytes)
	for y := 0; y < c.H; y += stripRows {
		rh := stripRows
		if y+rh > c.H {
			rh = c.H - y
		}
		dataBytes := rh * rowBytes
		reqBytes := 24 + dataBytes
		hdr[0] = 72 // PutImage
		hdr[1] = 2  // ZPixmap
		binary.LittleEndian.PutUint16(hdr[2:4], uint16(reqBytes/4))
		binary.LittleEndian.PutUint32(hdr[4:8], wid)
		binary.LittleEndian.PutUint32(hdr[8:12], gc)
		binary.LittleEndian.PutUint16(hdr[12:14], uint16(c.W))
		binary.LittleEndian.PutUint16(hdr[14:16], uint16(rh))
		binary.LittleEndian.PutUint16(hdr[16:18], 0)
		binary.LittleEndian.PutUint16(hdr[18:20], uint16(y))
		hdr[20] = 0
		hdr[21] = x.rootDepth
		if _, err := x.w.Write(hdr[:]); err != nil {
			return err
		}
		out := rowBuf[:dataBytes]
		p := 0
		for row := 0; row < rh; row++ {
			base := (y + row) * c.W
			for col := 0; col < c.W; col++ {
				binary.LittleEndian.PutUint32(out[p:p+4], c.Pix[base+col])
				p += 4
			}
		}
		if _, err := x.w.Write(out); err != nil {
			return err
		}
	}
	return x.w.Flush()
}

func runPlatformApp(eng *HowieEngine, openPath string) error {
	x11, err := dialX11()
	if err != nil {
		return err
	}
	defer x11.conn.Close()

	x11.loadKeymap()
	wmProtocols := x11.internAtom("WM_PROTOCOLS")
	wmDelete := x11.internAtom("WM_DELETE_WINDOW")
	utf8Str := x11.internAtom("UTF8_STRING")
	netWMName := x11.internAtom("_NET_WM_NAME")

	win := x11.createWindow(1280, 800)
	gc := x11.createGC(win)
	title := []byte(appName + " " + appVersion)
	x11.changeProp(win, 39, 31, 8, title) // WM_NAME = STRING
	if netWMName != 0 && utf8Str != 0 {
		x11.changeProp(win, netWMName, utf8Str, 8, title)
	}
	if wmProtocols != 0 && wmDelete != 0 {
		var del [4]byte
		binary.LittleEndian.PutUint32(del[:], wmDelete)
		x11.changeProp(win, wmProtocols, 4, 32, del[:])
	}
	x11.mapWindow(win)

	stopAudio := make(chan struct{})
	go startLinuxAudio(eng, stopAudio)
	defer close(stopAudio)

	ui := newHowieStudioUI(eng, &linuxDialogs{})
	if openPath != "" {
		ui.savePath = openPath
	}
	canvas := newCanvas(1280, 800, 1.0)

	evCh := make(chan UIEvent, 128)
	quitCh := make(chan struct{})

	go func() {
		defer close(quitCh)
		var ev [32]byte
		for {
			if _, err := io.ReadFull(x11.r, ev[:]); err != nil {
				return
			}
			code := ev[0] & 0x7f
			switch code {
			case 2, 3: // KeyPress / KeyRelease
				k := x11.keyName(ev[1])
				if k != "" {
					st := binary.LittleEndian.Uint16(ev[28:30])
					kind := EvKeyDown
					if code == 3 {
						kind = EvKeyUp
					}
					evCh <- UIEvent{Kind: kind, Key: k, Shift: st&1 != 0, Ctrl: st&4 != 0, Alt: st&8 != 0}
				}
			case 4, 5: // ButtonPress / ButtonRelease
				btn := int(ev[1])
				ex := float64(int16(binary.LittleEndian.Uint16(ev[24:26])))
				ey := float64(int16(binary.LittleEndian.Uint16(ev[26:28])))
				st := binary.LittleEndian.Uint16(ev[28:30])
				if code == 4 && (btn == 4 || btn == 5) {
					dy := 1.0
					if btn == 5 {
						dy = -1.0
					}
					evCh <- UIEvent{Kind: EvScroll, DY: dy}
					continue
				}
				mapped := 0
				if btn == 1 {
					mapped = 1
				} else if btn == 3 {
					mapped = 2
				}
				if mapped != 0 {
					kind := EvMouseDown
					if code == 5 {
						kind = EvMouseUp
					}
					evCh <- UIEvent{Kind: kind, X: ex, Y: ey, Button: mapped, Shift: st&1 != 0, Ctrl: st&4 != 0, Alt: st&8 != 0}
				}
			case 6: // MotionNotify
				ex := float64(int16(binary.LittleEndian.Uint16(ev[24:26])))
				ey := float64(int16(binary.LittleEndian.Uint16(ev[26:28])))
				evCh <- UIEvent{Kind: EvMouseMove, X: ex, Y: ey}
			case 22: // ConfigureNotify
				nw := int(binary.LittleEndian.Uint16(ev[20:22]))
				nh := int(binary.LittleEndian.Uint16(ev[22:24]))
				if nw > 0 && nh > 0 {
					evCh <- UIEvent{Kind: EvResize, W: nw, H: nh, Scale: 1.0}
				}
			case 33: // ClientMessage
				atom := binary.LittleEndian.Uint32(ev[12:16])
				if atom == wmDelete {
					return
				}
			}
		}
	}()

	ui.Draw(canvas)
	_ = x11.putCanvas(win, gc, canvas)

	tick := time.NewTicker(16 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-quitCh:
			return nil
		case ev := <-evCh:
			if ev.Kind == EvResize && ev.W > 0 && ev.H > 0 {
				canvas.resize(ev.W, ev.H, 1.0)
			}
			ui.HandleEvent(ev)
		case <-tick.C:
		drain:
			for {
				select {
				case ev := <-evCh:
					if ev.Kind == EvResize && ev.W > 0 && ev.H > 0 {
						canvas.resize(ev.W, ev.H, 1.0)
					}
					ui.HandleEvent(ev)
				default:
					break drain
				}
			}
			ui.Draw(canvas)
			if err := x11.putCanvas(win, gc, canvas); err != nil {
				return nil
			}
		}
	}
}
