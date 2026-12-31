//go:build amd64

// Assembly function declarations for fast_amd64.s
package main

func fillPix(p *uint32, n int, c uint32)
func mixPix(p *uint32, n int, c uint32, a uint32)
func cpuFMA() bool
func cmacF(dstRe, dstIm, aRe, aIm, bRe, bIm *float32, n int)
func dotF(a, b *float32, n int) float32
func setCSR(v uint32) uint32
