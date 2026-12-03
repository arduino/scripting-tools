// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

// RunCommand runs the given command in the foreground, forwarding its stdout
// and stderr to the current process, and waits for it to terminate.
//
// The command runs in the same process group as scripting-tools, so signals
// sent by the terminal to the foreground process group (e.g. SIGINT on Ctrl-C)
// reach both processes, and the command gets the chance to shut down cleanly.
//
// While the command is running, scripting-tools does not exit on its own
// termination signals: it forwards them to the command (when they would not
// have reached it otherwise) and keeps waiting, so that it never returns
// before the command has terminated.
func RunCommand(cmd []string) error {
	if len(cmd) == 0 {
		return fmt.Errorf("command cannot be empty")
	}
	fmt.Printf("Running command: %s\n", strings.Join(cmd, " "))

	c := exec.Command(cmd[0], cmd[1:]...)
	// Leave stdin unconnected (bound to the null device): some tools detect
	// whether they are running from a terminal by looking at the stdin binding.
	// https://github.com/arduino/arduino-cli/issues/844
	c.Stdin = nil
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	setPlatformProcAttrs(c)

	// Start intercepting signals before starting the command, so that there is
	// no window in which a signal could terminate us leaving the command orphan.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigs)

	if err := c.Start(); err != nil {
		return fmt.Errorf("failed to start command: %w", err)
	}

	done := make(chan struct{})
	forwarderDone := make(chan struct{})
	go func() {
		defer close(forwarderDone)
		for {
			select {
			case sig := <-sigs:
				forwardSignal(c.Process, sig)
			case <-done:
				return
			}
		}
	}()

	err := c.Wait()
	close(done)
	<-forwarderDone
	if err != nil {
		return fmt.Errorf("command failed: %w", err)
	}
	return nil
}
