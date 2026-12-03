// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

// delay is a test helper: it creates the file given as first argument, waits
// one second, and then creates the file given as second argument. The second
// file exists only if the process has not been killed during the wait.
package main

import (
	"os"
	"time"
)

func main() {
	if len(os.Args) != 3 {
		os.Stderr.WriteString("usage: delay <started-file> <survived-file>\n")
		os.Exit(2)
	}
	if err := os.WriteFile(os.Args[1], nil, 0o644); err != nil {
		panic(err)
	}
	time.Sleep(time.Second)
	if err := os.WriteFile(os.Args[2], nil, 0o644); err != nil {
		panic(err)
	}
}
