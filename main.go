package main

import (
	"fmt"
	"os"
	"roost/tui/spinner"
	"roost/tui/splash"
)

func main() {
	splash.Splash()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: dot <serve|stop|build> [flags]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":

	case "stop":
		fmt.Println("Stopping any Roost instance")

	case "build":
		spinning:= spinner.Start("Building Roost binaries")
		spinning.Done("Built Roost binaries")

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(1)
	}
}
