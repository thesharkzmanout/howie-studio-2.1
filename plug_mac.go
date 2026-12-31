//go:build darwin

// Recovered from Howie Studio (howiestudio/plug_mac.go)
// Platforms: darwin
package main

import "os"

// main.pipeBell (size: 8 bytes, platforms: darwin)
type pipeBell struct {
	f *os.File // +0x0
}

// ============================================================================
// Recovered Function Map (18 symbols in plug_mac.go)
// ============================================================================
//     L0025-L0030 (  224 B)  main.init.func150
// L0036-L0036 (   64 B)  main.pipeBell.Ring  func()
// L0037-L0041 (  160 B)  main.pipeBell.Wait  func(int) bool
// L0045-L0059 ( 1088 B)  main.plugExec
// L0063-L0079 (  704 B)  main.plistName
// L0083-L0095 (  416 B)  main.plugKinds
//     L0085-L0085 (  128 B)  main.plugKinds.deferwrap1
//     L0092-L0092 (  128 B)  main.plugKinds.deferwrap2
// L0100-L0115 (  352 B)  main.plugCmdFor
// L0118-L0230 (  160 B)  main.init.14
//     L0120-L0175 ( 2240 B)  main.init.14.func1
// L0161-L0166 (  128 B)  main.init.14.func1.2
// L0167-L0173 (  288 B)  main.init.14.func1.3
//     L0174-L0174 (  288 B)  main.init.14.func1.gowrap1
//     L0177-L0224 ( 1152 B)  main.init.14.func2
// L0190-L0200 (  640 B)  main.init.14.func2.1
//     L0211-L0211 (   64 B)  main.init.14.func2.gowrap1
//     L0226-L0228 (  256 B)  main.init.14.func3
