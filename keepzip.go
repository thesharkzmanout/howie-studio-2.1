// Recovered from Howie Studio (howiestudio/keepzip.go)
// Platforms: darwin, linux, windows
package main

import "os"

// main.zipKeep (size: 48 bytes, platforms: darwin, linux, windows)
type zipKeep struct {
	f *os.File // +0x0
	at int64 // +0x8
	es map[string]*zipEnt // +0x10
	l []*zipEnt // +0x18
}

// ============================================================================
// Recovered Function Map (4 symbols in keepzip.go)
// ============================================================================
// L0041-L0076 ( 1504 B)  main.readDir
// L0080-L0153 ( 3648 B)  main.keepOf
//     L0088-L0088 (   64 B)  main.keepOf.deferwrap1
// L0157-L0190 ( 1120 B)  main.(*zipKeep).finish  func() error
