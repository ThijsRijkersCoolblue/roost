package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"roost/tui/spinner"
	"strings"
)

const Path = "~/roost.json"

type Config struct {
	Spaces []StorageConfig `json:"spaces"`
}

func LoadConfig(path string) (Config, error) {
	spinning := spinner.Start("Reading " + path)

	config, err := readConfig(path)
	if err != nil {
		spinning.Fail(fmt.Sprintf("Couldn't read %s: %v", path, err))
		return config, err
	}

	spinning.Done(fmt.Sprintf("Loaded %d spaces from %s", len(config.Spaces), path))
	return config, nil
}

func readConfig(path string) (Config, error) {
	var config Config

	expanded, err := ExpandHome(path)
	if err != nil {
		return config, err
	}

	data, err := os.ReadFile(expanded)
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return config, fmt.Errorf("invalid JSON: %w", err)
	}

	base := filepath.Dir(expanded)
	for i, space := range config.Spaces {
		resolved, err := ResolvePath(space.Path, base)
		if err != nil {
			return config, fmt.Errorf("spaces[%d].path: %w", i, err)
		}
		config.Spaces[i].Path = resolved
	}

	return config, nil
}

func LoadOrCreateConfig(path string, defaults []byte) (Config, error) {
	spinning := spinner.Start("Looking for " + path)

	created, err := ensureConfig(path, defaults)
	if err != nil {
		spinning.Fail(fmt.Sprintf("Couldn't create %s: %v", path, err))
		return Config{}, err
	}

	if created {
		spinning.Done("Created " + path + " from defaults")
	} else {
		spinning.Done("Found " + path)
	}

	return LoadConfig(path)
}

func ensureConfig(path string, defaults []byte) (bool, error) {
	expanded, err := ExpandHome(path)
	if err != nil {
		return false, err
	}

	if _, err := os.Stat(expanded); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}

	if err := os.MkdirAll(filepath.Dir(expanded), 0o755); err != nil {
		return false, err
	}
	if err := os.WriteFile(expanded, defaults, 0o644); err != nil {
		return false, err
	}

	return true, nil
}

func ResolvePath(path, base string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("empty path")
	}

	path, err := ExpandHome(path)
	if err != nil {
		return "", err
	}

	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}

	return filepath.Clean(path), nil
}

func ExpandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, path[1:]), nil
}
