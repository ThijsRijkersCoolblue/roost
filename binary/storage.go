package binary

import (
	"os"
	"os/exec"
	"roost/config"
)

func StartStorage(config config.StorageConfig) (*exec.Cmd, error) {
	cmd := exec.Command(storageBinaryPath,
		"-path", config.Path,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
  
	if err := cmd.Start(); err != nil {
  	return nil, err
  }
  
	return cmd, nil
}

