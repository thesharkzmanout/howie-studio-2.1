// Recovered from Howie Studio (howiestudio/fxpics.go)
// Platforms: darwin, linux, windows
package main

// main.pic (size: 40 bytes, platforms: darwin, linux, windows)
type pic struct {
	c *Canvas // +0x0
	x float64 // +0x8
	y float64 // +0x10
	q float64 // +0x18
	a uint32 // +0x20
}

// ============================================================================
// Recovered Function Map (136 symbols in fxpics.go)
// ============================================================================
// L0015-L0017 (  192 B)  main.(*pic).b
// L0021-L0034 (  928 B)  main.(*pic).k
// L0037-L0048 (  672 B)  main.(*pic).ring
// L0049-L0052 (  192 B)  main.(*pic).lcd
// L0055-L0068 (  608 B)  main.(*pic).plot
// L0071-L0076 (  544 B)  main.(*pic).under
// L0079-L0086 (  480 B)  main.(*pic).bars
// L0087-L0090 (  256 B)  main.(*pic).fader
// L0091-L0109 ( 1152 B)  main.(*pic).meter
// L0110-L0118 (  448 B)  main.(*pic).blk
//     L0133-L0140 (  288 B)  main.init.func53
// L0135-L0135 (  288 B)  main.init.func53.1
//     L0141-L0145 (  224 B)  main.init.func54
//     L0146-L0152 (  224 B)  main.init.func55
//     L0153-L0158 (  224 B)  main.init.func56
// L0157-L0157 (  256 B)  main.init.func56.1
//     L0159-L0163 (  192 B)  main.init.func57
// L0161-L0161 (   32 B)  main.init.func57.1
//     L0164-L0171 (  224 B)  main.init.func58
// L0166-L0167 (  256 B)  main.init.func58.1
//     L0172-L0178 (  320 B)  main.init.func59
// L0174-L0174 (   96 B)  main.init.func59.1
//     L0179-L0187 (  288 B)  main.init.func60
// L0181-L0182 (  288 B)  main.init.func60.1
//     L0189-L0196 (  256 B)  main.init.func61
// L0194-L0194 (  128 B)  main.init.func61.1
//     L0197-L0201 (  160 B)  main.init.func62
//     L0202-L0210 (  544 B)  main.init.func63
//     L0211-L0221 (  352 B)  main.init.func64
//     L0222-L0225 (  128 B)  main.init.func65
// L0224-L0224 (  160 B)  main.init.func65.1
//     L0226-L0235 (  192 B)  main.init.func66
// L0227-L0231 (  160 B)  main.init.func66.1
//     L0236-L0242 (  224 B)  main.init.func67
// L0241-L0241 (  192 B)  main.init.func67.1
//     L0243-L0250 (  736 B)  main.init.func68
//     L0251-L0256 (  320 B)  main.init.func69
//     L0257-L0264 (  192 B)  main.init.func70
// L0258-L0260 (  128 B)  main.init.func70.1
//     L0265-L0270 (  224 B)  main.init.func71
// L0266-L0266 (   96 B)  main.init.func71.1
//     L0271-L0274 (  352 B)  main.init.func72
//     L0275-L0281 (  512 B)  main.init.func73
//     L0282-L0289 (  384 B)  main.init.func74
//     L0290-L0297 (  288 B)  main.init.func75
//     L0298-L0305 (  576 B)  main.init.func76
//     L0307-L0310 (  160 B)  main.init.func77
// L0308-L0308 (   96 B)  main.init.func77.1
// L0309-L0309 (  128 B)  main.init.func77.2
//     L0311-L0317 (  256 B)  main.init.func78
//     L0318-L0320 (  128 B)  main.init.func79
// L0319-L0319 (  160 B)  main.init.func79.1
//     L0321-L0327 (  256 B)  main.init.func80
//     L0328-L0330 (  128 B)  main.init.func81
// L0329-L0329 (  288 B)  main.init.func81.1
//     L0331-L0335 (  160 B)  main.init.func82
// L0334-L0334 (   96 B)  main.init.func82.1
//     L0336-L0344 (  320 B)  main.init.func83
//     L0345-L0351 (  480 B)  main.init.func84
//     L0352-L0358 (  288 B)  main.init.func85
//     L0360-L0371 (  288 B)  main.init.func86
//     L0372-L0377 (  224 B)  main.init.func87
//     L0378-L0384 (  320 B)  main.init.func88
//     L0386-L0390 (  224 B)  main.init.func89
// L0388-L0388 (  128 B)  main.init.func89.1
//     L0391-L0396 (  288 B)  main.init.func90
//     L0397-L0399 (  128 B)  main.init.func91
// L0398-L0398 (  128 B)  main.init.func91.1
//     L0400-L0405 (  160 B)  main.init.func92
// L0402-L0403 (  352 B)  main.init.func92.1
//     L0406-L0408 (   96 B)  main.init.func93
// L0407-L0407 (  128 B)  main.init.func93.1
//     L0409-L0416 (  512 B)  main.init.func94
//     L0417-L0423 (  832 B)  main.init.func95
//     L0424-L0430 (  192 B)  main.init.func96
// L0429-L0429 (   96 B)  main.init.func96.1
//     L0431-L0437 (  192 B)  main.init.func97
//     L0439-L0443 (  320 B)  main.init.func98
//     L0444-L0451 (  288 B)  main.init.func99
//     L0452-L0456 (  832 B)  main.init.func100
//     L0457-L0461 (  480 B)  main.init.func101
//     L0463-L0471 (  416 B)  main.init.func102
//     L0472-L0481 ( 1152 B)  main.init.func103
//     L0482-L0486 (  224 B)  main.init.func104
// L0484-L0484 (   96 B)  main.init.func104.1
//     L0487-L0493 (  416 B)  main.init.func105
//     L0494-L0498 (  192 B)  main.init.func106
// L0495-L0495 (   32 B)  main.init.func106.1
//     L0499-L0505 (  384 B)  main.init.func107
//     L0507-L0515 (  256 B)  main.init.func108
// L0511-L0511 (  128 B)  main.init.func108.1
// L0512-L0513 (  192 B)  main.init.func108.2
//     L0516-L0521 (  256 B)  main.init.func109
//     L0522-L0526 (  736 B)  main.init.func110
//     L0527-L0531 (  448 B)  main.init.func111
//     L0532-L0535 (  160 B)  main.init.func112
// L0533-L0533 (   96 B)  main.init.func112.1
// L0534-L0534 (   96 B)  main.init.func112.2
//     L0536-L0547 (  448 B)  main.init.func113
//     L0548-L0555 (  288 B)  main.init.func114
// L0551-L0551 (   96 B)  main.init.func114.1
//     L0556-L0560 (  256 B)  main.init.func115
//     L0562-L0566 (  544 B)  main.init.func116
//     L0567-L0570 (  160 B)  main.init.func117
// L0568-L0568 (   96 B)  main.init.func117.1
// L0569-L0569 (   96 B)  main.init.func117.2
//     L0571-L0574 (  128 B)  main.init.func118
//     L0575-L0581 (  480 B)  main.init.func119
// L0579-L0579 (   96 B)  main.init.func119.1
// L0580-L0580 (   96 B)  main.init.func119.2
//     L0583-L0589 (  320 B)  main.init.func120
// L0588-L0588 (   96 B)  main.init.func120.1
//     L0590-L0593 (  160 B)  main.init.func121
// L0591-L0591 (   96 B)  main.init.func121.1
// L0592-L0592 (   96 B)  main.init.func121.2
//     L0594-L0598 (  704 B)  main.init.func122
//     L0599-L0603 (  384 B)  main.init.func123
// L0600-L0600 (   96 B)  main.init.func123.1
//     L0604-L0615 (  672 B)  main.init.func124
//     L0616-L0620 (  256 B)  main.init.func125
// L0618-L0618 (  160 B)  main.init.func125.1
//     L0622-L0628 (  224 B)  main.init.func126
//     L0629-L0633 (  416 B)  main.init.func127
//     L0634-L0638 (  224 B)  main.init.func128
// L0636-L0636 (   32 B)  main.init.func128.1
//     L0639-L0642 (  256 B)  main.init.func129
// L0640-L0640 (   96 B)  main.init.func129.1
//     L0644-L0649 (  448 B)  main.init.func130
//     L0650-L0658 (  608 B)  main.init.func131
//     L0659-L0663 (  192 B)  main.init.func132
//     L0664-L0670 (  384 B)  main.init.func133
//     L0671-L0676 (  448 B)  main.init.func134
//     L0677-L0683 (  256 B)  main.init.func135
//     L0684-L0686 (  352 B)  main.init.func136
//     L0687-L0695 (  352 B)  main.init.func137
// L0699-L0729 ( 1248 B)  main.(*App).fxPic
