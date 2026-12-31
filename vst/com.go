// Recovered from Howie Studio (howiestudio/vst/com.go)
// Platforms: darwin, linux, windows
package vst

// vst.Note (size: 24 bytes, platforms: darwin, linux, windows)
type Note struct {
	At int // +0x0
	Key int // +0x8
	Vel float64 // +0x10
}

// vst.Param (size: 64 bytes, platforms: darwin, linux, windows)
type Param struct {
	ID uint32 // +0x0
	Name string // +0x8
	Units string // +0x18
	Steps int // +0x28
	Def float64 // +0x30
	Flags int // +0x38
}

// ============================================================================
// Recovered Function Map (50 symbols in vst/com.go)
// ============================================================================
// L0022-L0023 (  736 B)  howiestudio/vst.init
// L0060-L0066 (  320 B)  howiestudio/vst.method
// L0070-L0091 (  320 B)  howiestudio/vst.ask
// L0081-L0085 (   64 B)  howiestudio/vst.release
// L0140-L0144 (  416 B)  howiestudio/vst.(*class).make
// L0146-L0146 (   96 B)  howiestudio/vst.drop
// L0153-L0186 (  768 B)  howiestudio/vst.newClass
//     L0156-L0169 (  160 B)  howiestudio/vst.newClass.func1
//     L0171-L0171 (   32 B)  howiestudio/vst.newClass.func2
//     L0172-L0180 (  224 B)  howiestudio/vst.newClass.func3
// L0233-L0369 (   96 B)  howiestudio/vst.types
//     L0234-L0368 ( 1472 B)  howiestudio/vst.types.func1
// L0237-L0245 (  288 B)  howiestudio/vst.types.func1.1
// L0247-L0256 (  480 B)  howiestudio/vst.types.func1.2
// L0258-L0272 (  192 B)  howiestudio/vst.types.func1.3
// L0274-L0274 (  128 B)  howiestudio/vst.types.func1.4
// L0277-L0281 (  192 B)  howiestudio/vst.types.func1.5
// L0283-L0283 (  480 B)  howiestudio/vst.types.func1.6
// L0284-L0284 (  128 B)  howiestudio/vst.types.func1.7
// L0286-L0384 (  288 B)  howiestudio/vst.types.func1.8
// L0287-L0300 (  672 B)  howiestudio/vst.types.func1.9
// L0303-L0303 (   32 B)  howiestudio/vst.types.func1.10
// L0304-L0304 (  128 B)  howiestudio/vst.types.func1.11
// L0305-L0305 (   32 B)  howiestudio/vst.types.func1.12
// L0306-L0306 (  128 B)  howiestudio/vst.types.func1.13
// L0308-L0318 (  352 B)  howiestudio/vst.types.func1.14
// L0321-L0321 (  128 B)  howiestudio/vst.types.func1.15
// L0322-L0328 (  192 B)  howiestudio/vst.types.func1.16
// L0330-L0330 (   32 B)  howiestudio/vst.types.func1.17
// L0332-L0332 (  128 B)  howiestudio/vst.types.func1.18
// L0333-L0333 (  128 B)  howiestudio/vst.types.func1.19
// L0334-L0341 (  224 B)  howiestudio/vst.types.func1.20
// L0343-L0349 (  192 B)  howiestudio/vst.types.func1.21
// L0352-L0352 (  128 B)  howiestudio/vst.types.func1.22
// L0353-L0358 (  160 B)  howiestudio/vst.types.func1.23
// L0360-L0365 (  160 B)  howiestudio/vst.types.func1.24
// L0387-L0451 (  928 B)  howiestudio/vst.attrFns
//     L0388-L0388 (  288 B)  howiestudio/vst.attrFns.func1
//     L0389-L0394 (  640 B)  howiestudio/vst.attrFns.func2
//     L0392-L0392 (   64 B)  howiestudio/vst.attrFns.func2.deferwrap1
//     L0396-L0401 (  704 B)  howiestudio/vst.attrFns.func3
//     L0399-L0399 (   64 B)  howiestudio/vst.attrFns.func3.deferwrap1
//     L0404-L0404 (  128 B)  howiestudio/vst.attrFns.func4
//     L0405-L0412 (  160 B)  howiestudio/vst.attrFns.func5
//     L0414-L0414 (  128 B)  howiestudio/vst.attrFns.func6
//     L0415-L0422 (  160 B)  howiestudio/vst.attrFns.func7
//     L0424-L0436 (  320 B)  howiestudio/vst.attrFns.func8
//     L0438-L0446 (  320 B)  howiestudio/vst.attrFns.func9
//     L0448-L0449 (  352 B)  howiestudio/vst.attrFns.func10
//     L0451-L0458 (  160 B)  howiestudio/vst.attrFns.func11
