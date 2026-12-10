// This file is part of Arduino scripting-tools.
//
// SPDX-FileCopyrightText: Arduino s.r.l. and/or its affiliated companies
// SPDX-License-Identifier: GPL-3.0-or-later

package integrationtest

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/arduino/go-paths-helper"
)

// syncBuffer is a bytes.Buffer safe for concurrent use.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// buildExecutable builds the Go package at pkg (relative to the repository
// root) into dir and returns the path of the resulting executable.
func buildExecutable(t *testing.T, pkg, dir, name string) string {
	t.Helper()

	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to determine current file path")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "../.."))

	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(dir, name)
	build := exec.Command("go", "build", "-o", bin, pkg)
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build %s: %v\n%s", pkg, err, out)
	}
	return bin
}

// TestKillFromArduinoCLIKillsSubprocesses simulates arduino-cli, which runs
// scripting-tools through go-paths-helper's Process and kills it (e.g. when
// the upload is canceled) by canceling the context of RunWithinContext.
//
// The subprocesses started by scripting-tools must be killed together with
// scripting-tools, instead of being left running as orphans.
func TestKillFromArduinoCLIKillsSubprocesses(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	scriptingTools := buildExecutable(t, ".", tmp, "scripting-tools")
	delay := buildExecutable(t, "./internal/integrationtest/testdata/delay", tmp, "delay")

	started := filepath.Join(tmp, "started")
	survived := filepath.Join(tmp, "survived")

	// Run scripting-tools the same way arduino-cli does.
	proc, err := paths.NewProcess(nil, scriptingTools, "run", delay, started, survived)
	if err != nil {
		t.Fatalf("failed to create process: %v", err)
	}
	output := &syncBuffer{}
	proc.RedirectStdoutTo(output)
	proc.RedirectStderrTo(output)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- proc.RunWithinContext(ctx) }()

	// Wait for the subprocess to be actually running before killing.
	deadline := time.After(10 * time.Second)
	for {
		if _, err := os.Stat(started); err == nil {
			break
		}
		select {
		case err := <-result:
			t.Fatalf("scripting-tools terminated before starting the subprocess: %v\noutput:\n%s", err, output.String())
		case <-deadline:
			t.Fatalf("subprocess did not start in time, output:\n%s", output.String())
		case <-time.After(10 * time.Millisecond):
		}
	}

	// Cancel the context: go-paths-helper kills scripting-tools (and, on
	// Unix, its whole process group; on Windows, its whole process tree).
	cancel()
	select {
	case err := <-result:
		if err == nil {
			t.Fatalf("scripting-tools terminated without error, expected it to be killed")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("scripting-tools has not been killed")
	}

	// Give a surviving subprocess the time to complete its work.
	time.Sleep(2 * time.Second)
	if _, err := os.Stat(survived); err == nil {
		t.Fatalf("subprocess survived the kill of scripting-tools, output:\n%s", output.String())
	}
}
