// Recovered from Howie Studio (howiestudio/snd_linux.go)
// Platforms: linux
package main

import "strings"

// main.lsTail (size: 8 bytes, platforms: linux)
type lsTail struct {
	w *strings.Builder // +0x0
}

// ============================================================================
// Recovered Function Map (18 symbols in snd_linux.go)
// ============================================================================
//     L0045-L0050 (  544 B)  main.init.func164
//     L0052-L0057 (  544 B)  main.init.func165
//     L0059-L0060 (  416 B)  main.init.func166
//     L0062-L0067 (  512 B)  main.init.func167
//     L0069-L0074 (  544 B)  main.init.func168
//     L0076-L0077 (  416 B)  main.init.func169
// L0082-L0108 (  352 B)  main.lsScan
//     L0083-L0102 (  992 B)  main.lsScan.func1
// L0117-L0121 (  224 B)  main.lsSay
// L0126-L0200 ( 2592 B)  main.lsPlay
//     L0159-L0159 (   64 B)  main.lsPlay.func1
// L0206-L0210 (  352 B)  main.(*lsTail).Write  func([]uint8) (int, error)
// L0215-L0272 ( 2016 B)  main.lsRecord
//     L0240-L0245 (  128 B)  main.lsRecord.func1
// L0280-L0323 (  640 B)  main.lsMidi
//     L0300-L0316 (  480 B)  main.lsMidi.func1
// L0301-L0306 (  224 B)  main.lsMidi.func1.1
// L0335-L0365 (  256 B)  main.(*midiBytes).put
