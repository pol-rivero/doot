package utils

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/pol-rivero/doot/lib/common/log"
	. "github.com/pol-rivero/doot/lib/types"
)

func findPrivilegeHelper() (string, error) {
	if helper := os.Getenv("DOOT_SUDO"); helper != "" {
		return exec.LookPath(helper)
	}
	for _, name := range []string{"sudo", "doas", "pkexec"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("%w. Install sudo, doas or pkexec, or set DOOT_SUDO to a compatible command", os.ErrPermission)
}

func RunCommandAsRoot(pwd AbsolutePath, reason, command string, args ...string) error {
	if os.Geteuid() == 0 {
		return RunCommand(pwd, command, args...)
	}

	helper, err := findPrivilegeHelper()
	if err != nil {
		return err
	}
	log.Printlnf("%s requires administrator privileges. Requesting access via %s.", reason, helper)
	return RunCommand(pwd, helper, append([]string{command}, args...)...)
}
