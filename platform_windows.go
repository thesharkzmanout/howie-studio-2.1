//go:build windows

// Pure-Go Windows backend (CGO_ENABLED=0) using Win32 user32/gdi32/comdlg32 and winmm waveOut 48 kHz stereo audio.
package main

import (
	"encoding/binary"
	"errors"
	"math"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modGdi32    = syscall.NewLazyDLL("gdi32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")
	modWinmm    = syscall.NewLazyDLL("winmm.dll")
	modComdlg32 = syscall.NewLazyDLL("comdlg32.dll")

	pSetProcessDPIAware = modUser32.NewProc("SetProcessDPIAware")
	pRegisterClassExW   = modUser32.NewProc("RegisterClassExW")
	pCreateWindowExW    = modUser32.NewProc("CreateWindowExW")
	pDefWindowProcW     = modUser32.NewProc("DefWindowProcW")
	pShowWindow         = modUser32.NewProc("ShowWindow")
	pUpdateWindow       = modUser32.NewProc("UpdateWindow")
	pGetMessageW        = modUser32.NewProc("GetMessageW")
	pTranslateMessage   = modUser32.NewProc("TranslateMessage")
	pDispatchMessageW   = modUser32.NewProc("DispatchMessageW")
	pPostQuitMessage    = modUser32.NewProc("PostQuitMessage")
	pBeginPaint         = modUser32.NewProc("BeginPaint")
	pEndPaint           = modUser32.NewProc("EndPaint")
	pInvalidateRect     = modUser32.NewProc("InvalidateRect")
	pGetClientRect      = modUser32.NewProc("GetClientRect")
	pSetTimer           = modUser32.NewProc("SetTimer")
	pKillTimer          = modUser32.NewProc("KillTimer")
	pLoadCursorW        = modUser32.NewProc("LoadCursorW")
	pGetKeyState        = modUser32.NewProc("GetKeyState")
	pSetCapture         = modUser32.NewProc("SetCapture")
	pReleaseCapture     = modUser32.NewProc("ReleaseCapture")
	pStretchDIBits      = modGdi32.NewProc("StretchDIBits")
	pGetModuleHandleW   = modKernel32.NewProc("GetModuleHandleW")

	pWaveOutOpen            = modWinmm.NewProc("waveOutOpen")
	pWaveOutPrepareHeader   = modWinmm.NewProc("waveOutPrepareHeader")
	pWaveOutWrite           = modWinmm.NewProc("waveOutWrite")
	pWaveOutUnprepareHeader = modWinmm.NewProc("waveOutUnprepareHeader")
	pWaveOutReset           = modWinmm.NewProc("waveOutReset")
	pWaveOutClose           = modWinmm.NewProc("waveOutClose")

	pGetOpenFileNameW = modComdlg32.NewProc("GetOpenFileNameW")
	pGetSaveFileNameW = modComdlg32.NewProc("GetSaveFileNameW")
)

const (
	wmDestroy     = 0x0002
	wmSize        = 0x0005
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmTimer       = 0x0113
	wmMouseMove   = 0x0200
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonDown = 0x0204
	wmRButtonUp   = 0x0205
	wmMouseWheel  = 0x020A

	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	cwUseDefault       = 0x80000000
	idcArrow           = 32512
	dibRGBColors       = 0
	srccopy            = 0x00CC0020
	whdrDone           = 0x00000001
)

type winWNDCLASSEX struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winPOINT struct{ x, y int32 }
type winRECT struct{ left, top, right, bottom int32 }

type winMSG struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      winPOINT
}

type winPAINTSTRUCT struct {
	hdc         uintptr
	fErase      int32
	rcPaint     winRECT
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type winBITMAPINFOHEADER struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type winWAVEFORMATEX struct {
	wFormatTag      uint16
	nChannels       uint16
	nSamplesPerSec  uint32
	nAvgBytesPerSec uint32
	nBlockAlign     uint16
	wBitsPerSample  uint16
	cbSize          uint16
}

type winWAVEHDR struct {
	lpData          uintptr
	dwBufferLength  uint32
	dwBytesRecorded uint32
	dwUser          uintptr
	dwFlags         uint32
	dwLoops         uint32
	lpNext          uintptr
	reserved        uintptr
}

type winOPENFILENAME struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type winDialogs struct {
	hwnd uintptr
}

func toUTF16(s string) *uint16 {
	u := utf16.Encode([]rune(s + "\x00"))
	return &u[0]
}

func (d *winDialogs) OpenFile(title, filterExt string) (string, bool) {
	buf := make([]uint16, 4096)
	filter := utf16.Encode([]rune("Supported Files\x00*.*\x00\x00"))
	ofn := winOPENFILENAME{
		lStructSize: uint32(unsafe.Sizeof(winOPENFILENAME{})),
		hwndOwner:   d.hwnd,
		lpstrFilter: &filter[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  toUTF16(title),
		flags:       0x00081000, // OFN_EXPLORER | OFN_FILEMUSTEXIST
	}
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func (d *winDialogs) SaveFile(title, defaultName, filterExt string) (string, bool) {
	buf := make([]uint16, 4096)
	copy(buf, utf16.Encode([]rune(defaultName)))
	filter := utf16.Encode([]rune("Howie / Audio Files\x00*." + filterExt + "\x00All Files\x00*.*\x00\x00"))
	ofn := winOPENFILENAME{
		lStructSize: uint32(unsafe.Sizeof(winOPENFILENAME{})),
		hwndOwner:   d.hwnd,
		lpstrFilter: &filter[0],
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  toUTF16(title),
		lpstrDefExt: toUTF16(filterExt),
		flags:       0x00080002, // OFN_EXPLORER | OFN_OVERWRITEPROMPT
	}
	r, _, _ := pGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func winMods() (shift, ctrl, alt bool) {
	s, _, _ := pGetKeyState.Call(0x10)
	c, _, _ := pGetKeyState.Call(0x11)
	a, _, _ := pGetKeyState.Call(0x12)
	return (s & 0x8000) != 0, (c & 0x8000) != 0, (a & 0x8000) != 0
}

func winKeyName(vk uintptr) string {
	switch vk {
	case 0x20:
		return "space"
	case 0x0D:
		return "enter"
	case 0x1B:
		return "escape"
	case 0x08:
		return "backspace"
	case 0x2E:
		return "delete"
	case 0x70:
		return "f1"
	case 0x25:
		return "left"
	case 0x26:
		return "up"
	case 0x27:
		return "right"
	case 0x28:
		return "down"
	}
	if vk >= 'A' && vk <= 'Z' {
		return strings.ToLower(string(rune(vk)))
	}
	if vk >= '0' && vk <= '9' {
		return string(rune(vk))
	}
	return ""
}

func startWindowsAudio(eng *HowieEngine, stop <-chan struct{}) {
	var hWave uintptr
	wf := winWAVEFORMATEX{
		wFormatTag:      1, // WAVE_FORMAT_PCM
		nChannels:       2,
		nSamplesPerSec:  dawSampleRate,
		nAvgBytesPerSec: dawSampleRate * 4,
		nBlockAlign:     4,
		wBitsPerSample:  16,
	}
	r, _, _ := pWaveOutOpen.Call(
		uintptr(unsafe.Pointer(&hWave)),
		^uintptr(0), // WAVE_MAPPER
		uintptr(unsafe.Pointer(&wf)),
		0, 0, 0,
	)
	if r != 0 || hWave == 0 {
		return
	}
	defer func() {
		pWaveOutReset.Call(hWave)
		pWaveOutClose.Call(hWave)
	}()

	const numBufs = 4
	const framesPerBuf = 512
	pcmBufs := make([][]byte, numBufs)
	hdrs := make([]winWAVEHDR, numBufs)
	fblk := make([]float32, framesPerBuf*2)

	fillBuf := func(idx int) {
		eng.Render(fblk)
		b := pcmBufs[idx]
		for i := 0; i < framesPerBuf; i++ {
			sL := int16(clamp(float64(fblk[i*2])*32767.0, -32768, 32767))
			sR := int16(clamp(float64(fblk[i*2+1])*32767.0, -32768, 32767))
			binary.LittleEndian.PutUint16(b[i*4:i*4+2], uint16(sL))
			binary.LittleEndian.PutUint16(b[i*4+2:i*4+4], uint16(sR))
		}
	}

	for i := 0; i < numBufs; i++ {
		pcmBufs[i] = make([]byte, framesPerBuf*4)
		hdrs[i] = winWAVEHDR{
			lpData:         uintptr(unsafe.Pointer(&pcmBufs[i][0])),
			dwBufferLength: uint32(len(pcmBufs[i])),
		}
		pWaveOutPrepareHeader.Call(hWave, uintptr(unsafe.Pointer(&hdrs[i])), unsafe.Sizeof(hdrs[i]))
		fillBuf(i)
		pWaveOutWrite.Call(hWave, uintptr(unsafe.Pointer(&hdrs[i])), unsafe.Sizeof(hdrs[i]))
	}
	defer func() {
		pWaveOutReset.Call(hWave)
		for i := 0; i < numBufs; i++ {
			pWaveOutUnprepareHeader.Call(hWave, uintptr(unsafe.Pointer(&hdrs[i])), unsafe.Sizeof(hdrs[i]))
		}
	}()

	for {
		select {
		case <-stop:
			return
		default:
		}
		fed := false
		for i := 0; i < numBufs; i++ {
			if hdrs[i].dwFlags&whdrDone != 0 {
				fillBuf(i)
				hdrs[i].dwFlags &^= whdrDone
				pWaveOutWrite.Call(hWave, uintptr(unsafe.Pointer(&hdrs[i])), unsafe.Sizeof(hdrs[i]))
				fed = true
			}
		}
		if !fed {
			time.Sleep(3 * time.Millisecond)
		}
	}
}

var (
	winUI     *HowieStudioUI
	winCanvas *Canvas
	winMu     sync.Mutex
)

func winWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmSize:
		w := int(lParam & 0xffff)
		h := int((lParam >> 16) & 0xffff)
		if w > 0 && h > 0 && winUI != nil {
			winMu.Lock()
			winCanvas.resize(w, h, 1.0)
			winUI.HandleEvent(UIEvent{Kind: EvResize, W: w, H: h, Scale: 1.0})
			winMu.Unlock()
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmTimer:
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmPaint:
		var ps winPAINTSTRUCT
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 && winUI != nil && winCanvas != nil {
			winMu.Lock()
			winUI.Draw(winCanvas)
			bmi := winBITMAPINFOHEADER{
				biSize:        uint32(unsafe.Sizeof(winBITMAPINFOHEADER{})),
				biWidth:       int32(winCanvas.W),
				biHeight:      -int32(winCanvas.H), // top-down DIB
				biPlanes:      1,
				biBitCount:    32,
				biCompression: 0,
			}
			if len(winCanvas.Pix) > 0 {
				pStretchDIBits.Call(
					hdc,
					0, 0, uintptr(winCanvas.W), uintptr(winCanvas.H),
					0, 0, uintptr(winCanvas.W), uintptr(winCanvas.H),
					uintptr(unsafe.Pointer(&winCanvas.Pix[0])),
					uintptr(unsafe.Pointer(&bmi)),
					dibRGBColors,
					srccopy,
				)
			}
			winMu.Unlock()
		}
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmMouseMove:
		x := float64(int16(lParam & 0xffff))
		y := float64(int16((lParam >> 16) & 0xffff))
		winMu.Lock()
		winUI.HandleEvent(UIEvent{Kind: EvMouseMove, X: x, Y: y})
		winMu.Unlock()
		return 0
	case wmLButtonDown, wmRButtonDown:
		x := float64(int16(lParam & 0xffff))
		y := float64(int16((lParam >> 16) & 0xffff))
		btn := 1
		if msg == wmRButtonDown {
			btn = 2
		}
		pSetCapture.Call(hwnd)
		sh, ct, al := winMods()
		winMu.Lock()
		winUI.HandleEvent(UIEvent{Kind: EvMouseDown, X: x, Y: y, Button: btn, Shift: sh, Ctrl: ct, Alt: al})
		winMu.Unlock()
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmLButtonUp, wmRButtonUp:
		x := float64(int16(lParam & 0xffff))
		y := float64(int16((lParam >> 16) & 0xffff))
		btn := 1
		if msg == wmRButtonUp {
			btn = 2
		}
		pReleaseCapture.Call()
		sh, ct, al := winMods()
		winMu.Lock()
		winUI.HandleEvent(UIEvent{Kind: EvMouseUp, X: x, Y: y, Button: btn, Shift: sh, Ctrl: ct, Alt: al})
		winMu.Unlock()
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmMouseWheel:
		delta := float64(int16((wParam >> 16) & 0xffff)) / 120.0
		winMu.Lock()
		winUI.HandleEvent(UIEvent{Kind: EvScroll, DY: delta})
		winMu.Unlock()
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmKeyDown:
		if (lParam & (1 << 30)) != 0 {
			return 0 // ignore key auto-repeat
		}
		if k := winKeyName(wParam); k != "" {
			sh, ct, al := winMods()
			winMu.Lock()
			winUI.HandleEvent(UIEvent{Kind: EvKeyDown, Key: k, Shift: sh, Ctrl: ct, Alt: al})
			winMu.Unlock()
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmKeyUp:
		if k := winKeyName(wParam); k != "" {
			sh, ct, al := winMods()
			winMu.Lock()
			winUI.HandleEvent(UIEvent{Kind: EvKeyUp, Key: k, Shift: sh, Ctrl: ct, Alt: al})
			winMu.Unlock()
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmClose, wmDestroy:
		pKillTimer.Call(hwnd, 1)
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func runPlatformApp(eng *HowieEngine, openPath string) error {
	pSetProcessDPIAware.Call()
	hInst, _, _ := pGetModuleHandleW.Call(0)
	clsName := toUTF16("HowieStudioWindowClass")
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)

	wc := winWNDCLASSEX{
		cbSize:        uint32(unsafe.Sizeof(winWNDCLASSEX{})),
		style:         0x0003, // CS_HREDRAW | CS_VREDRAW
		lpfnWndProc:   syscall.NewCallback(winWndProc),
		hInstance:     hInst,
		hCursor:       cursor,
		lpszClassName: clsName,
	}
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return errors.New("RegisterClassExW failed")
	}

	dlg := &winDialogs{}
	winCanvas = newCanvas(1280, 800, 1.0)
	winUI = newHowieStudioUI(eng, dlg)
	if openPath != "" {
		winUI.savePath = openPath
	}

	hwnd, _, _ := pCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		uintptr(unsafe.Pointer(toUTF16(appName+" "+appVersion))),
		wsOverlappedWindow|wsVisible,
		cwUseDefault, cwUseDefault,
		1296, 839,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return errors.New("CreateWindowExW failed")
	}
	dlg.hwnd = hwnd

	var rc winRECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	if rc.right > 0 && rc.bottom > 0 {
		winCanvas.resize(int(rc.right), int(rc.bottom), 1.0)
		winUI.HandleEvent(UIEvent{Kind: EvResize, W: int(rc.right), H: int(rc.bottom), Scale: 1.0})
	}

	stopAudio := make(chan struct{})
	go startWindowsAudio(eng, stopAudio)
	defer close(stopAudio)

	pShowWindow.Call(hwnd, 5)
	pUpdateWindow.Call(hwnd)
	pSetTimer.Call(hwnd, 1, 16, 0) // ~60 FPS repaint for playhead & live VU meters

	var msg winMSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	_ = math.NaN
	return nil
}
