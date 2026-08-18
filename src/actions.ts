import type { Action, ActiveContext, HerdrRunner } from "./types"

export const defaultBindings: Record<string, string> = {
  reload_config: "prefix+shift+r",
  new_workspace: "prefix+shift+n",
  rename_workspace: "prefix+shift+w",
  close_workspace: "prefix+shift+d",
  new_tab: "prefix+c",
  rename_tab: "prefix+shift+t",
  close_tab: "prefix+shift+x",
  rename_pane: "prefix+shift+p",
  split_vertical: "prefix+v",
  split_horizontal: "prefix+minus",
  focus_pane_left: "prefix+h",
  focus_pane_down: "prefix+j",
  focus_pane_up: "prefix+k",
  focus_pane_right: "prefix+l",
  zoom: "prefix+z",
  close_pane: "prefix+x",
}

export function builtinActions(): Action[] {
  return [
    action("reload-config", "Reload configuration", "session", "Reload Herdr's config.toml", "reload_config"),
    action("new-workspace", "New workspace", "workspace", "Create and focus a named workspace", "new_workspace", "text", "workspace name"),
    action("rename-workspace", "Rename workspace", "workspace", "Rename the active workspace", "rename_workspace", "text", "new workspace name"),
    action("close-workspace", "Close workspace", "workspace", "Close the active workspace", "close_workspace", "confirm", "close the active workspace?"),
    action("new-tab", "New tab", "tab", "Create and focus a named tab", "new_tab", "text", "tab name"),
    action("rename-tab", "Rename tab", "tab", "Rename the active tab", "rename_tab", "text", "new tab name"),
    action("close-tab", "Close tab", "tab", "Close the active tab", "close_tab", "confirm", "close the active tab?"),
    action("rename-pane", "Rename pane", "pane", "Rename the active pane", "rename_pane", "text", "new pane name"),
    action("split-right", "Split pane right", "pane", "Create and focus a pane on the right", "split_vertical"),
    action("split-down", "Split pane down", "pane", "Create and focus a pane below", "split_horizontal"),
    action("focus-left", "Focus pane left", "pane", "Focus the pane to the left", "focus_pane_left"),
    action("focus-down", "Focus pane down", "pane", "Focus the pane below", "focus_pane_down"),
    action("focus-up", "Focus pane up", "pane", "Focus the pane above", "focus_pane_up"),
    action("focus-right", "Focus pane right", "pane", "Focus the pane to the right", "focus_pane_right"),
    action("zoom-pane", "Toggle pane zoom", "pane", "Toggle zoom for the active pane", "zoom"),
    action("close-pane", "Close pane", "pane", "Close the active pane", "close_pane", "confirm", "close the active pane?"),
  ]
}

function action(
  operation: Action["operation"],
  title: string,
  category: string,
  description: string,
  configKey: string,
  inputMode: Action["inputMode"] = "none",
  prompt?: string,
): Action {
  return { id: operation, title, category, description, binding: "", configKey, operation, inputMode, prompt }
}

interface HerdrConfig {
  keys?: Record<string, unknown> & { command?: CustomCommand[] }
}

interface CustomCommand {
  key?: string
  type?: string
  command?: string
  description?: string
}

export async function loadConfiguredActions(path: string): Promise<Action[]> {
  const bindings = { ...defaultBindings }
  let commands: CustomCommand[] = []
  if (path && (await Bun.file(path).exists())) {
    const config = Bun.TOML.parse(await Bun.file(path).text()) as HerdrConfig
    for (const key of Object.keys(defaultBindings)) {
      const configured = config.keys?.[key]
      if (typeof configured === "string") bindings[key] = configured
    }
    if (Array.isArray(config.keys?.command)) commands = config.keys.command
  }

  const actions = builtinActions().map((item) => ({ ...item, binding: bindings[item.configKey ?? ""] ?? "" }))
  commands.forEach((command, index) => {
    if (!command.command) return
    if (command.type === "plugin_action" && command.command === "herdr.locksmith.open") return
    actions.push({
      id: `custom-${index}`,
      title: command.description || command.command,
      category: "custom",
      description: command.command,
      binding: command.key || "",
      operation: "custom-command",
      inputMode: "none",
      commandType: command.type || "",
      command: command.command,
    })
  })
  return actions
}

interface PluginActionResponse {
  result?: {
    actions?: Array<{
      plugin_id?: string
      action_id?: string
      id?: string
      title?: string
      description?: string | null
    }>
  }
}

export async function loadPluginActions(runner: HerdrRunner): Promise<Action[]> {
  const response = JSON.parse(await runner.run(["plugin", "action", "list"])) as PluginActionResponse
  return (response.result?.actions ?? [])
    .map((item): Action | null => {
      const localId = item.action_id || item.id || ""
      const qualifiedId = item.plugin_id && !localId.startsWith(`${item.plugin_id}.`) ? `${item.plugin_id}.${localId}` : localId
      if (!qualifiedId || qualifiedId === "herdr.locksmith.open") return null
      return {
        id: `plugin:${qualifiedId}`,
        title: item.title || localId,
        category: "plugin",
        description: item.description || "",
        binding: "",
        operation: "plugin-action",
        inputMode: "none",
        command: qualifiedId,
      }
    })
    .filter((item): item is Action => item !== null)
    .sort((left, right) => left.title.localeCompare(right.title))
}

export function filterActions(actions: Action[], rawQuery: string): Action[] {
  const query = rawQuery.trim().toLowerCase()
  if (!query) return actions
  const tokens = query.split(/\s+/)
  return actions
    .filter((item) => {
      const text = [item.title, item.category, item.description, item.binding, item.configKey, item.id].join(" ").toLowerCase()
      return tokens.every((token) => text.includes(token))
    })
    .map((item, index) => ({ item, index, score: actionScore(item, query) }))
    .sort((left, right) => left.score - right.score || left.index - right.index)
    .map(({ item }) => item)
}

function actionScore(action: Action, query: string): number {
  const title = action.title.toLowerCase()
  if (title === query) return 0
  if (title.startsWith(query)) return 1
  if (title.includes(query)) return 2
  if (action.binding.toLowerCase().includes(query)) return 3
  return 4
}

export function missingContext(action: Action, active: ActiveContext): string {
  if (["rename-workspace", "close-workspace"].includes(action.operation) && !active.workspaceId) return "no active workspace"
  if (["rename-tab", "close-tab"].includes(action.operation) && !active.tabId) return "no active tab"
  if (action.operation === "new-tab" && !active.workspaceId) return "no active workspace"
  if (
    ["rename-pane", "split-right", "split-down", "focus-left", "focus-down", "focus-up", "focus-right", "zoom-pane", "close-pane"].includes(action.operation) &&
    !active.paneId
  )
    return "no active pane"
  return ""
}

export function commandArgs(action: Action, active: ActiveContext, rawInput = ""): string[] {
  const input = rawInput.trim()
  switch (action.operation) {
    case "reload-config":
      return ["server", "reload-config"]
    case "new-workspace":
      requireInput(input, "workspace name")
      return ["workspace", "create", "--label", input, "--focus"]
    case "rename-workspace":
      requireInput(input, "workspace name")
      return ["workspace", "rename", active.workspaceId, input]
    case "close-workspace":
      return ["workspace", "close", active.workspaceId]
    case "new-tab":
      requireInput(input, "tab name")
      return ["tab", "create", "--workspace", active.workspaceId, "--label", input, "--focus"]
    case "rename-tab":
      requireInput(input, "tab name")
      return ["tab", "rename", active.tabId, input]
    case "close-tab":
      return ["tab", "close", active.tabId]
    case "rename-pane":
      requireInput(input, "pane name")
      return ["pane", "rename", active.paneId, input]
    case "split-right":
      return ["pane", "split", active.paneId, "--direction", "right", "--focus"]
    case "split-down":
      return ["pane", "split", active.paneId, "--direction", "down", "--focus"]
    case "focus-left":
    case "focus-down":
    case "focus-up":
    case "focus-right":
      return ["pane", "focus", "--pane", active.paneId, "--direction", action.operation.slice("focus-".length)]
    case "zoom-pane":
      return ["pane", "zoom", active.paneId, "--toggle"]
    case "close-pane":
      return ["pane", "close", active.paneId]
    case "plugin-action":
      return ["plugin", "action", "invoke", action.command || ""]
    default:
      throw new Error(`unsupported action: ${action.title}`)
  }
}

function requireInput(input: string, label: string): void {
  if (!input) throw new Error(`${label} cannot be empty`)
}
