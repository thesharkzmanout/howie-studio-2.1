//go:build darwin || windows

// Recovered from Howie Studio (howiestudio/types_darwin_windows.go)
// Platforms: darwin, windows
package main

import "howiestudio/vst"

// main.plugMsg (size: 104 bytes, platforms: darwin, windows)
type plugMsg struct {
	Ev string // +0x0
	Why string `json:",omitempty"` // +0x10
	State []uint8 `json:",omitempty"` // +0x20
	Params []vst.Param `json:",omitempty"` // +0x38
	Param uint32 `json:",omitempty"` // +0x50
	V float64 `json:",omitempty"` // +0x58
	On bool `json:",omitempty"` // +0x60
}

