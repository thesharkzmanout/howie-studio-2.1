// Recovered from Howie Studio (howiestudio/store.go)
// Platforms: darwin, linux, windows
package main

// main.CustomFx (size: 120 bytes, platforms: darwin, linux, windows)
type CustomFx struct {
	ID string // +0x0
	Name string // +0x10
	Desc string // +0x20
	Cat string `json:",omitempty"` // +0x30
	Chain []FxState // +0x40
	Knobs []CKnob // +0x58
	Ver int `json:",omitempty"` // +0x70
}

// main.Preset (size: 104 bytes, platforms: darwin, linux, windows)
type Preset struct {
	Name string // +0x0
	Cat string // +0x10
	Desc string // +0x20
	Chain []FxState // +0x30
	Ver int `json:",omitempty"` // +0x48
	user bool // +0x50
	path string // +0x58
}

// main.noSound (size: 16 bytes, platforms: darwin, linux, windows)
type noSound string

// ============================================================================
// Recovered Function Map (60 symbols in store.go)
// ============================================================================
// L0032-L0046 (  384 B)  main.follow
// L0050-L0056 (  448 B)  main.moved
// L0060-L0066 (  224 B)  main.dataDir
// L0070-L0077 (  320 B)  main.songName
// L0079-L0081 (  192 B)  main.isSong
// L0083-L0086 (  416 B)  main.songsIn
// L0088-L0088 (   96 B)  main.projDir
// L0089-L0089 (   96 B)  main.presetDir
// L0090-L0090 (   96 B)  main.plugDir
// L0091-L0091 (   96 B)  main.expDir
// L0092-L0103 (  128 B)  main.safeName
//     L0093-L0097 (   96 B)  main.safeName.func1
// L0105-L0112 (  512 B)  main.uniquePath
// L0117-L0141 ( 1760 B)  main.(*Project).used
// L0143-L0143 (   96 B)  main.saveProject
// L0147-L0280 ( 7168 B)  main.writeProject
// L0285-L0332 ( 2400 B)  main.wavIn
//     L0290-L0290 (   64 B)  main.wavIn.deferwrap1
// L0336-L0355 ( 1248 B)  main.readZip
//     L0341-L0341 (   64 B)  main.readZip.deferwrap1
// L0357-L0387 ( 1568 B)  main.(*Project).fix  func() error
// L0393-L0397 (  160 B)  main.noSound.Error  func() string
// L0401-L0402 (  256 B)  main.lightName
// L0404-L0483 ( 3744 B)  main.loadProject
//     L0409-L0409 (   64 B)  main.loadProject.deferwrap1
//     L0450-L0450 (   64 B)  main.loadProject.deferwrap2
// L0486-L0486 (   96 B)  main.(*Project).snapshot  func() []uint8
// L0487-L0536 ( 4608 B)  main.restore
// L0548-L0556 (  384 B)  main.(*Preset).save  func() error
// L0561-L0585 (  800 B)  main.loadUser
//     L0582-L0583 (  192 B)  main.loadUser.func1
// L0586-L0606 (  864 B)  main.readPreset
// L0608-L0611 (  256 B)  main.(*CustomFx).save  func() error
// L0666-L0666 (   96 B)  main.cfgPath
// L0667-L0674 (  256 B)  main.loadCfg
// L0675-L0679 (  160 B)  main.saveCfg
// L0680-L0689 (  640 B)  main.recent
// L0707-L0767 ( 3072 B)  main.scanImport
// L0769-L0796 ( 1760 B)  main.scanDir
// L0798-L0843 ( 2304 B)  main.scanZip
//     L0803-L0803 (   64 B)  main.scanZip.deferwrap1
// L0857-L0868 (  352 B)  main.jnum
// L0870-L0877 (  288 B)  main.jstr
// L0889-L0918 ( 1376 B)  main.findRevision
// L0920-L0928 (  256 B)  main.normName
// L0945-L1011 ( 2752 B)  main.guessFx
// L1014-L1389 (25632 B)  main.importSet
//     L1036-L1036 (  192 B)  main.importSet.func1
//     L1076-L1094 ( 2272 B)  main.importSet.func2
//     L1097-L1097 (   32 B)  main.importSet.func3
//     L1156-L1171 (  512 B)  main.importSet.func5
//     L1181-L1181 (  256 B)  main.importSet.func6
//     L1222-L1227 (  128 B)  main.importSet.func7
// L1391-L1418 ( 2080 B)  main.setKey
// L1419-L1427 (  864 B)  main.tempoKey
// L1428-L1437 (  384 B)  main.roughMix
// L1439-L1456 (  352 B)  main.commonPrefix[go.shape.*uint8]
// L1458-L1472 (  352 B)  main.natLess
// L1476-L1533 ( 3840 B)  main.autoMix
// L1534-L1543 (  992 B)  main.(*Project).cloneFX
