// Recovered from Howie Studio (howiestudio/rack.go)
// Platforms: darwin, linux, windows
package main

// ============================================================================
// Recovered Function Map (72 symbols in rack.go)
// ============================================================================
// L0009-L0051 ( 4384 B)  main.(*App).tabs
// L0052-L0102 ( 2976 B)  main.(*App).dock
// L0104-L0125 (  320 B)  main.catCol
// L0129-L0338 (13792 B)  main.(*App).rack
//     L0169-L0169 (  128 B)  main.(*App).rack.func1
//     L0169-L0169 (  672 B)  main.(*App).rack.func2
//     L0169-L0169 (   64 B)  main.(*App).rack.func3
//     L0169-L0175 (  640 B)  main.(*App).rack.func4
//     L0175-L0357 (  544 B)  main.(*App).rack.func5
//     L0175-L0357 (  128 B)  main.(*App).rack.func6
//     L0180-L0180 (   32 B)  main.(*App).rack.func7
//     L0188-L0188 (  128 B)  main.(*App).rack.func8
// L0188-L0188 (   32 B)  main.(*App).rack.func8.1
//     L0192-L0192 (   96 B)  main.(*App).rack.func9
// L0192-L0192 (   32 B)  main.(*App).rack.func9.1
//     L0208-L0210 (  224 B)  main.(*App).rack.func10
// L0209-L0209 (  128 B)  main.(*App).rack.func10.1
//     L0314-L0334 (  736 B)  main.(*App).rack.func11
// L0339-L0358 (  192 B)  main.(*App).setChain
// L0340-L0356 (  832 B)  main.(*App).setChain.1
//     L0340-L0356 (  832 B)  main.(*App).setChain.func1
// L0360-L0379 ( 1152 B)  main.hiddenParam
// L0381-L0408 ( 1152 B)  main.(*App).modW
// L0410-L0567 (12288 B)  main.(*App).module
//     L0434-L0434 (   32 B)  main.(*App).module.func1
//     L0456-L0456 (   32 B)  main.(*App).module.func2
//     L0469-L0469 (   32 B)  main.(*App).module.func3
//     L0506-L0508 (  256 B)  main.(*App).module.func4
// L0507-L0507 (   32 B)  main.(*App).module.func4.1
//     L0534-L0535 (  224 B)  main.(*App).module.func5
// L0535-L0537 (  480 B)  main.(*App).module.func5.1
// L0536-L0536 (   64 B)  main.(*App).module.func5.1.1
//     L0536-L0536 (   64 B)  main.(*App).module.func5.func1.func1
//     L0567-L0585 ( 1248 B)  main.(*App).rmFx.func1
// L0587-L0596 ( 1248 B)  main.(*App).scMenu
//     L0588-L0588 (   64 B)  main.(*App).scMenu.func1
// L0588-L0588 (   32 B)  main.(*App).scMenu.func1.1
//     L0592-L0592 (   96 B)  main.(*App).scMenu.func2
// L0592-L0592 (   32 B)  main.(*App).scMenu.func2.1
// L0597-L0648 ( 3968 B)  main.(*App).fxMenu
//     L0599-L0605 (   96 B)  main.(*App).fxMenu.func1
// L0600-L0604 (  960 B)  main.(*App).fxMenu.func1.1
//     L0605-L0611 (   96 B)  main.(*App).fxMenu.func2
// L0606-L0610 (  608 B)  main.(*App).fxMenu.func2.1
//     L0611-L0611 (   64 B)  main.(*App).fxMenu.func3
//     L0611-L0611 (   64 B)  main.(*App).fxMenu.func4
//     L0611-L0611 (   64 B)  main.(*App).fxMenu.func5
// L0611-L0611 (   32 B)  main.(*App).fxMenu.func5.1
//     L0613-L1088 (  288 B)  main.(*App).fxMenu.func6
//     L0619-L0619 (   64 B)  main.(*App).fxMenu.func7
// L0619-L0619 (   64 B)  main.(*App).fxMenu.func7.1
//     L0623-L0623 (   64 B)  main.(*App).fxMenu.func8
//     L0626-L0642 (  256 B)  main.(*App).fxMenu.func9
// L0629-L0641 ( 1152 B)  main.(*App).fxMenu.func9.1
//     L0644-L0644 (   64 B)  main.(*App).fxMenu.func10
//     L0644-L0644 (  704 B)  main.(*App).fxMenu.func11
// L0651-L0679 ( 1312 B)  main.(*App).spectrum
// L0684-L0740 ( 4928 B)  main.(*App).eqSlim
//     L0712-L0712 (   96 B)  main.(*App).eqSlim.func1
// L0742-L0976 (16576 B)  main.(*App).curveUI
//     L0856-L0856 (  192 B)  main.(*App).curveUI.func5
//     L0876-L0876 (   96 B)  main.(*App).curveUI.func6
//     L0878-L0878 (   64 B)  main.(*App).curveUI.func7
//     L0884-L0889 (  512 B)  main.(*App).curveUI.func8
//     L0941-L0941 (   96 B)  main.(*App).curveUI.func9
// L0979-L1084 ( 6208 B)  main.(*App).tuneUI
//     L1023-L1023 (   64 B)  main.(*App).tuneUI.func2
//     L1027-L1035 (  384 B)  main.(*App).tuneUI.func3.func1
// L1088-L1103 (  416 B)  main.(*App).loadRoom.1
// L1090-L1102 (  384 B)  main.(*App).loadRoom.1.1
// L1096-L1100 (  288 B)  main.(*App).loadRoom.1.1.1
// L1107-L1131 ( 1024 B)  main.trimRoom
