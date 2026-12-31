// Cross-platform event and native file-dialog interface for Howie Studio.
// Platforms: darwin, linux, windows
package main

type UIEventKind int

const (
	EvMouseMove UIEventKind = iota
	EvMouseDown
	EvMouseUp
	EvScroll
	EvKeyDown
	EvKeyUp
	EvResize
)

type UIEvent struct {
	Kind   UIEventKind
	X, Y   float64 // logical coordinates
	DX, DY float64 // scroll delta
	Button int     // 1=left, 2=right, 3=middle
	Key    string  // normalized key name: "space", "enter", "escape", "a".."z", "0".."9", "up", "down", "left", "right", "backspace", "delete"
	Shift  bool
	Ctrl   bool // Ctrl on Linux/Win, Cmd on macOS
	Alt    bool
	W, H   int     // pixel dimensions for EvResize
	Scale  float64 // HiDPI backing scale factor
}

// HostDialogs abstracts native OS Open/Save file pickers.
type HostDialogs interface {
	OpenFile(title, filterExt string) (string, bool)
	SaveFile(title, defaultName, filterExt string) (string, bool)
}
