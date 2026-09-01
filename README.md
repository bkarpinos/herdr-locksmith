# herdr locksmith

> [!important]
> fully vibe coded using opencode:gpt5.6-sol


Herdr Locksmith is a small command palette for Herdr. Open it, type part of an action or keybinding, and press Enter to run it.

<img width="800" height="496" alt="herdr-locksmith-recording" src="https://github.com/user-attachments/assets/1b3aee3d-c0e2-4039-8f0a-018eca7a019d" />


Typing `rename`, for example, shows:

- Rename workspace
- Rename tab
- Rename pane

The palette includes executable workspace, tab, and pane actions; commands from `[[keys.command]]` in your Herdr config; and actions exposed by installed Herdr plugins. Built-in rows show the effective binding from `config.toml`, including `unbound` when a binding has been disabled.

## Requirements

- Herdr 0.7.5 or newer
- Go 1.24 or newer when building locally
- Linux or macOS

## Local installation

Build and link the working tree:

```sh
go test ./...
go build -o bin/herdr-locksmith .
herdr plugin link .
```

The UI uses Bubble Tea, Bubbles, and Lip Gloss and compiles to one standalone Go executable. `herdr plugin link` does not run the manifest build command, so rebuild the binary after local code changes. After changing `herdr-plugin.toml`, unlink and link again so Herdr reloads the manifest.

Confirm that Herdr registered the action:

```sh
herdr plugin list
herdr plugin action list --plugin herdr.locksmith
```

Open Locksmith without configuring a keybinding:

```sh
herdr plugin action invoke open --plugin herdr.locksmith
```

## Keybinding

Add this entry to `~/.config/herdr/config.toml`:

```toml
[[keys.command]]
key = "prefix+space"
type = "plugin_action"
command = "herdr.locksmith.open"
description = "open command palette"
```

Then apply it to the running server:

```sh
herdr server reload-config
```

`prefix+space` means press your configured prefix (by default `ctrl+b`), release it, then press Space.

## Controls

| Key | Action |
| --- | --- |
| Type | Filter by command name, category, description, or binding |
| `Up`, `Ctrl+P` | Select the previous result |
| `Down`, `Ctrl+N` | Select the next result |
| `Enter` | Run the selection |
| `Esc` | Clear the search, go back, or close |
| `Ctrl+C` | Close |

Rename and create commands ask for a name inside the palette. Close commands ask for confirmation. Custom `shell` commands start detached; custom `popup` and `pane` commands run interactively in Locksmith's existing popup.

## Current command coverage

- Session: reload configuration
- Workspaces: create, rename, close
- Tabs: create, rename, close
- Panes: rename, split right/down, focus in four directions, zoom, close
- Configured custom commands and installed plugin actions

Herdr UI-only actions such as opening settings, resize mode, and toggling the sidebar are not exposed by Herdr's socket API, so they are intentionally not listed yet.

To remove the local link:

```sh
herdr plugin unlink herdr.locksmith
```

## License

Licensed under the [Apache License 2.0](LICENSE).
