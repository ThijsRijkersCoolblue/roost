package version

import (
	"fmt"
	"io"
	"os"
)

const (
	dim   = "\x1b[2m"
	teal  = "\x1b[38;5;37m"
	reset = "\x1b[0m"
)

func Print(w io.Writer, version string) {
	if f, ok := w.(*os.File); ok {
		if fi, err := f.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprintf(w, "%sRoost%s %s%s%s\n", dim, reset, teal, version, reset)
			return
		}
	}
	fmt.Fprintf(w, "Roost %s\n", version)
}
