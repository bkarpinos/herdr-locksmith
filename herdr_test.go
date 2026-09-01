package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestActiveContextPrefersCapturedFocus(t *testing.T) {
	variables := map[string]string{
		"HERDR_ACTIVE_WORKSPACE_ID": "stale-workspace",
		"HERDR_ACTIVE_TAB_ID":       "stale-tab",
		"HERDR_ACTIVE_PANE_ID":      "stale-pane",
		"LOCKSMITH_WORKSPACE_ID":    "focused-workspace",
		"LOCKSMITH_TAB_ID":          "focused-tab",
		"LOCKSMITH_PANE_ID":         "focused-pane",
	}
	for key, value := range variables {
		t.Setenv(key, value)
	}
	want := activeContext{workspaceID: "focused-workspace", tabID: "focused-tab", paneID: "focused-pane"}
	if got := currentActiveContext(); got != want {
		t.Fatalf("active context = %#v, want %#v", got, want)
	}
}

func TestOpenScriptForwardsContext(t *testing.T) {
	directory := t.TempDir()
	fakeHerdr := filepath.Join(directory, "herdr")
	if err := os.WriteFile(fakeHerdr, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("sh", "scripts/open.sh")
	command.Env = append(os.Environ(),
		"HERDR_BIN_PATH="+fakeHerdr,
		"HERDR_WORKSPACE_ID=w1",
		"HERDR_TAB_ID=t2",
		"HERDR_PANE_ID=p3",
	)
	output, err := command.Output()
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(string(output)), "\n")
	want := []string{
		"plugin", "pane", "open", "--plugin", "herdr.locksmith", "--entrypoint", "palette",
		"--env", "LOCKSMITH_WORKSPACE_ID=w1", "--env", "LOCKSMITH_TAB_ID=t2", "--env", "LOCKSMITH_PANE_ID=p3",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("arguments = %#v, want %#v", got, want)
	}
}
