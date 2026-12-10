package config

import (
	"encoding/json"
	"os"
)

type StorageConfig struct {
	Path string `json:"path"`
}

func LoadStorageConfig(path string) (StorageConfig, error) {
	var config StorageConfig
	data, err := os.ReadFile(path)

	if err != nil {
		return config, err
	}

	err = json.Unmarshal(data, &config)

	return config, err
}
