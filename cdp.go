// Recovered from Howie Studio (howiestudio/cdp.go)
// Platforms: darwin, linux, windows
package main

import (
	"bufio"
	"os/exec"
	"sync"
)

// main.cdp (size: 96 bytes, platforms: darwin, linux, windows)
type cdp struct {
	conn wire // +0x0
	br *bufio.Reader // +0x10
	wmu sync.Mutex // +0x18
	mu sync.Mutex // +0x20
	n int // +0x28
	wait map[int]chan cdpRes // +0x30
	on func(cdpEv) // +0x38
	dead chan struct {} // +0x40
	once sync.Once // +0x48
	cmd *exec.Cmd // +0x58
}

// ============================================================================
// Recovered Function Map (15 symbols in cdp.go)
// ============================================================================
// L0046-L0074 ( 1728 B)  main.dialCDP
//     L0073-L0073 (   64 B)  main.dialCDP.gowrap1
// L0076-L0076 (   32 B)  main.(*cdp).gone  func() chan struct {}
// L0077-L0082 (   96 B)  main.(*cdp).stop  func()
//     L0078-L0081 (   96 B)  main.(*cdp).stop.func1
// L0083-L0103 ( 1024 B)  main.(*cdp).frame
//     L0101-L0101 (   64 B)  main.(*cdp).frame.deferwrap1
// L0105-L0175 ( 1760 B)  main.(*cdp).read  func()
//     L0106-L0106 (   64 B)  main.(*cdp).read.deferwrap1
// L0181-L0215 ( 1504 B)  main.(*cdp).call  func(string, string, any, any) error
// L0226-L0234 (  544 B)  main.(*cdp).pages  func() ([]cdpPage, error)
// L0236-L0239 (  384 B)  main.(*cdp).attach  func(string) (string, error)
// L0245-L0303 ( 2304 B)  main.openBrowser
//     L0247-L0260 (  128 B)  main.openBrowser.func1
//     L0281-L0281 (   64 B)  main.openBrowser.func2
