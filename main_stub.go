package main

import "fmt"

// Temporary CLI entry point while the remaining windowing/UI modules are lifted.
func main() {
	setTheme()
	sp := getSprite(mascotSprite)
	w, h := 0, 0
	if sp != nil {
		w, h = sp.w, sp.h
	}
	fmt.Printf("%s v%s — theme=%q (accent=#%06x), mascot=%dx%d\n",
		appName, appVersion, cfg.Theme, cCyan&0xffffff, w, h)
}
