package main

import (
	"fmt"
	"os"
	"roost/tui/serve"
	"roost/tui/spinner"
	"roost/tui/splash"
	"roost/tui/version"
)

var roost_version = "0.0.1"

func main() {
	splash.Splash()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: roost <serve|stop|build> [flags]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":
		serve.Welcome(os.Stdout, roost_version)

	case "stop":
		spinning := spinner.Start("Stopping Roost instances")
		spinning.Done("Stopped Roost instances")

	case "version":
    version.Print(os.Stdout, roost_version)

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(1)
	}
}
