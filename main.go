package main

import (
	"fmt"
	"os"
	"roost/binary"
	"roost/config"
	"roost/etc"
	"roost/tui/spinner"
	"roost/tui/splash"
)

func main() {
	splash.Splash()

	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: roost <serve|stop|build> [flags]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":
		cfg, err := config.LoadOrCreateConfig(config.Path, etc.Default)
		if err != nil {
			os.Exit(1)
		}

		for _, space := range cfg.Spaces {
			binary.StartStorage(space)
		}

	case "stop":
		spinning := spinner.Start("Stopping Roost instances")
		spinning.Done("Stopped Roost instances")

	case "build":
		spinning := spinner.Start("Building Roost binaries")

		if err := binary.BuildBinaries(); err != nil {
			spinning.Fail("Build failed: " + err.Error())
			os.Exit(1)
		}

		spinning.Done("Built Roost binaries → dist/")

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(1)
	}
}
