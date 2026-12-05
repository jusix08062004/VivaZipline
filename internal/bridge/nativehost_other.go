//go:build !windows

package bridge

import (
	"os/exec"

	"vivazipline/internal/engine"
)

func startFromHost(cmd *exec.Cmd) error {
	engine.DetachProcess(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
