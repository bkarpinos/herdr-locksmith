package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	runner := newHerdrRunner()
	configPath := os.Getenv("HERDR_CONFIG_PATH")
	if configPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			fatal(err)
		}
		configPath = filepath.Join(home, ".config", "herdr", "config.toml")
	}

	actions, err := loadConfiguredActions(configPath)
	warning := ""
	if err != nil {
		actions = builtinActions()
		warning = "config unavailable: " + err.Error()
	}
	pluginActions, err := loadPluginActions(runner)
	if err != nil {
		message := "plugin actions unavailable: " + err.Error()
		if warning != "" {
			warning += "; " + message
		} else {
			warning = message
		}
	} else {
		actions = append(actions, pluginActions...)
	}

	if err := runPalette(actions, runner, currentActiveContext(), warning); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
