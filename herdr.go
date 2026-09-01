package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type herdrRunner interface {
	run(args ...string) (string, error)
}

type commandRunner struct {
	path string
}

func newHerdrRunner() commandRunner {
	path := os.Getenv("HERDR_BIN_PATH")
	if path == "" {
		path = "herdr"
	}
	return commandRunner{path: path}
}

func (runner commandRunner) run(args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.Command(runner.path, args...)
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = strings.TrimSpace(stdout.String())
		}
		if message == "" {
			message = fmt.Sprintf("%s exited with %d", runner.path, exitCode(err))
		}
		return "", fmt.Errorf("%s", message)
	}
	return stdout.String(), nil
}

func currentActiveContext() activeContext {
	return activeContext{
		workspaceID: firstSet("LOCKSMITH_WORKSPACE_ID", "HERDR_ACTIVE_WORKSPACE_ID", "HERDR_WORKSPACE_ID"),
		tabID:       firstSet("LOCKSMITH_TAB_ID", "HERDR_ACTIVE_TAB_ID", "HERDR_TAB_ID"),
		paneID:      firstSet("LOCKSMITH_PANE_ID", "HERDR_ACTIVE_PANE_ID", "HERDR_PANE_ID"),
	}
}

func firstSet(names ...string) string {
	for _, name := range names {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return ""
}

func exitCode(err error) int {
	if exitError, ok := err.(*exec.ExitError); ok {
		return exitError.ExitCode()
	}
	return -1
}
