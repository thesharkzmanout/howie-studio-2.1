// Recovered from Howie Studio (howiestudio/versions.go)
// Platforms: darwin, linux, windows
package main

import (
	"encoding/json"
	"time"
)

// main.history (size: 48 bytes, platforms: darwin, linux, windows)
type history struct {
	vs []*version // +0x0
	from string // +0x18
	extra int64 // +0x28
}

// main.version (size: 168 bytes, platforms: darwin, linux, windows)
type version struct {
	N int // +0x0
	At time.Time // +0x8
	Note string `json:",omitempty"` // +0x20
	What string `json:",omitempty"` // +0x30
	Auto time.Time `json:",omitzero"` // +0x40
	P json.RawMessage // +0x58
	use []int // +0x70
	size int64 // +0x88
	put bool // +0x90
	putNote string // +0x98
}

// ============================================================================
// Recovered Function Map (14 symbols in versions.go)
// ============================================================================
// L0041-L0050 (  448 B)  main.(*version).sounds
// L0054-L0098 ( 2336 B)  main.readHistory
//     L0060-L0060 (   64 B)  main.readHistory.deferwrap1
//     L0072-L0072 (   64 B)  main.readHistory.func1
// L0102-L0112 (  352 B)  main.plain
// L0116-L0148 ( 1664 B)  main.(*history).next
// L0150-L0163 ( 1728 B)  main.sameSong
// L0168-L0242 ( 3840 B)  main.(*history).write
//     L0178-L0178 (   64 B)  main.(*history).write.deferwrap1
// L0246-L0325 ( 9472 B)  main.whatChanged
// L0329-L0380 ( 2176 B)  main.(*history).open
//     L0356-L0356 (   64 B)  main.(*history).open.deferwrap1
// L0382-L0386 (  224 B)  main.sizeS
// L0388-L0398 (  576 B)  main.dayS
