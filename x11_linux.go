// Recovered from Howie Studio (howiestudio/x11_linux.go)
// Platforms: linux
package main

import (
	"net"
	"sync"
	"sync/atomic"
)

// main.xconn (size: 200 bytes, platforms: linux)
type xconn struct {
	c net.Conn // +0x0
	mu sync.Mutex // +0x10
	seq uint16 // +0x18
	wait map[uint16]chan []uint8 // +0x20
	wmu sync.Mutex // +0x28
	ev chan []uint8 // +0x30
	base uint32 // +0x38
	mask uint32 // +0x3c
	last uint32 // +0x40
	root uint32 // +0x44
	visual uint32 // +0x48
	depth uint8 // +0x4c
	white uint32 // +0x50
	minK int // +0x58
	maxK int // +0x60
	maxReq int // +0x68
	big bool // +0x70
	atoms map[string]uint32 // +0x78
	proto atomic.Uint32 // +0x80
	ping atomic.Uint32 // +0x84
	syms []uint32 // +0x88
	per int // +0xa0
	rend uint8 // +0xa8
	argb uint32 // +0xac
	out []uint8 // +0xb0
}

// ============================================================================
// Recovered Function Map (25 symbols in x11_linux.go)
// ============================================================================
// L0057-L0092 ( 2336 B)  main.xauth
// L0095-L0160 ( 3840 B)  main.xopen
//     L0153-L0153 (   64 B)  main.xopen.gowrap1
// L0163-L0203 ( 1984 B)  main.(*xconn).read
//     L0164-L0164 (   64 B)  main.(*xconn).read.deferwrap1
//     L0200-L0200 (   64 B)  main.(*xconn).read.gowrap2
// L0209-L0212 (  288 B)  main.(*xconn).put  func([]uint8) uint16
//     L0211-L0211 (   64 B)  main.(*xconn).put.deferwrap1
// L0214-L0225 (  576 B)  main.(*xconn).write  func([]uint8) uint16
// L0227-L0242 (  608 B)  main.(*xconn).ask  func([]uint8) []uint8
// L0257-L0262 (  352 B)  main.(*xconn).ext
// L0264-L0272 (  480 B)  main.(*xconn).atom
// L0274-L0279 (  576 B)  main.(*xconn).prop
// L0280-L0295 (  864 B)  main.(*xconn).getProp
// L0298-L0298 (  384 B)  main.(*xconn).sendEvent
// L0315-L0324 (  416 B)  main.(*xconn).keymap  func()
// L0350-L0412 ( 1632 B)  main.(*xconn).keyOf
// L0416-L0451 ( 2496 B)  main.(*xconn).picture
// L0454-L0474 (  960 B)  main.(*xconn).findRender  func() bool
// L0478-L0502 ( 2272 B)  main.(*xconn).cursor
// L0506-L0516 (  768 B)  main.(*xconn).oldCursor
// L0520-L0560 ( 1376 B)  main.themed
//     L0528-L0553 ( 1280 B)  main.themed.func1
// L0544-L0544 (   32 B)  main.themed.func1.1
// L0564-L0593 ( 1184 B)  main.xcur
