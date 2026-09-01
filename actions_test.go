package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type stubRunner struct {
	output string
	err    error
}

func (runner stubRunner) run(...string) (string, error) {
	return runner.output, runner.err
}

func TestFilterActions(t *testing.T) {
	actions, err := loadConfiguredActions("")
	if err != nil {
		t.Fatal(err)
	}
	assertTitles(t, filterActions(actions, "rename"), []string{"Rename workspace", "Rename tab", "Rename pane"})
	assertTitles(t, filterActions(actions, "pane right"), []string{"Split pane right", "Focus pane right"})
	assertTitles(t, filterActions(actions, "prefix+shift+t"), []string{"Rename tab"})
}

func TestLoadConfiguredActions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	contents := `[keys]
rename_workspace = "prefix+r"
rename_tab = ""

[[keys.command]]
key = "prefix+alt+g"
type = "popup"
command = "lazygit"
description = "Git UI"

[[keys.command]]
key = "prefix+space"
type = "plugin_action"
command = "herdr.locksmith.open"
description = "Open command palette"
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	actions, err := loadConfiguredActions(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := findAction(actions, "rename-workspace").binding; got != "prefix+r" {
		t.Fatalf("rename workspace binding = %q", got)
	}
	if got := findAction(actions, "rename-tab").binding; got != "" {
		t.Fatalf("rename tab binding = %q", got)
	}
	custom := findAction(actions, "custom-0")
	if custom.title != "Git UI" || custom.command != "lazygit" {
		t.Fatalf("custom action = %#v", custom)
	}
	for _, item := range actions {
		if item.command == "herdr.locksmith.open" {
			t.Fatal("self-referential plugin action was not excluded")
		}
	}
}

func TestLoadPluginActions(t *testing.T) {
	runner := stubRunner{output: `{"result":{"actions":[{"plugin_id":"example.tools","action_id":"deploy","title":"Deploy","description":"Deploy the app"},{"plugin_id":"herdr.locksmith","action_id":"open","title":"Open"}]}}`}
	actions, err := loadPluginActions(runner)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 1 || actions[0].command != "example.tools.deploy" {
		t.Fatalf("plugin actions = %#v", actions)
	}
}

func TestCommandArgs(t *testing.T) {
	active := activeContext{workspaceID: "w1", tabID: "t2", paneID: "p3"}
	tests := []struct {
		operation string
		input     string
		want      []string
	}{
		{"rename-workspace", "api work", []string{"workspace", "rename", "w1", "api work"}},
		{"rename-tab", "tests", []string{"tab", "rename", "t2", "tests"}},
		{"rename-pane", "server", []string{"pane", "rename", "p3", "server"}},
		{"split-right", "", []string{"pane", "split", "p3", "--direction", "right", "--focus"}},
	}
	for _, test := range tests {
		got, err := commandArgs(action{operation: test.operation}, active, test.input)
		if err != nil {
			t.Fatalf("%s: %v", test.operation, err)
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Fatalf("%s args = %#v, want %#v", test.operation, got, test.want)
		}
	}
}

func assertTitles(t *testing.T, actions []action, want []string) {
	t.Helper()
	got := make([]string, len(actions))
	for i, item := range actions {
		got[i] = item.title
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("titles = %#v, want %#v", got, want)
	}
}

func findAction(actions []action, id string) action {
	for _, item := range actions {
		if item.id == id {
			return item
		}
	}
	return action{}
}
