//go:build darwin

// Recovered from Howie Studio (howiestudio/main_mac.go)
// Platforms: darwin
package main

// ============================================================================
// Recovered Function Map (49 symbols in main_mac.go)
// ============================================================================
// L0086-L0091 (  352 B)  main.(*bufferedOut).say
// L0092-L0093 (  192 B)  main.tellFront
// L0096-L0133 (  768 B)  main.macRead
// L0138-L0155 (  448 B)  main.ask
// L0159-L0169 (  448 B)  main.frontGone
// L0175-L0316 ( 5632 B)  main.got
//     L0204-L0207 (   96 B)  main.got.func1
//     L0213-L0216 (   96 B)  main.got.func2
//     L0253-L0253 (   64 B)  main.got.func3
//     L0263-L0263 (   64 B)  main.got.func4
//     L0269-L0269 (   32 B)  main.got.func5
// L0319-L0322 (  192 B)  main.init.11
//     L0321-L0321 (  128 B)  main.init.11.func1
// L0324-L0330 (  640 B)  main.macAudio
// L0353-L0363 (  320 B)  main.micFor
// L0366-L0433 ( 1440 B)  main.macSound
//     L0370-L0382 (  224 B)  main.macSound.func1
// L0445-L0506 ( 2592 B)  main.draw
// L0518-L0522 (  128 B)  main.docsDir
// L0524-L0524 (   96 B)  main.dlDir
// L0528-L0536 (  320 B)  main.localDir
// L0538-L0538 (  128 B)  main.openURL
// L0540-L0549 ( 1120 B)  main.browserPaths
// L0551-L0551 (   32 B)  main.rtThread
// L0552-L0552 (   32 B)  main.lowThread.1
// L0557-L0572 ( 1376 B)  main.platDecode
//     L0562-L0562 (   64 B)  main.platDecode.deferwrap1
// L0574-L0592 ( 1568 B)  main.macEncode
//     L0579-L0579 (   64 B)  main.macEncode.deferwrap1
// L0595-L0626 ( 1280 B)  main.crash
//     L0605-L0610 (  256 B)  main.crash.func1
// L0606-L0606 (   32 B)  main.crash.func1.1
// L0628-L0670 (  416 B)  main.macSetup
//     L0629-L0629 (  128 B)  main.macSetup.func1
//     L0630-L0630 (   96 B)  main.macSetup.func2
//     L0631-L0636 (  128 B)  main.macSetup.func3
//     L0637-L0642 (  704 B)  main.macSetup.func4
//     L0644-L0650 (  576 B)  main.macSetup.func5
//     L0652-L0652 (  128 B)  main.macSetup.func6
//     L0653-L0659 (  256 B)  main.macSetup.func7
//     L0660-L0660 (   96 B)  main.macSetup.func8
//     L0661-L0661 (   64 B)  main.macSetup.func9
//     L0663-L0666 (  384 B)  main.macSetup.func10
//     L0665-L0665 (   64 B)  main.macSetup.func10.deferwrap1
// L0672-L0795 ( 3616 B)  main.main
//     L0717-L0721 (  128 B)  main.main.func1
// L0720-L0720 (   32 B)  main.main.func1.1
//     L0722-L0722 (   64 B)  main.main.gowrap1
//     L0742-L0742 (   32 B)  main.main.func2
