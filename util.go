// Recovered 1-to-1 from Howie Studio (howiestudio/util.go)
// Platforms: darwin, linux, windows
package main

import (
	"strconv"
	"strings"
)

func itoa(n int) string {
	return strconv.FormatInt(int64(n), 10)
}

// initAll (util.go:12-17) calls:
//   setTheme()
//   initFonts()
//   builtinKnobs()
//   loadStock()
// (Uncomment once theme.go, fonts.go, custom.go, and library.go are lifted.)

func atof(s string) (float64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	return strconv.ParseFloat(s, 64)
}
