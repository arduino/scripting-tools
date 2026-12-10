// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package scripts

import "os"

// forwardSignal is a no-op on Windows: the child shares the console with
// scripting-tools and receives console control events (Ctrl-C, Ctrl-Break,
// console close) directly, and os.Process.Signal only supports os.Kill.
func forwardSignal(_ *os.Process, _ os.Signal) {}
