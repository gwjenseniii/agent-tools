package cmd

import (
	"fmt"
	"runtime"
)

func requireLimaPlatform(command string) error {
	if runtime.GOOS == "darwin" {
		return nil
	}
	return fmt.Errorf("%s requires Lima on macOS; on Linux use \"sb shell\" for an ephemeral sandbox", command)
}
