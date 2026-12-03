// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package scripts

import (
	"os/exec"
	"syscall"
)

// setPlatformProcAttrs asks the kernel to kill the child if scripting-tools
// dies without having the chance to terminate it (e.g. on SIGKILL).
func setPlatformProcAttrs(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}
