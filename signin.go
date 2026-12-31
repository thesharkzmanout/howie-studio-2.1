// Recovered from Howie Studio (howiestudio/signin.go)
// Platforms: darwin, linux, windows
package main

import (
	"context"
	"sync"
	"sync/atomic"
)

// main.blSession (size: 192 bytes, platforms: darwin, linux, windows)
type blSession struct {
	mu sync.Mutex // +0x0
	st int // +0x8
	err string // +0x10
	songs []*blSong // +0x20
	d steer // +0x38
	sess string // +0x48
	page string // +0x58
	reqs map[string]string // +0x68
	bodies chan blBody // +0x70
	ctx context.Context // +0x78
	stop context.CancelFunc // +0x88
	kick chan struct {} // +0x90
	ph phoneSteer // +0x98
	im atomic.Bool // +0xa8
	desk bool // +0xac
	fresh func([]*Preset) // +0xb0
	made int // +0xb8
}

// ============================================================================
// Recovered Function Map (70 symbols in signin.go)
// ============================================================================
// L0075-L0075 (   96 B)  main.signDir
// L0076-L0078 (   96 B)  main.signedBefore
// L0087-L0087 (   96 B)  main.seenPath
// L0088-L0096 (  544 B)  main.readSeen
// L0099-L0103 (  384 B)  main.newSession
//     L0102-L0102 (   64 B)  main.newSession.gowrap1
//     L0123-L0129 (  288 B)  main.init.func164
//     L0123-L0129 (  288 B)  main.init.func165
//     L0123-L0129 (  288 B)  main.init.func170
//     L0131-L0131 (   32 B)  main.init.func160
//     L0132-L0132 (   32 B)  main.init.func161
//     L0133-L0133 (   32 B)  main.init.func162
//     L0134-L0134 (   32 B)  main.init.func163
// L0149-L0149 (  128 B)  main.(*blSession).set  func(func())
// L0150-L0162 (  160 B)  main.(*blSession).fail  func(error)
//     L0154-L0167 (  288 B)  main.(*blSession).fail.func1
// L0169-L0174 (  192 B)  main.(*blSession).nap
// L0179-L0190 (  256 B)  main.(*blSession).close  func()
//     L0185-L0188 (  128 B)  main.(*blSession).close.func1
// L0193-L0203 (  224 B)  main.(*blSession).signOut  func()
// L0204-L0215 (  128 B)  main.forgetSignIn
//     L0207-L0214 (   96 B)  main.forgetSignIn.func1
// L0220-L0235 (  320 B)  main.whereIs
// L0240-L0292 ( 1696 B)  main.(*blSession).event  func(cdpEv)
//     L0272-L0288 (  576 B)  main.(*blSession).event.func1
//     L0290-L0290 (   96 B)  main.(*blSession).event.gowrap1
// L0293-L0295 (  256 B)  main.okHost
// L0298-L0308 (  224 B)  main.(*blSession).url  func() string
// L0310-L0319 (  480 B)  main.(*blSession).watch
// L0321-L0326 (  320 B)  main.(*blSession).leave  func()
// L0327-L0331 (  320 B)  main.(*blSession).goTo
// L0336-L0351 (  704 B)  main.(*blSession).wait
// L0359-L0374 (  384 B)  main.(*blSession).ask  func(string) string
//     L0361-L0369 (  640 B)  main.(*blSession).ask.func1
// L0382-L0387 (   96 B)  main.(*blSession).pageSays  func() string
// L0391-L0408 (  608 B)  main.(*blSession).next
// L0423-L0664 ( 1920 B)  main.(*blSession).run  func()
//     L0429-L0429 (   96 B)  main.(*blSession).run.func1
//     L0430-L0436 (  192 B)  main.(*blSession).run.func2
//     L0449-L0449 (   32 B)  main.(*blSession).run.func3
//     L0460-L0468 (  160 B)  main.(*blSession).run.func4
//     L0495-L0502 (  224 B)  main.(*blSession).run.func5
// L0512-L0581 ( 1728 B)  main.(*blSession).signIn  func() error
//     L0520-L0520 (   32 B)  main.(*blSession).signIn.func1
//     L0545-L0545 (   32 B)  main.(*blSession).signIn.func2
//     L0553-L0553 (   32 B)  main.(*blSession).signIn.func3
//     L0557-L0561 (   96 B)  main.(*blSession).signIn.func4
//     L0562-L0562 (  160 B)  main.(*blSession).signIn.func5
//     L0578-L0578 (   32 B)  main.(*blSession).signIn.func6
// L0586-L0592 (  256 B)  main.blTime
// L0596-L0639 (  736 B)  main.(*blSession).addSongs
//     L0612-L0638 ( 1952 B)  main.(*blSession).addSongs.func1
// L0643-L0660 (  480 B)  main.(*blSession).list  func() error
// L0664-L0664 (   96 B)  main.(*blSession).say.1
//     L0664-L0664 (   96 B)  main.(*blSession).say.func1
// L0668-L0782 ( 3072 B)  main.(*blSession).grab
//     L0670-L0678 (  224 B)  main.(*blSession).grab.func1
//     L0686-L0694 (  224 B)  main.(*blSession).grab.func2
//     L0695-L0703 (  640 B)  main.(*blSession).grab.func3
//     L0721-L0721 (  128 B)  main.(*blSession).grab.func4
//     L0721-L0739 ( 1664 B)  main.(*blSession).grab.func5
//     L0752-L0752 (   64 B)  main.(*blSession).grab.deferwrap1
//     L0760-L0760 (  128 B)  main.(*blSession).grab.func6
//     L0781-L0781 (  128 B)  main.(*blSession).grab.func7
// L0784-L0788 (  192 B)  main.plural
// L0792-L0860 ( 4736 B)  main.(*blSession).audio
//     L0822-L0851 ( 1632 B)  main.(*blSession).audio.func1
// L0823-L0823 (   96 B)  main.(*blSession).audio.func1.1
//     L0843-L0843 (   64 B)  main.(*blSession).audio.func1.deferwrap1
// L0863-L0875 (  672 B)  main.(*blSession).pageFetch
