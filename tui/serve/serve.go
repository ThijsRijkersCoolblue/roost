package serve

import (
	"fmt"
	"io"
	"os"
	"roost/tui/version"
)

const (
	bold  = "\x1b[1m"
	reset = "\x1b[0m"
)

func Welcome(w io.Writer, v string) {
	if isTerminal(w) {
		fmt.Fprintf(w, "%sWelcome to Roost%s\n", bold, reset)
	} else {
		fmt.Fprintln(w, "Welcome to Roost")
	}
	version.Print(w, v)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
