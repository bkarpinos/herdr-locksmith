package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

type inputMode int

const (
	inputNone inputMode = iota
	inputText
	inputConfirm
)

type action struct {
	id          string
	title       string
	category    string
	description string
	binding     string
	configKey   string
	operation   string
	inputMode   inputMode
	prompt      string
	commandType string
	command     string
}

type activeContext struct {
	workspaceID string
	tabID       string
	paneID      string
}

var defaultBindings = map[string]string{
	"reload_config":    "prefix+shift+r",
	"new_workspace":    "prefix+shift+n",
	"rename_workspace": "prefix+shift+w",
	"close_workspace":  "prefix+shift+d",
	"new_tab":          "prefix+c",
	"rename_tab":       "prefix+shift+t",
	"close_tab":        "prefix+shift+x",
	"rename_pane":      "prefix+shift+p",
	"split_vertical":   "prefix+v",
	"split_horizontal": "prefix+minus",
	"focus_pane_left":  "prefix+h",
	"focus_pane_down":  "prefix+j",
	"focus_pane_up":    "prefix+k",
	"focus_pane_right": "prefix+l",
	"zoom":             "prefix+z",
	"close_pane":       "prefix+x",
}

func builtinActions() []action {
	return []action{
		newAction("reload-config", "Reload configuration", "session", "Reload Herdr's config.toml", "reload_config", inputNone, ""),
		newAction("new-workspace", "New workspace", "workspace", "Create and focus a named workspace", "new_workspace", inputText, "workspace name"),
		newAction("rename-workspace", "Rename workspace", "workspace", "Rename the active workspace", "rename_workspace", inputText, "new workspace name"),
		newAction("close-workspace", "Close workspace", "workspace", "Close the active workspace", "close_workspace", inputConfirm, "close the active workspace?"),
		newAction("new-tab", "New tab", "tab", "Create and focus a named tab", "new_tab", inputText, "tab name"),
		newAction("rename-tab", "Rename tab", "tab", "Rename the active tab", "rename_tab", inputText, "new tab name"),
		newAction("close-tab", "Close tab", "tab", "Close the active tab", "close_tab", inputConfirm, "close the active tab?"),
		newAction("rename-pane", "Rename pane", "pane", "Rename the active pane", "rename_pane", inputText, "new pane name"),
		newAction("split-right", "Split pane right", "pane", "Create and focus a pane on the right", "split_vertical", inputNone, ""),
		newAction("split-down", "Split pane down", "pane", "Create and focus a pane below", "split_horizontal", inputNone, ""),
		newAction("focus-left", "Focus pane left", "pane", "Focus the pane to the left", "focus_pane_left", inputNone, ""),
		newAction("focus-down", "Focus pane down", "pane", "Focus the pane below", "focus_pane_down", inputNone, ""),
		newAction("focus-up", "Focus pane up", "pane", "Focus the pane above", "focus_pane_up", inputNone, ""),
		newAction("focus-right", "Focus pane right", "pane", "Focus the pane to the right", "focus_pane_right", inputNone, ""),
		newAction("zoom-pane", "Toggle pane zoom", "pane", "Toggle zoom for the active pane", "zoom", inputNone, ""),
		newAction("close-pane", "Close pane", "pane", "Close the active pane", "close_pane", inputConfirm, "close the active pane?"),
	}
}

func newAction(operation, title, category, description, configKey string, mode inputMode, prompt string) action {
	return action{
		id: operation, title: title, category: category, description: description,
		configKey: configKey, operation: operation, inputMode: mode, prompt: prompt,
	}
}

type customCommand struct {
	Key         string `toml:"key"`
	Type        string `toml:"type"`
	Command     string `toml:"command"`
	Description string `toml:"description"`
}

type keysConfig struct {
	ReloadConfig    *string         `toml:"reload_config"`
	NewWorkspace    *string         `toml:"new_workspace"`
	RenameWorkspace *string         `toml:"rename_workspace"`
	CloseWorkspace  *string         `toml:"close_workspace"`
	NewTab          *string         `toml:"new_tab"`
	RenameTab       *string         `toml:"rename_tab"`
	CloseTab        *string         `toml:"close_tab"`
	RenamePane      *string         `toml:"rename_pane"`
	SplitVertical   *string         `toml:"split_vertical"`
	SplitHorizontal *string         `toml:"split_horizontal"`
	FocusPaneLeft   *string         `toml:"focus_pane_left"`
	FocusPaneDown   *string         `toml:"focus_pane_down"`
	FocusPaneUp     *string         `toml:"focus_pane_up"`
	FocusPaneRight  *string         `toml:"focus_pane_right"`
	Zoom            *string         `toml:"zoom"`
	ClosePane       *string         `toml:"close_pane"`
	Commands        []customCommand `toml:"command"`
}

type herdrConfig struct {
	Keys keysConfig `toml:"keys"`
}

func loadConfiguredActions(path string) ([]action, error) {
	bindings := make(map[string]string, len(defaultBindings))
	for key, value := range defaultBindings {
		bindings[key] = value
	}

	var config herdrConfig
	if path != "" {
		contents, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			if _, err := toml.Decode(string(contents), &config); err != nil {
				return nil, err
			}
		}
	}

	overrides := map[string]*string{
		"reload_config": config.Keys.ReloadConfig, "new_workspace": config.Keys.NewWorkspace,
		"rename_workspace": config.Keys.RenameWorkspace, "close_workspace": config.Keys.CloseWorkspace,
		"new_tab": config.Keys.NewTab, "rename_tab": config.Keys.RenameTab,
		"close_tab": config.Keys.CloseTab, "rename_pane": config.Keys.RenamePane,
		"split_vertical": config.Keys.SplitVertical, "split_horizontal": config.Keys.SplitHorizontal,
		"focus_pane_left": config.Keys.FocusPaneLeft, "focus_pane_down": config.Keys.FocusPaneDown,
		"focus_pane_up": config.Keys.FocusPaneUp, "focus_pane_right": config.Keys.FocusPaneRight,
		"zoom": config.Keys.Zoom, "close_pane": config.Keys.ClosePane,
	}
	for key, value := range overrides {
		if value != nil {
			bindings[key] = *value
		}
	}

	actions := builtinActions()
	for i := range actions {
		actions[i].binding = bindings[actions[i].configKey]
	}
	for index, command := range config.Keys.Commands {
		if command.Command == "" || command.Type == "plugin_action" && command.Command == "herdr.locksmith.open" {
			continue
		}
		title := command.Description
		if title == "" {
			title = command.Command
		}
		actions = append(actions, action{
			id: fmt.Sprintf("custom-%d", index), title: title, category: "custom",
			description: command.Command, binding: command.Key, operation: "custom-command",
			inputMode: inputNone, commandType: command.Type, command: command.Command,
		})
	}
	return actions, nil
}

type pluginActionResponse struct {
	Result struct {
		Actions []struct {
			PluginID    string  `json:"plugin_id"`
			ActionID    string  `json:"action_id"`
			ID          string  `json:"id"`
			Title       string  `json:"title"`
			Description *string `json:"description"`
		} `json:"actions"`
	} `json:"result"`
}

func loadPluginActions(runner herdrRunner) ([]action, error) {
	output, err := runner.run("plugin", "action", "list")
	if err != nil {
		return nil, err
	}
	var response pluginActionResponse
	if err := json.Unmarshal([]byte(output), &response); err != nil {
		return nil, err
	}

	actions := make([]action, 0, len(response.Result.Actions))
	for _, item := range response.Result.Actions {
		localID := item.ActionID
		if localID == "" {
			localID = item.ID
		}
		qualifiedID := localID
		if item.PluginID != "" && !strings.HasPrefix(localID, item.PluginID+".") {
			qualifiedID = item.PluginID + "." + localID
		}
		if qualifiedID == "" || qualifiedID == "herdr.locksmith.open" {
			continue
		}
		title := item.Title
		if title == "" {
			title = localID
		}
		description := ""
		if item.Description != nil {
			description = *item.Description
		}
		actions = append(actions, action{
			id: "plugin:" + qualifiedID, title: title, category: "plugin",
			description: description, operation: "plugin-action", inputMode: inputNone,
			command: qualifiedID,
		})
	}
	sort.SliceStable(actions, func(i, j int) bool {
		return strings.ToLower(actions[i].title) < strings.ToLower(actions[j].title)
	})
	return actions, nil
}

func filterActions(actions []action, rawQuery string) []action {
	query := strings.ToLower(strings.TrimSpace(rawQuery))
	if query == "" {
		return append([]action(nil), actions...)
	}
	tokens := strings.Fields(query)
	type scoredAction struct {
		action action
		index  int
		score  int
	}
	var matches []scoredAction
	for index, item := range actions {
		text := strings.ToLower(strings.Join([]string{
			item.title, item.category, item.description, item.binding, item.configKey, item.id,
		}, " "))
		matched := true
		for _, token := range tokens {
			if !strings.Contains(text, token) {
				matched = false
				break
			}
		}
		if matched {
			matches = append(matches, scoredAction{action: item, index: index, score: actionScore(item, query)})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score < matches[j].score
		}
		return matches[i].index < matches[j].index
	})
	result := make([]action, len(matches))
	for i, match := range matches {
		result[i] = match.action
	}
	return result
}

func actionScore(item action, query string) int {
	title := strings.ToLower(item.title)
	switch {
	case title == query:
		return 0
	case strings.HasPrefix(title, query):
		return 1
	case strings.Contains(title, query):
		return 2
	case strings.Contains(strings.ToLower(item.binding), query):
		return 3
	default:
		return 4
	}
}

func missingContext(item action, active activeContext) string {
	switch item.operation {
	case "rename-workspace", "close-workspace", "new-tab":
		if active.workspaceID == "" {
			return "no active workspace"
		}
	case "rename-tab", "close-tab":
		if active.tabID == "" {
			return "no active tab"
		}
	case "rename-pane", "split-right", "split-down", "focus-left", "focus-down", "focus-up", "focus-right", "zoom-pane", "close-pane":
		if active.paneID == "" {
			return "no active pane"
		}
	}
	return ""
}

func commandArgs(item action, active activeContext, rawInput string) ([]string, error) {
	input := strings.TrimSpace(rawInput)
	switch item.operation {
	case "reload-config":
		return []string{"server", "reload-config"}, nil
	case "new-workspace":
		if err := requireInput(input, "workspace name"); err != nil {
			return nil, err
		}
		return []string{"workspace", "create", "--label", input, "--focus"}, nil
	case "rename-workspace":
		if err := requireInput(input, "workspace name"); err != nil {
			return nil, err
		}
		return []string{"workspace", "rename", active.workspaceID, input}, nil
	case "close-workspace":
		return []string{"workspace", "close", active.workspaceID}, nil
	case "new-tab":
		if err := requireInput(input, "tab name"); err != nil {
			return nil, err
		}
		return []string{"tab", "create", "--workspace", active.workspaceID, "--label", input, "--focus"}, nil
	case "rename-tab":
		if err := requireInput(input, "tab name"); err != nil {
			return nil, err
		}
		return []string{"tab", "rename", active.tabID, input}, nil
	case "close-tab":
		return []string{"tab", "close", active.tabID}, nil
	case "rename-pane":
		if err := requireInput(input, "pane name"); err != nil {
			return nil, err
		}
		return []string{"pane", "rename", active.paneID, input}, nil
	case "split-right":
		return []string{"pane", "split", active.paneID, "--direction", "right", "--focus"}, nil
	case "split-down":
		return []string{"pane", "split", active.paneID, "--direction", "down", "--focus"}, nil
	case "focus-left", "focus-down", "focus-up", "focus-right":
		return []string{"pane", "focus", "--pane", active.paneID, "--direction", strings.TrimPrefix(item.operation, "focus-")}, nil
	case "zoom-pane":
		return []string{"pane", "zoom", active.paneID, "--toggle"}, nil
	case "close-pane":
		return []string{"pane", "close", active.paneID}, nil
	case "plugin-action":
		return []string{"plugin", "action", "invoke", item.command}, nil
	default:
		return nil, fmt.Errorf("unsupported action: %s", item.title)
	}
}

func requireInput(input, label string) error {
	if input == "" {
		return fmt.Errorf("%s cannot be empty", label)
	}
	return nil
}
