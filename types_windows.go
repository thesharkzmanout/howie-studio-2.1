// Recovered from Howie Studio (howiestudio/types_windows.go)
// Platforms: windows
package main

import "howiestudio/vst"

// main.GUID (size: 16 bytes, platforms: windows)
type GUID struct {
	a uint32 // +0x0
	b uint16 // +0x4
	c uint16 // +0x6
	d [8]uint8 // +0x8
}

// main.bi (size: 64 bytes, platforms: windows)
type bi struct {
	owner uintptr // +0x0
	root uintptr // +0x8
	name *uint16 // +0x10
	title *uint16 // +0x18
	flags uint32 // +0x20
	fn uintptr // +0x28
	lp uintptr // +0x30
	img int32 // +0x38
}

// main.bmi (size: 44 bytes, platforms: windows)
type bmi struct {
	size uint32 // +0x0
	w int32 // +0x4
	h int32 // +0x8
	planes uint16 // +0xc
	bits uint16 // +0xe
	comp uint32 // +0x10
	image uint32 // +0x14
	xp int32 // +0x18
	yp int32 // +0x1c
	used uint32 // +0x20
	imp uint32 // +0x24
	_ uint32 // +0x28
}

// main.msg (size: 48 bytes, platforms: windows)
type msg struct {
	h uintptr // +0x0
	m uint32 // +0x8
	wp uintptr // +0x10
	lp uintptr // +0x18
	t uint32 // +0x20
	x int32 // +0x24
	y int32 // +0x28
	_ uint32 // +0x2c
}

// main.ofn (size: 152 bytes, platforms: windows)
type ofn struct {
	size uint32 // +0x0
	owner uintptr // +0x8
	inst uintptr // +0x10
	filter *uint16 // +0x18
	custom *uint16 // +0x20
	maxCust uint32 // +0x28
	filterIx uint32 // +0x2c
	file *uint16 // +0x30
	maxFile uint32 // +0x38
	fileTitle *uint16 // +0x40
	maxTitle uint32 // +0x48
	initDir *uint16 // +0x50
	title *uint16 // +0x58
	flags uint32 // +0x60
	fileOff uint16 // +0x64
	fileExt uint16 // +0x66
	defExt *uint16 // +0x68
	custData uintptr // +0x70
	hook uintptr // +0x78
	tmpl *uint16 // +0x80
	res1 uintptr // +0x88
	res2 uint32 // +0x90
	flagsEx uint32 // +0x94
}

// main.plugHost (size: 56 bytes, platforms: windows)
type plugHost struct {
	load func(string) (uintptr, error) // +0x0
	open func(*vst.Plugin, string) error // +0x8
	shut func(*vst.Plugin) // +0x10
	die func() // +0x18
	pump func(int) bool // +0x20
	loud func() // +0x28
	wake func() // +0x30
}

// main.wavefmt (size: 40 bytes, platforms: windows)
type wavefmt struct {
	b [40]uint8 // +0x0
}

// main.wmsg (size: 48 bytes, platforms: windows)
type wmsg struct {
	hwnd uintptr // +0x0
	msg uint32 // +0x8
	wp uintptr // +0x10
	lp uintptr // +0x18
	time uint32 // +0x20
	pt wpoint // +0x24
	_ uint32 // +0x2c
}

// main.wndclass (size: 80 bytes, platforms: windows)
type wndclass struct {
	size uint32 // +0x0
	style uint32 // +0x4
	proc uintptr // +0x8
	clsExtra int32 // +0x10
	wndExtra int32 // +0x14
	inst uintptr // +0x18
	icon uintptr // +0x20
	cursor uintptr // +0x28
	bg uintptr // +0x30
	menu *uint16 // +0x38
	name *uint16 // +0x40
	iconSm uintptr // +0x48
}

// main.wpoint (size: 8 bytes, platforms: windows)
type wpoint struct {
	x int32 // +0x0
	y int32 // +0x4
}

// main.wrect (size: 16 bytes, platforms: windows)
type wrect struct {
	l int32 // +0x0
	t int32 // +0x4
	r int32 // +0x8
	b int32 // +0xc
}

