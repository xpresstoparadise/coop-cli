package cli

import (
	"os/exec"
	"syscall"
)

// detach puts cmd in a process group of its own, so that Ctrl-C in the
// terminal reaches only coop.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
