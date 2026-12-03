// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !linux

package scripts

import "os/exec"

// setPlatformProcAttrs is a no-op on this platform.
func setPlatformProcAttrs(_ *exec.Cmd) {}
