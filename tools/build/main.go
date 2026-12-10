package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"roost/tui/spinner"
	"roost/tui/splash"
)

var targets = []struct{ goos, goarch string }{
	{"darwin", "arm64"},
	{"darwin", "amd64"},
	{"linux", "amd64"},
	{"linux", "arm64"},
}

func main() {
	splash.Splash()

	version := flag.String("version", "dev", "version to embed in the binary")
	all := flag.Bool("all", false, "build for every release target instead of this machine")
	flag.Parse()

	if !*all {
		if err := build("dist/roost", "", "", *version); err != nil {
			os.Exit(1)
		}
		return
	}

	for _, t := range targets {
		out := fmt.Sprintf("dist/roost-%s-%s", t.goos, t.goarch)
		if err := build(out, t.goos, t.goarch, *version); err != nil {
			os.Exit(1)
		}
	}
}

func build(out, goos, goarch, version string) error {
	spinning := spinner.Start("Building " + out)

	cmd := exec.Command("go", "build", "-trimpath",
		"-ldflags", "-s -w -X main.version="+version,
		"-o", out, ".")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if goos != "" {
		cmd.Env = append(cmd.Env, "GOOS="+goos, "GOARCH="+goarch)
	}

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Run(); err != nil {
		spinning.Fail("Failed to build " + out)
		os.Stderr.Write(output.Bytes())
		return err
	}

	spinning.Done("Built " + out)
	return nil
}
